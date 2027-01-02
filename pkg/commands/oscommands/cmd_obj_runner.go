package oscommands

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/go-errors/errors"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/sasha-s/go-deadlock"
	"github.com/sirupsen/logrus"
)

type ICmdObjRunner interface {
	Run(cmdObj *CmdObj) error
	RunWithOutput(cmdObj *CmdObj) (string, error)
	RunWithOutputs(cmdObj *CmdObj) (string, string, error)
	RunAndProcessLines(cmdObj *CmdObj, onLine func(line string) (bool, error)) error
}

type cmdObjRunner struct {
	log   *logrus.Entry
	guiIO *guiIO
	// Fork: the commands that are running, see running_commands.go
	running *RunningCommands
}

var _ ICmdObjRunner = &cmdObjRunner{}

func (self *cmdObjRunner) Run(cmdObj *CmdObj) error {
	if cmdObj.Mutex() != nil {
		cmdObj.Mutex().Lock()
		defer cmdObj.Mutex().Unlock()
	}

	if cmdObj.GetCredentialStrategy() != NONE {
		return self.runWithCredentialHandling(cmdObj)
	}

	if cmdObj.ShouldStreamOutput() {
		return self.runAndStream(cmdObj)
	}

	_, err := self.RunWithOutputAux(cmdObj)
	return err
}

func (self *cmdObjRunner) RunWithOutput(cmdObj *CmdObj) (string, error) {
	if cmdObj.Mutex() != nil {
		cmdObj.Mutex().Lock()
		defer cmdObj.Mutex().Unlock()
	}

	if cmdObj.GetCredentialStrategy() != NONE {
		err := self.runWithCredentialHandling(cmdObj)
		// for now we're not capturing output, just because it would take a little more
		// effort and there's currently no use case for it. Some commands call RunWithOutput
		// but ignore the output, hence why we've got this check here.
		return "", err
	}

	if cmdObj.ShouldStreamOutput() {
		err := self.runAndStream(cmdObj)
		// for now we're not capturing output, just because it would take a little more
		// effort and there's currently no use case for it. Some commands call RunWithOutput
		// but ignore the output, hence why we've got this check here.
		return "", err
	}

	return self.RunWithOutputAux(cmdObj)
}

func (self *cmdObjRunner) RunWithOutputs(cmdObj *CmdObj) (string, string, error) {
	if cmdObj.Mutex() != nil {
		cmdObj.Mutex().Lock()
		defer cmdObj.Mutex().Unlock()
	}

	if cmdObj.GetCredentialStrategy() != NONE {
		err := self.runWithCredentialHandling(cmdObj)
		// for now we're not capturing output, just because it would take a little more
		// effort and there's currently no use case for it. Some commands call RunWithOutputs
		// but ignore the output, hence why we've got this check here.
		return "", "", err
	}

	if cmdObj.ShouldStreamOutput() {
		err := self.runAndStream(cmdObj)
		// for now we're not capturing output, just because it would take a little more
		// effort and there's currently no use case for it. Some commands call RunWithOutputs
		// but ignore the output, hence why we've got this check here.
		return "", "", err
	}

	return self.RunWithOutputsAux(cmdObj)
}

// Fork: this replaces cmd.CombinedOutput, so that the command can be listed and
// stopped; see startOutputRun.
func (self *cmdObjRunner) RunWithOutputAux(cmdObj *CmdObj) (string, error) {
	self.log.WithField("command", cmdObj.ToString()).Debug("RunCommand")

	if cmdObj.ShouldLog() {
		self.logCmdObj(cmdObj)
	}

	t := time.Now()
	var out capture
	run, err := self.startOutputRun(cmdObj, &out, nil)
	if err != nil {
		return "", utils.WrapError(err)
	}
	defer run.end()
	run.watch()
	exitErr := run.finish()
	output, err := sanitisedCommandOutput(cmdObj, []byte(out.String()), exitErr)
	if err != nil {
		self.log.WithField("command", cmdObj.ToString()).Error(output)
	}

	cmd := cmdObj.GetCmd()
	wall := time.Since(t)
	if ps := cmd.ProcessState; ps != nil {
		self.log.Infof("%s (wall %s, cpu %s)", cmdObj.ToString(), wall, ps.UserTime()+ps.SystemTime())
	} else {
		self.log.Infof("%s (wall %s)", cmdObj.ToString(), wall)
	}

	return output, run.result(err)
}

// Fork: this replaces cmd.Run with buffers for stdout and stderr; see startOutputRun.
func (self *cmdObjRunner) RunWithOutputsAux(cmdObj *CmdObj) (string, string, error) {
	self.log.WithField("command", cmdObj.ToString()).Debug("RunCommand")

	if cmdObj.ShouldLog() {
		self.logCmdObj(cmdObj)
	}

	t := time.Now()
	var stdout, stderr capture
	run, err := self.startOutputRun(cmdObj, &stdout, &stderr)
	if err != nil {
		return "", "", utils.WrapError(err)
	}
	defer run.end()
	run.watch()
	exitErr := run.finish()

	self.log.Infof("%s (%s)", cmdObj.ToString(), time.Since(t))

	stderrStr, err := sanitisedCommandOutput(cmdObj, []byte(stderr.String()), exitErr)
	if err != nil {
		self.log.WithField("command", cmdObj.ToString()).Error(stderrStr)
	}

	return stdout.String(), stderrStr, run.result(err)
}

// Fork: this replaces cmd.StdoutPipe, which waits for every process that holds
// the output open, even after a stop; see startOutputRun.
func (self *cmdObjRunner) RunAndProcessLines(cmdObj *CmdObj, onLine func(line string) (bool, error)) error {
	if cmdObj.Mutex() != nil {
		cmdObj.Mutex().Lock()
		defer cmdObj.Mutex().Unlock()
	}

	if cmdObj.GetCredentialStrategy() != NONE {
		return errors.New("cannot call RunAndProcessLines with credential strategy. If you're seeing this then a contributor to Lazygit has accidentally called this method! Please raise an issue")
	}

	if cmdObj.ShouldLog() {
		self.logCmdObj(cmdObj)
	}
	t := time.Now()

	lines, linesWriter := io.Pipe()
	// The command's stderr is discarded, as it was when stdout was read through StdoutPipe.
	// Fork: unless its failure is to be reported (see ReportExitError).
	var stderr bytes.Buffer
	var stderrWriter io.Writer = io.Discard
	if cmdObj.reportExitError {
		stderrWriter = &stderr
	}
	run, err := self.startOutputRun(cmdObj, linesWriter, stderrWriter)
	if err != nil {
		return err
	}
	defer run.end()
	run.watch()

	stoppedByCaller := false
	scanner := bufio.NewScanner(lines)
	scanner.Split(utils.ScanLinesAndTruncateWhenLongerThanBuffer(bufio.MaxScanTokenSize))
	for scanner.Scan() {
		line := scanner.Text()
		stop, err := onLine(line)
		if err != nil {
			lines.Close()
			return err
		}
		if stop {
			// Closing the reader stops the copy, which closes the command's pipe, so the command gets a broken pipe.
			lines.Close()
			stoppedByCaller = true
			break
		}
	}

	if scanner.Err() != nil {
		lines.Close()
		return scanner.Err()
	}

	exitErr := run.finish()

	self.log.Infof("%s (%s)", cmdObj.ToString(), time.Since(t))

	if stopErr := run.stopError(exitErr); stopErr != nil {
		return stopErr
	}
	if exitErr != nil && cmdObj.reportExitError && !stoppedByCaller {
		_, err := sanitisedCommandOutput(cmdObj, bytes.TrimSpace(stderr.Bytes()), exitErr)
		return err
	}
	return nil
}

func (self *cmdObjRunner) logCmdObj(cmdObj *CmdObj) {
	self.guiIO.logCommandFn(cmdObj.ToString(), true)
}

func sanitisedCommandOutput(cmdObj *CmdObj, output []byte, err error) (string, error) {
	outputString := string(output)
	if err != nil {
		// errors like 'exit status 1' are not very useful so we'll create an error
		// from the combined output
		if outputString == "" {
			// Fork: a failure without output names the command and its exit code.
			if failure := noOutputFailure(cmdObj, err); failure != nil {
				return "", failure
			}
			return "", utils.WrapError(err)
		}
		return outputString, errors.New(outputString)
	}
	return outputString, nil
}

type cmdHandler struct {
	stdoutPipe io.Reader
	stdinPipe  io.Writer
	close      func() error
}

func (self *cmdObjRunner) runAndStream(cmdObj *CmdObj) error {
	return self.runAndStreamAux(cmdObj, func(handler *cmdHandler, cmdWriter io.Writer) {
		_, _ = io.Copy(cmdWriter, handler.stdoutPipe)
	})
}

// Fork: the streamed output and the pty are run through a registered run, so that
// the command can be listed and stopped; see startStreamRun and startPtyRun.
func (self *cmdObjRunner) runAndStreamAux(
	cmdObj *CmdObj,
	onRun func(*cmdHandler, io.Writer),
) error {
	var cmdWriter io.Writer
	var combinedOutput capture
	if cmdObj.ShouldSuppressOutputUnlessError() {
		cmdWriter = &combinedOutput
	} else {
		cmdWriter = self.guiIO.newCmdWriterFn()
	}
	// The command's stdout and stderr are streamed to cmdWriter concurrently
	// from separate goroutines (stderr via the MultiWriter below, stdout via
	// onRun), so it must be safe for concurrent writes.
	cmdWriter = &synchronizedWriter{writer: cmdWriter}

	if cmdObj.ShouldLog() {
		self.logCmdObj(cmdObj)
	}
	self.log.WithField("command", cmdObj.ToString()).Debug("RunCommand")

	var stdout, stderr capture
	var handler *cmdHandler
	var run *activeRun
	var err error
	if cmdObj.ShouldUsePty() {
		handler, run, err = self.startPtyRun(cmdObj, cmdWriter, &stderr)
	} else {
		handler, run, err = self.startStreamRun(cmdObj, cmdWriter, &stderr)
	}
	if err != nil {
		return err
	}
	defer run.end()
	defer func() {
		if closeErr := handler.close(); closeErr != nil {
			self.log.Error(closeErr)
		}
	}()

	handler.stdoutPipe = io.TeeReader(handler.stdoutPipe, &stdout)

	t := time.Now()

	// onRun is part of the command's output, so the run waits for it to return.
	run.goroutine(func() {
		onRun(handler, cmdWriter)
	})
	run.watch()
	exitErr := run.finish()

	self.log.Infof("%s (%s)", cmdObj.ToString(), time.Since(t))

	// Fork: the output is read once the run has finished; see CaptureStdout.
	if cmdObj.capturedStdout != nil {
		*cmdObj.capturedStdout = stdout.String()
	}

	if exitErr != nil {
		if cmdObj.suppressOutputUnlessError {
			_, _ = self.guiIO.newCmdWriterFn().Write([]byte(combinedOutput.String()))
		}

		if stopErr := run.stopError(exitErr); stopErr != nil {
			return stopErr
		}

		errStr := stderr.String()
		if errStr != "" {
			return errors.New(errStr)
		}

		if cmdObj.ShouldIgnoreEmptyError() {
			return nil
		}
		stdoutStr := stdout.String()
		if stdoutStr != "" {
			return errors.New(stdoutStr)
		}
		// Fork: the failure names the command and its exit code; see noOutputFailure.
		if failure := noOutputFailure(cmdObj, exitErr); failure != nil {
			return failure
		}
		return errors.New("Command exited with non-zero exit code, but no output")
	}

	return nil
}

type CredentialType int

const (
	Password CredentialType = iota
	Username
	Passphrase
	PIN
	Token
)

// Whenever we're asked for a password we return a nil channel to tell the
// caller to kill the process.
var failPromptFn = func(CredentialType, string) <-chan string {
	return nil
}

func (self *cmdObjRunner) runWithCredentialHandling(cmdObj *CmdObj) error {
	promptFn, err := self.getCredentialPromptFn(cmdObj)
	if err != nil {
		return err
	}

	return self.runAndDetectCredentialRequest(cmdObj, promptFn)
}

func (self *cmdObjRunner) getCredentialPromptFn(cmdObj *CmdObj) (func(CredentialType, string) <-chan string, error) {
	switch cmdObj.GetCredentialStrategy() {
	case PROMPT:
		return self.guiIO.promptForCredentialFn, nil
	case FAIL:
		return failPromptFn, nil
	default:
		// we should never land here
		return nil, errors.New("runWithCredentialHandling called but cmdObj does not have a credential strategy")
	}
}

// runAndDetectCredentialRequest detect a username / password / passphrase question in a command
// promptUserForCredential is a function that gets executed when this function detect you need to fill in a password or passphrase
// The promptUserForCredential argument will be "username", "password" or "passphrase" and expects the user's password/passphrase or username back
func (self *cmdObjRunner) runAndDetectCredentialRequest(
	cmdObj *CmdObj,
	promptUserForCredential func(CredentialType, string) <-chan string,
) error {
	// setting the output to english so we can parse it for a username/password request
	cmdObj.AddEnvVars("LANG=C", "LC_ALL=C", "LC_MESSAGES=C")

	return self.runAndStreamAux(cmdObj, func(handler *cmdHandler, cmdWriter io.Writer) {
		tr := io.TeeReader(handler.stdoutPipe, cmdWriter)
		self.processOutput(tr, handler.stdinPipe, promptUserForCredential, handler.close, cmdObj)
	})
}

func (self *cmdObjRunner) processOutput(
	reader io.Reader,
	writer io.Writer,
	promptUserForCredential func(CredentialType, string) <-chan string,
	closeFunc func() error,
	cmdObj *CmdObj,
) {
	checkForCredentialRequest := self.getCheckForCredentialRequestFunc()
	task := cmdObj.GetTask()

	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanBytes)
	for scanner.Scan() {
		newBytes := scanner.Bytes()
		askFor, name, ok := checkForCredentialRequest(newBytes)
		if ok {
			responseChan := promptUserForCredential(askFor, name)
			if responseChan == nil {
				// Returning a nil channel means we should terminate the process.
				// We achieve this by closing the pty that it's running in.
				if err := closeFunc(); err != nil {
					self.log.Error(err)
				}
				break
			}

			if task != nil {
				task.Pause()
			}
			toInput := <-responseChan
			if task != nil {
				task.Continue()
			}
			// If the return data is empty we don't write anything to stdin
			if toInput != "" {
				_, _ = writer.Write([]byte(toInput))
			}
		}
	}

	if err := scanner.Err(); err != nil {
		self.log.Error(err)
	}
}

// having a function that returns a function because we need to maintain some state inbetween calls hence the closure
func (self *cmdObjRunner) getCheckForCredentialRequestFunc() func([]byte) (CredentialType, string, bool) {
	var ttyText strings.Builder
	prompts := map[string]CredentialType{
		`Password:`:                              Password,
		`.+'s password:`:                         Password,
		`Password\s*for\s*'.+':`:                 Password,
		`Username\s*for\s*'.+':`:                 Username,
		`Enter\s*passphrase\s*for\s*key\s*'.+':`: Passphrase,
		`Enter\s*PIN\s*for\s*.+\s*key\s*.+:`:     PIN,
		`Enter\s*PIN\s*for\s*'.+':`:              PIN,
		`.*2FA Token.*`:                          Token,
	}

	// Fork: for the prompts that name a URL or a key file, the same pattern with the name
	// in a group. It is applied to the text that the prompt matched.
	names := map[string]*regexp.Regexp{
		`Password\s*for\s*'.+':`:                 regexp.MustCompile(`Password\s*for\s*'(.+)':`),
		`Username\s*for\s*'.+':`:                 regexp.MustCompile(`Username\s*for\s*'(.+)':`),
		`Enter\s*passphrase\s*for\s*key\s*'.+':`: regexp.MustCompile(`Enter\s*passphrase\s*for\s*key\s*'(.+)':`),
	}

	compiledPrompts := map[*regexp.Regexp]CredentialType{}
	compiledNames := map[*regexp.Regexp]*regexp.Regexp{}
	for pattern, askFor := range prompts {
		compiledPattern := regexp.MustCompile(pattern)
		compiledPrompts[compiledPattern] = askFor
		compiledNames[compiledPattern] = names[pattern]
	}

	newlineRegex := regexp.MustCompile("\n")

	// this function takes each word of output from the command and builds up a string to see if we're being asked for a password
	return func(newBytes []byte) (CredentialType, string, bool) {
		_, err := ttyText.Write(newBytes)
		if err != nil {
			self.log.Error(err)
		}

		for pattern, askFor := range compiledPrompts {
			if indices := pattern.FindStringIndex(ttyText.String()); indices != nil {
				name := credentialName(compiledNames[pattern], ttyText.String()[indices[0]:indices[1]])
				ttyText.Reset()
				return askFor, name, true
			}
		}

		if indices := newlineRegex.FindIndex([]byte(ttyText.String())); indices != nil {
			newText := []byte(ttyText.String()[indices[1]:])
			ttyText.Reset()
			ttyText.Write(newText)
		}
		return 0, "", false
	}
}

// credentialName returns the name that a matched prompt gives, without a password
// in it; it is empty when the prompt names nothing.
func credentialName(namePattern *regexp.Regexp, matched string) string {
	if namePattern == nil {
		return ""
	}
	match := namePattern.FindStringSubmatch(matched)
	if match == nil {
		return ""
	}
	return utils.WithoutURLPassword(match[1])
}

// synchronizedWriter serializes writes to its underlying writer so that it can
// be written from multiple goroutines at once (see runAndStreamAux, which
// streams a command's stdout and stderr to one writer from two goroutines).
type synchronizedWriter struct {
	mutex  deadlock.Mutex
	writer io.Writer
}

func (self *synchronizedWriter) Write(p []byte) (int, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.writer.Write(p)
}

type Buffer struct {
	b bytes.Buffer
	m deadlock.Mutex
}

func (b *Buffer) Read(p []byte) (n int, err error) {
	b.m.Lock()
	defer b.m.Unlock()
	return b.b.Read(p)
}

func (b *Buffer) Write(p []byte) (n int, err error) {
	b.m.Lock()
	defer b.m.Unlock()
	return b.b.Write(p)
}

// startStreamRun starts a command that does not use a pty. Its stdout is read
// through the handler, and its stderr goes to cmdWriter and to stderr.
func (self *cmdObjRunner) startStreamRun(cmdObj *CmdObj, cmdWriter io.Writer, stderr io.Writer) (*cmdHandler, *activeRun, error) {
	stdinBuf := &Buffer{}
	cmdObj.GetCmd().Stdin = stdinBuf

	stdoutReader, stdoutWriter := io.Pipe()
	run, err := self.startOutputRun(cmdObj, stdoutWriter, io.MultiWriter(cmdWriter, stderr))
	if err != nil {
		return nil, nil, err
	}

	return &cmdHandler{
		stdoutPipe: stdoutReader,
		stdinPipe:  stdinBuf,
		// Closing the read end makes a blocked write on the pipe fail, so
		// that the copy into it stops.
		close: func() error { return stdoutReader.Close() },
	}, run, nil
}

// startPtyRun starts a command on a pty. The pty is given up on, which closes
// it, if its output is still held open after a stop. Its stderr goes to cmdWriter
// and to stderr, and not to the pty, so that Git shows no progress there. ConPTY
// has no stderr of its own, so on Windows the pty has it all.
func (self *cmdObjRunner) startPtyRun(cmdObj *CmdObj, cmdWriter io.Writer, stderr io.Writer) (*cmdHandler, *activeRun, error) {
	stderrRead, stderrWrite, err := os.Pipe()
	if err != nil {
		return nil, nil, err
	}
	cmdObj.GetCmd().Stderr = stderrWrite
	// Size will be adjusted by the caller if it cares; this just avoids a
	// zero-size pty.
	sp, err := StartPty(cmdObj.GetCmd(), 80, 24)
	closeFiles(stderrWrite)
	if err != nil {
		closeFiles(stderrRead)
		return nil, nil, err
	}
	// On Windows the command was not started by os/exec, so sp.Wait is
	// what waits for it.
	run := self.running.begin(cmdObj, sp.Process, sp.Wait)
	run.copyOutput(stderrRead, io.MultiWriter(cmdWriter, stderr))
	pty := &onceCloser{closer: sp.Pty}
	run.giveUpOn(pty)

	return &cmdHandler{
		stdoutPipe: sp.Pty,
		stdinPipe:  sp.Pty,
		close:      pty.Close,
	}, run, nil
}

package oscommands

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/sasha-s/go-deadlock"
	"github.com/sirupsen/logrus"
)

// Fork: lists the commands that lazygitk is running, and stops them. Every run
// path in cmd_obj_runner.go registers its command here once the process has
// started, and removes it when the run function returns.

// ErrCommandStopped is what a command returns when RunningCommands.Stop ended
// it, unless it had already succeeded. Use errors.Is to test for it.
var ErrCommandStopped = errors.New("command stopped")

// stoppedError is the error of a stopped command. Its text names the command
// briefly, since the command log has all of it.
type stoppedError struct {
	text string
}

func (e *stoppedError) Error() string {
	return e.text
}

func (e *stoppedError) Is(target error) bool {
	return target == ErrCommandStopped
}

const (
	defaultGracePeriod               = 5 * time.Second
	defaultOutputGracePeriod         = 2 * time.Second
	defaultReadOnlyOutputGracePeriod = 5 * time.Second
)

// RunningCommand describes a command that has started and has not returned yet.
type RunningCommand struct {
	Id        int
	Text      string
	Args      []string
	StartTime time.Time
}

// Name names the command briefly: `git rebase`, without its arguments, which can
// be as long as a commit's message.
func (c RunningCommand) Name() string {
	if name := Subcommand(c.Args); name != "" {
		return "git " + name
	}
	return utils.TruncateWithEllipsis(strings.Join(strings.Fields(c.Text), " "), 60)
}

// Line is the command on one line, without the options of git itself that come
// before the subcommand.
func (c RunningCommand) Line() string {
	text := c.Text
	if name, rest, ok := gitSubcommand(c.Args); ok {
		text = strings.Join(append([]string{"git", name}, rest...), " ")
	}
	return strings.Join(strings.Fields(text), " ")
}

// RunningCommands is safe for use from several goroutines.
type RunningCommands struct {
	log    *logrus.Entry
	mutex  deadlock.Mutex
	lastId int
	// oldest first
	runs []*activeRun

	// gracePeriod is how long a stopped command has after SIGTERM before it is
	// sent SIGKILL.
	gracePeriod time.Duration
	// outputGracePeriod is how long a stopped command's run waits, after the
	// process has exited, for output that some other process still holds open.
	outputGracePeriod time.Duration
	// readOnlyOutputGracePeriod is the same wait for a command that only reads.
	readOnlyOutputGracePeriod time.Duration
}

func NewRunningCommands(log *logrus.Entry) *RunningCommands {
	return &RunningCommands{
		log:                       log,
		gracePeriod:               defaultGracePeriod,
		outputGracePeriod:         defaultOutputGracePeriod,
		readOnlyOutputGracePeriod: defaultReadOnlyOutputGracePeriod,
	}
}

// List returns the running commands, oldest first.
func (r *RunningCommands) List() []RunningCommand {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	return lo.Map(r.runs, func(run *activeRun, _ int) RunningCommand {
		return run.info
	})
}

// Stop stops the command with the given id: it is sent SIGTERM, and SIGKILL
// after the grace period. Its run function then returns ErrCommandStopped. An
// unknown or finished id does nothing.
func (r *RunningCommands) Stop(id int) {
	r.mutex.Lock()
	run, found := lo.Find(r.runs, func(run *activeRun) bool {
		return run.info.Id == id
	})
	gracePeriod := r.gracePeriod
	r.mutex.Unlock()

	if found {
		run.stop(gracePeriod)
	}
}

// begin registers a command whose process has just started. wait waits for the
// process to exit. The caller adds its output with copyOutput and goroutine,
// calls watch, and calls end when its run function returns.
func (r *RunningCommands) begin(cmdObj *CmdObj, process *os.Process, wait func() error) *activeRun {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.lastId++
	run := &activeRun{
		registry: r,
		info: RunningCommand{
			Id:        r.lastId,
			Text:      cmdObj.ToString(),
			Args:      append([]string(nil), cmdObj.Args()...),
			StartTime: time.Now(),
		},
		process:       process,
		wait:          wait,
		readOnly:      ReadsOnly(cmdObj.Args()),
		outputDone:    make(chan struct{}),
		stopRequested: make(chan struct{}),
		known:         map[int]processEntry{},
	}
	r.runs = append(r.runs, run)
	return run
}

// activeRun is one command while it runs. Its output is copied on goroutines
// that this package owns, not on goroutines of exec.Cmd: exec.Cmd.Wait would
// wait for every process that still holds the output open, but here the run
// stops waiting once the grace period is over.
type activeRun struct {
	registry *RunningCommands
	info     RunningCommand
	process  *os.Process
	wait     func() error
	readOnly bool

	// closers are closed when the run gives up on output that is still open.
	closers []io.Closer
	// copies counts the goroutines that carry the output.
	copies sync.WaitGroup

	// exitErr is set before outputDone is closed.
	exitErr error
	// outputDone is closed once the output has ended, or was given up on.
	outputDone    chan struct{}
	stopRequested chan struct{}

	mutex    deadlock.Mutex
	stopped  bool
	finished bool
	// exited is set once the process has been waited for, after which its pid
	// may be another process's.
	exited bool
	// known holds the processes that stop has signalled, by pid, so that a
	// later pass signals a process with a reused pid only if it is the same one.
	known map[int]processEntry
}

// copyOutput copies src to dst on a goroutine until src ends. A dst that is an
// io.Closer is closed when the copy ends.
func (a *activeRun) copyOutput(src *os.File, dst io.Writer) {
	a.giveUpOn(src)
	if closer, ok := dst.(io.Closer); ok {
		a.giveUpOn(closer)
	}
	a.goroutine(func() {
		_, _ = io.Copy(dst, src)
		_ = src.Close()
		if closer, ok := dst.(io.Closer); ok {
			_ = closer.Close()
		}
	})
}

// goroutine runs fn as part of the command's output, which the run waits for.
func (a *activeRun) goroutine(fn func()) {
	a.copies.Add(1)
	go utils.Safe(func() {
		defer a.copies.Done()
		fn()
	})
}

// giveUpOn registers c to be closed if the output is still open after the
// grace period. That unblocks a read on c.
func (a *activeRun) giveUpOn(c io.Closer) {
	a.closers = append(a.closers, c)
}

// watch starts the supervisor, which waits for the process to exit, then for
// the output. Call it once every goroutine of the output has been added.
func (a *activeRun) watch() {
	go utils.Safe(func() {
		a.exitErr = a.wait()
		a.mutex.Lock()
		a.exited = true
		a.mutex.Unlock()

		copied := make(chan struct{})
		go utils.Safe(func() {
			a.copies.Wait()
			close(copied)
		})
		if a.awaitOutput(copied) {
			// Closing may itself wait for a read that is blocked, so it isn't waited for.
			for _, closer := range a.closers {
				go utils.Safe(func() { _ = closer.Close() })
			}
		}
		close(a.outputDone)
	})
}

// awaitOutput waits for the output to end after the process has exited. It
// returns true if it gave up instead. A stopped command gets outputGracePeriod
// after the stop, or after the exit if that came later; a read-only command
// gets readOnlyOutputGracePeriod; any other command waits for as long as its
// output stays open, as a background job of a hook may keep it open.
func (a *activeRun) awaitOutput(copied <-chan struct{}) bool {
	var readOnlyLimit <-chan time.Time
	if a.readOnly {
		readOnlyLimit = time.After(a.registry.readOnlyOutputGracePeriod)
	}
	select {
	case <-copied:
		return false
	case <-a.stopRequested:
		select {
		case <-copied:
			return false
		case <-time.After(a.registry.outputGracePeriod):
			return true
		}
	case <-readOnlyLimit:
		return true
	}
}

// finish waits until the output has ended, or was given up on, and returns the
// exit error of the process.
func (a *activeRun) finish() error {
	<-a.outputDone
	return a.exitErr
}

// stopError returns the stop error if the command was stopped and failed, and
// nil otherwise. A command that succeeded keeps its success when it was stopped.
func (a *activeRun) stopError(exitErr error) error {
	if exitErr == nil || !a.wasStopped() {
		return nil
	}
	text := fmt.Sprintf("Stopped `%s`.", a.info.Name())
	if Subcommand(a.info.Args) == "push" {
		text += " It may already have reached the remote."
	}
	return &stoppedError{text: text}
}

// result returns the error to report for a finished command, given err from
// the command's exit and its output.
func (a *activeRun) result(err error) error {
	if stopErr := a.stopError(err); stopErr != nil {
		return stopErr
	}
	return err
}

func (a *activeRun) wasStopped() bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	return a.stopped
}

// end removes the command from the registry. Its run function calls it on
// every return path.
func (a *activeRun) end() {
	r := a.registry
	r.mutex.Lock()
	r.runs = lo.Reject(r.runs, func(run *activeRun, _ int) bool {
		return run == a
	})
	r.mutex.Unlock()

	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.finished = true
}

// stop sends SIGTERM to the command and its descendants, and SIGKILL to those
// that are still there after grace. It does nothing if the command has already
// been stopped or has returned.
func (a *activeRun) stop(grace time.Duration) {
	a.mutex.Lock()
	if a.stopped || a.finished {
		a.mutex.Unlock()
		return
	}
	a.stopped = true
	close(a.stopRequested)
	a.mutex.Unlock()

	a.signalTree(syscall.SIGTERM)
	go utils.Safe(func() {
		time.Sleep(grace)
		a.signalTree(syscall.SIGKILL)
	})
}

// signalTree sends sig to the command's process and then to its descendants, a
// parent before its children, so that a script doesn't go on to its next command
// when the current one ends. A
// process that is no longer a descendant, because its parent has exited, is
// signalled only if it is one that an earlier pass signalled, with the same
// start time, so that a reused pid is never signalled.
func (a *activeRun) signalTree(sig syscall.Signal) {
	if a.process == nil {
		return
	}
	procs, err := listProcesses()
	if err != nil {
		a.registry.log.Warn(err)
		procs = nil
	}

	a.mutex.Lock()
	exited := a.exited
	a.mutex.Unlock()

	var targets []processEntry
	if !exited {
		targets = descendantsOf(a.process.Pid, procs)
	}
	for _, proc := range procs {
		if known, ok := a.known[proc.pid]; ok && known.start == proc.start {
			targets = append(targets, proc)
		}
	}
	_ = signalProcess(a.process, sig)
	for _, proc := range lo.UniqBy(targets, func(proc processEntry) int { return proc.pid }) {
		a.known[proc.pid] = proc
		_ = signalPid(proc.pid, sig)
	}
}

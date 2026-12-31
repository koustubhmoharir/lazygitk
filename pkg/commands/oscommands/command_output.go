package oscommands

import (
	"bytes"
	"io"
	"os"
	"sync"

	"github.com/sasha-s/go-deadlock"
)

// Fork: the output of a command that runs under a registered run. See
// running_commands.go for why the output is copied on our own goroutines.

// capture is an output buffer that can be read while a copy may still write
// to it, as happens when a command's output is given up on.
type capture struct {
	mutex deadlock.Mutex
	buf   bytes.Buffer
}

func (c *capture) Write(p []byte) (int, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return c.buf.Write(p)
}

func (c *capture) String() string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return c.buf.String()
}

// startOutputRun starts the command with stdout and stderr each on a pipe of
// ours, copied to the given writers. A nil stderr sends stderr to the stdout
// pipe too, as CombinedOutput does, and io.Discard gives the command no stderr.
// The caller must call watch, and end, on the returned run.
func (self *cmdObjRunner) startOutputRun(cmdObj *CmdObj, stdout io.Writer, stderr io.Writer) (*activeRun, error) {
	cmd := cmdObj.GetCmd()
	stdoutRead, stdoutWrite, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	cmd.Stdout = stdoutWrite
	cmd.Stderr = stdoutWrite

	var stderrRead, stderrWrite *os.File
	if stderr == io.Discard {
		cmd.Stderr = nil
	} else if stderr != nil {
		stderrRead, stderrWrite, err = os.Pipe()
		if err != nil {
			closeFiles(stdoutRead, stdoutWrite)
			return nil, err
		}
		cmd.Stderr = stderrWrite
	}

	err = cmd.Start()
	// The child has its own copies of the write ends. Ours would keep the
	// reads from ever ending.
	closeFiles(stdoutWrite, stderrWrite)
	if err != nil {
		closeFiles(stdoutRead, stderrRead)
		return nil, err
	}

	run := self.running.begin(cmdObj, cmd.Process, cmd.Wait)
	run.copyOutput(stdoutRead, stdout)
	if stderrRead != nil {
		run.copyOutput(stderrRead, stderr)
	}
	return run, nil
}

// closeFiles closes the files that are not nil.
func closeFiles(files ...*os.File) {
	for _, file := range files {
		if file != nil {
			_ = file.Close()
		}
	}
}

// onceCloser closes a pty once, and returns the first result to later calls: it
// is closed both when its output is given up on and at the end of its run.
type onceCloser struct {
	closer io.Closer
	once   sync.Once
	err    error
}

func (c *onceCloser) Close() error {
	c.once.Do(func() { c.err = c.closer.Close() })
	return c.err
}

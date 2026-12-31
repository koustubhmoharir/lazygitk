//go:build !windows

package oscommands

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// These tests run small shell scripts, so they only run on Unix.

func shellCmd(osCmd *OSCommand, script string) *CmdObj {
	return osCmd.Cmd.New([]string{"sh", "-c", script})
}

// waitForRunning waits until a command with these args is listed, and returns it.
func waitForRunning(t *testing.T, commands *RunningCommands, args []string) RunningCommand {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		for _, run := range commands.List() {
			if slices.Equal(run.Args, args) {
				return run
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("command %v was never listed as running", args)
	return RunningCommand{}
}

func waitForFile(t *testing.T, path string) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if content, err := os.ReadFile(path); err == nil && strings.HasSuffix(string(content), "\n") {
			return strings.TrimSpace(string(content))
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("file %s was never written", path)
	return ""
}

func waitForPid(t *testing.T, path string) int {
	t.Helper()
	pid, err := strconv.Atoi(waitForFile(t, path))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// Kill anything that a test left behind, so that it cannot hold a pipe open.
		if processAlive(pid) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})
	return pid
}

// processAlive reports whether the process exists and is not a zombie.
func processAlive(pid int) bool {
	out, _ := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	state := strings.TrimSpace(string(out))
	return state != "" && !strings.HasPrefix(state, "Z")
}

// useFakeGit puts a git script first on PATH, for the rest of the test.
func useFakeGit(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestRunningCommandsAreListedOnEveryRunPath(t *testing.T) {
	// RunAndProcessLines ignores the exit status, as it always has.
	paths := []struct {
		name         string
		run          func(cmdObj *CmdObj) error
		failsWithErr bool
	}{
		{"RunWithOutput", func(c *CmdObj) error { _, err := c.RunWithOutput(); return err }, true},
		{"RunWithOutputs", func(c *CmdObj) error { _, _, err := c.RunWithOutputs(); return err }, true},
		{"RunAndProcessLines", func(c *CmdObj) error {
			return c.RunAndProcessLines(func(string) (bool, error) { return false, nil })
		}, false},
		{"Run with streamed output", func(c *CmdObj) error { return c.StreamOutput().Run() }, true},
		{"Run on a pty", func(c *CmdObj) error { return c.StreamOutput().UsePty().Run() }, true},
	}

	for _, path := range paths {
		for _, fails := range []bool{false, true} {
			name := path.name
			script := "sleep 0.3; echo done"
			if fails {
				name += " that fails"
				script = "sleep 0.3; echo failed; exit 1"
			}
			t.Run(name, func(t *testing.T) {
				osCmd := NewDummyOSCommand()
				commands := osCmd.RunningCommands()
				cmdObj := shellCmd(osCmd, script)

				errCh := make(chan error, 1)
				go func() { errCh <- path.run(cmdObj) }()

				run := waitForRunning(t, commands, cmdObj.Args())
				if run.Text != cmdObj.ToString() {
					t.Errorf("listed text %q, want %q", run.Text, cmdObj.ToString())
				}
				if run.StartTime.IsZero() {
					t.Error("start time not set")
				}

				err := <-errCh
				if fails && path.failsWithErr && err == nil {
					t.Error("expected an error")
				}
				if !fails && err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if left := commands.List(); len(left) != 0 {
					t.Errorf("command still listed after it returned: %v", left)
				}
			})
		}
	}
}

func TestRunningCommandsListsOldestFirst(t *testing.T) {
	osCmd := NewDummyOSCommand()
	commands := osCmd.RunningCommands()
	first := shellCmd(osCmd, "sleep 60")
	second := shellCmd(osCmd, "sleep 61")
	go func() { _ = first.Run() }()
	waitForRunning(t, commands, first.Args())
	go func() { _ = second.Run() }()
	waitForRunning(t, commands, second.Args())
	defer commands.Stop(commands.List()[0].Id)
	defer commands.Stop(commands.List()[1].Id)

	listed := commands.List()
	if len(listed) != 2 || !slices.Equal(listed[0].Args, first.Args()) || !slices.Equal(listed[1].Args, second.Args()) {
		t.Fatalf("expected the two commands oldest first, got %v", listed)
	}
	if listed[0].Id >= listed[1].Id {
		t.Errorf("ids are not increasing: %d, %d", listed[0].Id, listed[1].Id)
	}
}

func TestStopUnknownIdDoesNothing(t *testing.T) {
	osCmd := NewDummyOSCommand()
	osCmd.RunningCommands().Stop(42)
	if err := shellCmd(osCmd, "exit 0").Run(); err != nil {
		t.Fatal(err)
	}
}

func TestStopEndsCommandAndItsDescendants(t *testing.T) {
	osCmd := NewDummyOSCommand()
	commands := osCmd.RunningCommands()
	dir := t.TempDir()
	background := filepath.Join(dir, "background")
	grandchild := filepath.Join(dir, "grandchild")
	// A background sleep, and a subshell whose background sleep is a grandchild.
	script := fmt.Sprintf(
		"sleep 60 & echo $! > '%s'; (sleep 60 & echo $! > '%s'; sleep 60); sleep 60",
		background, grandchild,
	)
	cmdObj := shellCmd(osCmd, script)

	errCh := make(chan error, 1)
	go func() { errCh <- cmdObj.Run() }()
	run := waitForRunning(t, commands, cmdObj.Args())
	pids := []int{waitForPid(t, background), waitForPid(t, grandchild)}

	commands.Stop(run.Id)

	if err := <-errCh; !errors.Is(err, ErrCommandStopped) {
		t.Fatalf("expected ErrCommandStopped, got %v", err)
	}
	for _, pid := range pids {
		if processAlive(pid) {
			t.Errorf("process %d survived the stop", pid)
		}
	}
	if left := commands.List(); len(left) != 0 {
		t.Errorf("command still listed after the stop: %v", left)
	}
}

func TestStopKillsWhatIgnoresSigtermAfterTheGracePeriod(t *testing.T) {
	osCmd := NewDummyOSCommand()
	commands := osCmd.RunningCommands()
	commands.gracePeriod = 100 * time.Millisecond
	dir := t.TempDir()
	childFile := filepath.Join(dir, "child")
	// The ignored SIGTERM is inherited by the sleep.
	cmdObj := shellCmd(osCmd, fmt.Sprintf("trap '' TERM; sleep 60 & echo $! > '%s'; wait", childFile))

	errCh := make(chan error, 1)
	go func() { errCh <- cmdObj.Run() }()
	run := waitForRunning(t, commands, cmdObj.Args())
	child := waitForPid(t, childFile)

	start := time.Now()
	commands.Stop(run.Id)

	if err := <-errCh; !errors.Is(err, ErrCommandStopped) {
		t.Fatalf("expected ErrCommandStopped, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("stop took %s, the grace period was not used", elapsed)
	}
	if processAlive(child) {
		t.Errorf("process %d that ignored SIGTERM survived the stop", child)
	}
}

func TestStopReturnsStoppedErrorWithTheCommandText(t *testing.T) {
	osCmd := NewDummyOSCommand()
	commands := osCmd.RunningCommands()
	cmdObj := osCmd.Cmd.New([]string{"sleep", "60"})

	errCh := make(chan error, 1)
	go func() { errCh <- cmdObj.Run() }()
	run := waitForRunning(t, commands, cmdObj.Args())

	commands.Stop(run.Id)

	err := <-errCh
	if !errors.Is(err, ErrCommandStopped) {
		t.Fatalf("expected ErrCommandStopped, got %v", err)
	}
	if err.Error() != "Stopped `sleep 60`." {
		t.Errorf("unexpected error text %q", err.Error())
	}
}

func TestCommandsAreNamedBriefly(t *testing.T) {
	commit := RunningCommand{Text: "ignored", Args: []string{"git", "-c", "a=b", "commit", "-m", "Subject\n\nBody"}}
	assert.Equal(t, "git commit", commit.Name())
	assert.Equal(t, "git commit -m Subject Body", commit.Line())

	other := RunningCommand{Text: "make\n  all", Args: []string{"sh", "-c", "make\n  all"}}
	assert.Equal(t, "make all", other.Name())
	assert.Equal(t, "make all", other.Line())
}

func TestStoppedPushSaysThatItMayHaveArrived(t *testing.T) {
	run := &activeRun{stopped: true, info: RunningCommand{Args: []string{"git", "push", "origin"}}}
	assert.EqualError(t, run.stopError(errors.New("signal: terminated")),
		"Stopped `git push`. It may already have reached the remote.")
}

func TestStopOfStreamedCommandReturnsTheStopError(t *testing.T) {
	osCmd := NewDummyOSCommand()
	commands := osCmd.RunningCommands()
	cmdObj := shellCmd(osCmd, "echo partial; sleep 60").StreamOutput()

	errCh := make(chan error, 1)
	go func() { errCh <- cmdObj.Run() }()
	run := waitForRunning(t, commands, cmdObj.Args())

	commands.Stop(run.Id)

	if err := <-errCh; !errors.Is(err, ErrCommandStopped) {
		t.Fatalf("expected ErrCommandStopped, got %v", err)
	}
}

func TestStopAfterSuccessIsSuccess(t *testing.T) {
	osCmd := NewDummyOSCommand()
	commands := osCmd.RunningCommands()
	commands.outputGracePeriod = 100 * time.Millisecond
	dir := t.TempDir()
	childFile := filepath.Join(dir, "child")
	// The command exits 0 at once, but a background job keeps its output open.
	cmdObj := shellCmd(osCmd, fmt.Sprintf("sleep 60 & echo $! > '%s'; exit 0", childFile))

	errCh := make(chan error, 1)
	go func() {
		_, err := cmdObj.RunWithOutput()
		errCh <- err
	}()
	run := waitForRunning(t, commands, cmdObj.Args())
	waitForPid(t, childFile)

	commands.Stop(run.Id)

	if err := <-errCh; err != nil {
		t.Errorf("expected success, got %v", err)
	}
}

func TestStopWithOutputHeldByAnotherProcessReturns(t *testing.T) {
	osCmd := NewDummyOSCommand()
	commands := osCmd.RunningCommands()
	commands.outputGracePeriod = 100 * time.Millisecond
	dir := t.TempDir()
	orphanFile := filepath.Join(dir, "orphan")
	// The subshell exits, which leaves its background sleep orphaned, so that
	// the stop cannot reach it. The sleep keeps the output open.
	cmdObj := shellCmd(osCmd, fmt.Sprintf("(sleep 60 & echo $! > '%s'); sleep 60", orphanFile))

	errCh := make(chan error, 1)
	go func() {
		_, err := cmdObj.RunWithOutput()
		errCh <- err
	}()
	run := waitForRunning(t, commands, cmdObj.Args())
	waitForPid(t, orphanFile)

	start := time.Now()
	commands.Stop(run.Id)

	select {
	case err := <-errCh:
		if !errors.Is(err, ErrCommandStopped) {
			t.Fatalf("expected ErrCommandStopped, got %v", err)
		}
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Errorf("returned after %s", elapsed)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a stopped command did not return while another process held its output")
	}
}

func TestReadOnlyCommandReturnsOutputHeldOpenByAChild(t *testing.T) {
	dir := t.TempDir()
	childFile := filepath.Join(dir, "child")
	useFakeGit(t, fmt.Sprintf("echo version-out\n(sleep 60 & echo $! > '%s')\nexit 0\n", childFile))
	osCmd := NewDummyOSCommand()
	osCmd.RunningCommands().readOnlyOutputGracePeriod = 100 * time.Millisecond

	cmdObj := osCmd.Cmd.New([]string{"git", "version"})
	start := time.Now()
	output, err := cmdObj.RunWithOutput()
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output != "version-out\n" {
		t.Errorf("output %q", output)
	}
	if elapsed > 5*time.Second {
		t.Errorf("a read-only command waited %s for the child", elapsed)
	}
	waitForPid(t, childFile)
}

func TestReadOnlyCommandGivesUpOnOutputAfterItsGracePeriod(t *testing.T) {
	useFakeGit(t, "echo early\n(sleep 1; echo late) &\nexit 0\n")
	osCmd := NewDummyOSCommand()
	osCmd.RunningCommands().readOnlyOutputGracePeriod = 50 * time.Millisecond

	output, err := osCmd.Cmd.New([]string{"git", "version"}).RunWithOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output != "early\n" {
		t.Errorf("expected the output read before the grace period, got %q", output)
	}
}

func TestCommandThatIsNotReadOnlyWaitsForItsBackgroundOutput(t *testing.T) {
	useFakeGit(t, "echo early\n(sleep 0.3; echo late) &\nexit 0\n")
	osCmd := NewDummyOSCommand()
	osCmd.RunningCommands().readOnlyOutputGracePeriod = 50 * time.Millisecond

	output, err := osCmd.Cmd.New([]string{"git", "commit", "-m", "message"}).RunWithOutput()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output != "early\nlate\n" {
		t.Errorf("expected the background output too, got %q", output)
	}
}

func TestStopWorksOnEveryRunPath(t *testing.T) {
	paths := []struct {
		name string
		run  func(cmdObj *CmdObj) error
	}{
		{"RunWithOutput", func(c *CmdObj) error { _, err := c.RunWithOutput(); return err }},
		{"RunWithOutputs", func(c *CmdObj) error { _, _, err := c.RunWithOutputs(); return err }},
		{"RunAndProcessLines", func(c *CmdObj) error {
			return c.RunAndProcessLines(func(string) (bool, error) { return false, nil })
		}},
		{"Run with streamed output", func(c *CmdObj) error { return c.StreamOutput().Run() }},
		{"Run on a pty", func(c *CmdObj) error { return c.StreamOutput().UsePty().Run() }},
	}

	for _, path := range paths {
		t.Run(path.name, func(t *testing.T) {
			osCmd := NewDummyOSCommand()
			commands := osCmd.RunningCommands()
			cmdObj := shellCmd(osCmd, "echo started; sleep 60")

			errCh := make(chan error, 1)
			go func() { errCh <- path.run(cmdObj) }()

			run := waitForRunning(t, commands, cmdObj.Args())
			commands.Stop(run.Id)

			if err := <-errCh; !errors.Is(err, ErrCommandStopped) {
				t.Errorf("expected ErrCommandStopped, got %v", err)
			}
			if left := commands.List(); len(left) != 0 {
				t.Errorf("command still listed after the stop: %v", left)
			}
		})
	}
}

// Git's messages go to stderr. A pty has the terminal for its stdout only, so the error of a failed command is its
// message, without what it wrote to stdout.
func TestPtyKeepsStderrApart(t *testing.T) {
	runner := getRunner()
	cmdObj := &CmdObj{
		cmd:    exec.Command("sh", "-c", "echo progress; test -t 1 && test ! -t 2 && echo 'fatal: refused' >&2; exit 1"),
		runner: runner, usePty: true, streamOutput: true,
	}
	assert.EqualError(t, runner.Run(cmdObj), "fatal: refused\n")
}

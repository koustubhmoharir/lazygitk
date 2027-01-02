package oscommands

import (
	"errors"
	"os/exec"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNoOutputFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh")
	}

	cmd := exec.Command("sh", "-c", "exit 3", "https://user:secret@example.com/repo")
	if err := cmd.Run(); assert.Error(t, err) {
		failure := noOutputFailure(&CmdObj{cmd: cmd}, err)
		assert.EqualError(t, failure, `sh -c "exit 3" https://user@example.com/repo failed with exit code 3 and printed nothing.`)
	}

	killed := exec.Command("sh", "-c", "kill -9 $$")
	if err := killed.Run(); assert.Error(t, err) {
		failure := noOutputFailure(&CmdObj{cmd: killed}, err)
		assert.EqualError(t, failure, `sh -c "kill -9 $$" was stopped by signal 9 (killed).`)
	}

	assert.Nil(t, noOutputFailure(&CmdObj{cmd: cmd}, errors.New("not an exit")))

	// The exit error stays reachable, so that callers can still tell the exit code.
	var exitErr *exec.ExitError
	if failure := noOutputFailure(&CmdObj{cmd: cmd}, runErrOf(t, "exit 3")); assert.NotNil(t, failure) {
		assert.ErrorAs(t, failure, &exitErr)
		assert.Equal(t, 3, exitErr.ExitCode())
	}
}

func runErrOf(t *testing.T, script string) error {
	err := exec.Command("sh", "-c", script).Run()
	if !assert.Error(t, err) {
		t.FailNow()
	}
	return err
}

func TestMissingExecutableIsNotFound(t *testing.T) {
	// With no PATH entry for git, the error of running it still says that the
	// executable was not found, which the start-up checks rely on.
	t.Setenv("PATH", t.TempDir())
	cmdObj := &CmdObj{cmd: exec.Command("git", "--version")}
	_, _, err := getRunner().RunWithOutputs(cmdObj)
	assert.ErrorIs(t, err, exec.ErrNotFound)
}

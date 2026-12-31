//go:build !windows

package commands

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
)

// Stopping a commit that holds index.lock while its pre-commit hook runs must
// not leave the lock behind, or the next Git command fails until someone
// deletes it. Only "commit -a" (and commits with paths) hold the lock during
// the hook; a plain commit does not.
func TestStopGitCommitWhileHookRunsLeavesNoIndexLock(t *testing.T) {
	dir := t.TempDir()
	runTestGit(t, dir, "init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, dir, "add", "a.txt")

	started := filepath.Join(dir, "hook-started")
	hook := "#!/bin/sh\ntouch '" + started + "'\nsleep 60\n"
	if err := os.WriteFile(filepath.Join(dir, ".git", "hooks", "pre-commit"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}

	osCmd := oscommands.NewDummyOSCommand()
	commit := osCmd.Cmd.New([]string{"git", "commit", "-a", "-m", "message"}).SetWd(dir).AddEnvVars(
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	errCh := make(chan error, 1)
	go func() {
		_, err := commit.RunWithOutput()
		errCh <- err
	}()

	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(started); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the pre-commit hook never started")
		}
		time.Sleep(10 * time.Millisecond)
	}
	lock := filepath.Join(dir, ".git", "index.lock")
	if _, err := os.Stat(lock); err != nil {
		t.Fatal("expected git to hold index.lock while the hook runs, so the test checks something")
	}

	commands := osCmd.RunningCommands()
	listed := commands.List()
	if len(listed) != 1 {
		t.Fatalf("expected the commit to be listed, got %v", listed)
	}
	commands.Stop(listed[0].Id)

	if err := <-errCh; !errors.Is(err, oscommands.ErrCommandStopped) {
		t.Errorf("expected ErrCommandStopped, got %v", err)
	}
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Errorf("index.lock was left behind by the stopped commit: %v", err)
	}
}

func runTestGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

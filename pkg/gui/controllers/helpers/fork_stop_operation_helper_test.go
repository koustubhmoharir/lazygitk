package helpers

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

func TestStopActionFor(t *testing.T) {
	fetch := []string{"git", "fetch", "origin"}
	read := []string{"git", "log", "--oneline"}
	rebase := []string{"git", "rebase", "main"}
	commit := []string{"git", "commit", "-m", "msg"}

	assert.Equal(t, stopAtOnce, stopActionFor(fetch, 1))
	assert.Equal(t, stopAtOnce, stopActionFor(read, 1))
	assert.Equal(t, askFirst, stopActionFor(fetch, 2), "several operations are asked about")
	assert.Equal(t, askFirst, stopActionFor(rebase, 1))
	assert.Equal(t, askFirst, stopActionFor(commit, 1))
}

func TestStopQuestion(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	command := func(text string, args ...string) oscommands.RunningCommand {
		return oscommands.RunningCommand{Id: 1, Text: text, Args: args}
	}

	assert.Equal(t, "Stop `git rebase`? "+promptmark.Warn("It may stop halfway, and you may have to abort or continue the rebase."),
		stopQuestion(tr, command("git rebase main", "git", "rebase", "main"), 1))
	assert.Equal(t, "Stop `git cherry-pick`? "+promptmark.Warn("It may stop halfway, and you may have to abort or continue the cherry-pick."),
		stopQuestion(tr, command("git cherry-pick abc", "git", "cherry-pick", "abc"), 1))
	assert.Equal(t, "Stop `git commit`? "+promptmark.Warn("It may stop halfway."),
		stopQuestion(tr, command("git commit -m msg", "git", "commit", "-m", "msg"), 1))
	assert.Equal(t, "Stop `git fetch`? Several operations are running.",
		stopQuestion(tr, command("git fetch origin", "git", "fetch", "origin"), 2))
	assert.Equal(t, "Stop `git rebase`? "+promptmark.Warn("It may stop halfway, and you may have to abort or continue the rebase.")+" Several operations are running.",
		stopQuestion(tr, command("git rebase main", "git", "rebase", "main"), 2))
}

func TestCommandLockPath(t *testing.T) {
	gitDir := filepath.Join("repo", ".git")
	assert.Equal(t, filepath.Join(gitDir, "index.lock"), commandLockPath([]string{"git", "fetch"}, gitDir))
	assert.Equal(t, filepath.Join(gitDir, "index.lock"), commandLockPath([]string{"git", "rebase", "main"}, gitDir))
	assert.Equal(t, "", commandLockPath([]string{"git", "clone", "--", "url", "dir"}, gitDir),
		"a clone's lock is never the open repository's")
	assert.Equal(t, "", commandLockPath([]string{"git", "fetch"}, ""), "no open repository, no lock")
}

func TestLockLeftBy(t *testing.T) {
	started := time.Now().Add(-time.Minute)
	dir := t.TempDir()
	path := filepath.Join(dir, "index.lock")
	assert.NoError(t, os.WriteFile(path, []byte("x"), 0o600))
	idle := func() (bool, error) { return false, nil }
	busy := func() (bool, error) { return true, nil }
	unknown := func() (bool, error) { return false, errors.New("ps failed") }

	lock, ok := lockLeftBy(path, started, idle, 0)
	assert.True(t, ok, "a lock modified after the command started is asked about")
	assert.True(t, lock.unchanged())

	_, ok = lockLeftBy(path, started, busy, 0)
	assert.False(t, ok, "another git process running leaves the lock alone")

	calls := 0
	_, ok = lockLeftBy(path, started, func() (bool, error) { calls++; return calls < 3, nil }, 0)
	assert.True(t, ok, "a refresh that runs for a moment does not hide the lock")

	_, ok = lockLeftBy(path, started, unknown, 0)
	assert.False(t, ok, "when it cannot be told, the lock is left alone")

	_, ok = lockLeftBy(path, time.Now().Add(time.Minute), idle, 0)
	assert.False(t, ok, "an older lock is not asked about")

	_, ok = lockLeftBy(filepath.Join(dir, "missing.lock"), started, idle, 0)
	assert.False(t, ok, "no lock, nothing to ask")

	assert.NoError(t, os.WriteFile(path, []byte("changed content"), 0o600))
	assert.False(t, lock.unchanged(), "a lock whose size changed is not the one that was found")
}

// fakeInputLetter counts the let-throughs, which must balance.
type fakeInputLetter struct {
	lets int
}

func (f *fakeInputLetter) LetBlockedInputThrough()        { f.lets++ }
func (f *fakeInputLetter) EndLettingBlockedInputThrough() { f.lets-- }
func (f *fakeInputLetter) balanced() bool                 { return f.lets == 0 }

func TestBlockedInputLetIsBalancedOnEveryWayOut(t *testing.T) {
	const title = "Stop the command"
	gui := &fakeInputLetter{}
	var shown *types.CreatePopupPanelOpts
	let := blockedInputLet{
		gui:   func() inputLetter { return gui },
		popup: func() *types.CreatePopupPanelOpts { return shown },
	}
	show := func(t string) {
		shown = &types.CreatePopupPanelOpts{Title: t}
	}

	// Confirmed.
	unblock, reblock := let.letInputThrough(title)
	show(title)
	assert.NoError(t, unblock())
	assert.Equal(t, 1, gui.lets)
	reblock()
	assert.True(t, gui.balanced(), "confirming ends the let-through")

	// Cancelled.
	shown = nil
	unblock, reblock = let.letInputThrough(title)
	show(title)
	assert.NoError(t, unblock())
	reblock()
	assert.True(t, gui.balanced(), "cancelling ends the let-through")

	// Ended by the command: closed without an answer, reblocked by the close.
	shown = nil
	unblock, reblock = let.letInputThrough(title)
	show(title)
	assert.NoError(t, unblock())
	reblock()
	reblock()
	assert.True(t, gui.balanced(), "a second answer does not end it twice")

	// Never shown: another popup was open, so nothing lets input through.
	shown = &types.CreatePopupPanelOpts{Title: "Other"}
	unblock, reblock = let.letInputThrough(title)
	assert.NoError(t, unblock())
	reblock()
	assert.Equal(t, 0, gui.lets, "a popup that was not shown does not let input through")
	assert.True(t, gui.balanced())
}

func TestDeleteLockOnlyWhenUnchanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "index.lock")
	assert.NoError(t, os.WriteFile(path, []byte("x"), 0o600))
	info, err := os.Stat(path)
	assert.NoError(t, err)
	lock := indexLock{path: path, modTime: info.ModTime(), size: info.Size()}

	assert.NoError(t, os.WriteFile(path, []byte(strings.Repeat("y", 10)), 0o600))
	assert.False(t, lock.unchanged())
	_, err = os.Stat(path)
	assert.NoError(t, err, "the file is kept when it changed")
}

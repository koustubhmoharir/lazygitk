package app

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/stretchr/testify/assert"
)

func TestGitVersionError(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	version := func(s string) *git_commands.GitVersion {
		v, err := git_commands.ParseGitVersion(s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}

	assert.NoError(t, gitVersionError(tr, version("git version 2.32.0"), nil))
	assert.NoError(t, gitVersionError(tr, version("git version 2.45.1"), nil))

	tooOld := gitVersionError(tr, version("git version 2.25.1"), nil)
	assert.EqualError(t, tooOld, "Git 2.32.0 or newer is needed. This is Git 2.25.1.")

	notFound := gitVersionError(tr, nil, &exec.Error{Name: "git", Err: exec.ErrNotFound})
	assert.EqualError(t, notFound, "Git was not found. Install Git 2.32.0 or newer.")

	cannotRead := gitVersionError(tr, nil, errors.New("permission denied"))
	assert.EqualError(t, cannotRead, "Can't read the version of Git: permission denied")

	// A quit with a message, so that knownError prints it without a stack trace.
	var quit types.ErrQuitWithMessage
	assert.True(t, errors.As(notFound, &quit))
}

func TestNotInRepositoryMessage(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()

	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, here+" is not in a Git repository.", notInRepositoryMessage(tr))

	if runtime.GOOS == "windows" {
		return
	}
	// A directory that has been removed while it is the current one.
	gone := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(gone, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(gone); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, "The current directory no longer exists.", notInRepositoryMessage(tr))
}

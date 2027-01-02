package app

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
)

// Fork: the start-up messages that name what is wrong. They are quits with a
// message rather than errors, so that knownError prints them without a stack
// trace.

const minGitVersionStr = "2.32.0"

// gitVersionError returns the quit for a Git that can't be used, or nil when
// version is at least minGitVersionStr. err is what reading the version returned.
func gitVersionError(tr *i18n.TranslationSet, version *git_commands.GitVersion, err error) error {
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return types.ErrQuitWithMessage{Message: fmt.Sprintf(tr.GitNotFound, minGitVersionStr)}
		}
		return types.ErrQuitWithMessage{Message: fmt.Sprintf(tr.GitCannotReadVersion, err.Error())}
	}

	minRequiredVersion, _ := git_commands.ParseGitVersion(minGitVersionStr)
	if version.IsOlderThanVersion(minRequiredVersion) {
		found := fmt.Sprintf("%d.%d.%d", version.Major, version.Minor, version.Patch)
		return types.ErrQuitWithMessage{Message: fmt.Sprintf(tr.GitTooOld, minGitVersionStr, found)}
	}

	return nil
}

// notInRepositoryMessage says that the current directory is not in a repository,
// or that the current directory no longer exists.
func notInRepositoryMessage(tr *i18n.TranslationSet) string {
	dir, err := os.Getwd()
	if err != nil {
		return tr.CurrentDirectoryGone
	}
	return fmt.Sprintf(tr.NotInRepository, dir)
}

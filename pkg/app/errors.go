package app

import (
	"strings"

	"github.com/go-errors/errors"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/samber/lo"
)

// knownError takes an error and tells us whether it's an error that we know about where we can print a nicely formatted version of it rather than panicking with a stack trace
func knownError(tr *i18n.TranslationSet, err error) (string, bool) {
	var quitWithMessage types.ErrQuitWithMessage
	if errors.As(err, &quitWithMessage) {
		return quitWithMessage.Message, true
	}

	errorMessage := err.Error()

	knownErrorMessages := []string{tr.BareRepoNotSupported}

	if lo.Contains(knownErrorMessages, errorMessage) {
		return errorMessage, true
	}

	// Fork: these messages name the current directory, so they are made here; see notInRepositoryMessage.
	if strings.Contains(errorMessage, "fatal: not a git repository") {
		return notInRepositoryMessage(tr), true
	}
	if strings.Contains(errorMessage, "getwd: no such file or directory") {
		return tr.CurrentDirectoryGone, true
	}

	return "", false
}

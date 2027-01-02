package oscommands

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"syscall"

	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// noOutputError is the failure of a command that printed nothing. It keeps the
// exit error, so that callers can still tell how the command ended.
type noOutputError struct {
	text    string
	exitErr error
}

func (e *noOutputError) Error() string { return e.text }

func (e *noOutputError) Unwrap() error { return e.exitErr }

// noOutputFailure returns the error for a command that failed and printed nothing:
// it names the command as the command log does, with its exit code, or with the
// signal that stopped it. It returns nil when err is not the exit of the process.
func noOutputFailure(cmdObj *CmdObj, err error) error {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return nil
	}

	tr := i18n.EnglishTranslationSet()
	command := failedCommandText(cmdObj)
	if status, ok := exitErr.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		signal := fmt.Sprintf("signal %d (%s)", int(status.Signal()), status.Signal().String())
		return &noOutputError{text: fmt.Sprintf(tr.CommandStoppedBySignal, command, signal), exitErr: err}
	}
	return &noOutputError{text: fmt.Sprintf(tr.CommandFailedNoOutput, command, strconv.Itoa(exitErr.ExitCode())), exitErr: err}
}

// failedCommandText is the command as the command log shows it (arguments with
// spaces in quotes), in one line and shortened. A password in a URL is removed.
func failedCommandText(cmdObj *CmdObj) string {
	args := lo.Map(cmdObj.GetCmd().Args, func(arg string, _ int) string {
		words := lo.Map(strings.Fields(arg), func(word string, _ int) string {
			return utils.WithoutURLPassword(word)
		})
		text := strings.Join(words, " ")
		if strings.Contains(text, " ") {
			return `"` + text + `"`
		}
		return text
	})
	return utils.TruncateWithEllipsis(strings.Join(args, " "), 80)
}

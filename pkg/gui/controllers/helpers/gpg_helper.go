package helpers

import (
	"errors"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type GpgHelper struct {
	c *HelperCommon
}

func NewGpgHelper(c *HelperCommon) *GpgHelper {
	return &GpgHelper{
		c: c,
	}
}

// failedAction names what failed in the error, such as "The commit failed"; see
// commitFailedError.
func (self *GpgHelper) WithGpgHandling(
	cmdObj *oscommands.CmdObj,
	configKey git_commands.GpgConfigKey,
	waitingStatus string,
	failedAction string,
	onSuccess func() error,
	refreshScope []types.RefreshableView,
) error {
	refreshOptions := types.RefreshOptions{Scope: refreshScope}
	return self.withGpgHandling(
		cmdObj, configKey, waitingStatus, failedAction, onSuccess, refreshOptions, refreshOptions)
}

// WithGpgHandlingAndSelectHeadCommit is like WithGpgHandling, but on success it
// selects the new HEAD commit rather than restoring the previous selection. For
// committing, where the commit we just created is the one we want selected.
func (self *GpgHelper) WithGpgHandlingAndSelectHeadCommit(
	cmdObj *oscommands.CmdObj,
	configKey git_commands.GpgConfigKey,
	waitingStatus string,
	failedAction string,
	onSuccess func() error,
) error {
	failureRefreshOptions := types.RefreshOptions{}
	successRefreshOptions := types.RefreshOptions{CommitSelection: types.SelectHeadCommit}
	return self.withGpgHandling(
		cmdObj, configKey, waitingStatus, failedAction, onSuccess, failureRefreshOptions, successRefreshOptions)
}

// Currently there is a bug where if we switch to a subprocess from within
// WithWaitingStatus we get stuck there and can't return to lazygit. We could
// fix this bug, or just stop running subprocesses from within there, given that
// we don't need to see a loading status if we're in a subprocess.
func (self *GpgHelper) withGpgHandling(
	cmdObj *oscommands.CmdObj,
	configKey git_commands.GpgConfigKey,
	waitingStatus string,
	failedAction string,
	onSuccess func() error,
	failureRefreshOptions types.RefreshOptions,
	successRefreshOptions types.RefreshOptions,
) error {
	useSubprocess := self.c.Git().Config.NeedsGpgSubprocess(configKey)
	if useSubprocess {
		success, err := self.c.RunSubprocess(cmdObj.ReturnWithoutPrompt(nil))
		if success && onSuccess != nil {
			if err := onSuccess(); err != nil {
				return err
			}
		}
		if success {
			self.c.Refresh(successRefreshOptions)
		} else {
			self.c.Refresh(failureRefreshOptions)
			// Fork: see takeIdentityRefusal.
			if err == nil && self.takeIdentityRefusal() {
				return nil
			}
		}

		return err
	}

	return self.runAndStream(
		cmdObj, waitingStatus, failedAction, onSuccess, failureRefreshOptions, successRefreshOptions)
}

func (self *GpgHelper) runAndStream(
	cmdObj *oscommands.CmdObj,
	waitingStatus string,
	failedAction string,
	onSuccess func() error,
	failureRefreshOptions types.RefreshOptions,
	successRefreshOptions types.RefreshOptions,
) error {
	return self.c.WithWaitingStatus(waitingStatus, func(gocui.Task) error {
		if err := cmdObj.StreamOutput().Run(); err != nil {
			self.c.RefreshFromWorker(failureRefreshOptions)
			// Fork: a commit that was stopped with Escape did not fail by itself.
			if errors.Is(err, oscommands.ErrCommandStopped) {
				return err
			}
			// Fork: see takeIdentityRefusal.
			if self.takeIdentityRefusal() {
				return nil
			}
			return self.commitFailedError(failedAction)
		}

		if onSuccess != nil {
			if err := onSuccess(); err != nil {
				return err
			}
		}

		self.c.RefreshFromWorker(successRefreshOptions)
		return nil
	})
}

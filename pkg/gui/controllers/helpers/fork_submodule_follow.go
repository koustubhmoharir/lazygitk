package helpers

import (
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// SubmoduleFollow updates the submodules after a checkout, fast-forward, hard
// reset, merge or rebase (docs-master/fork/Guide.md). CaptureSubmodules goes
// just before the Git command, Follow after it and before the refresh, so that
// Files is right the first time, and Report after the refresh. Its methods do
// nothing on nil, for a command that the submodules are not to follow.
type SubmoduleFollow struct {
	c          *HelperCommon
	git        *commands.GitCommand
	generation int

	snapshot git_commands.SubmoduleSnapshot
	// operations is what the parent had in progress before the command.
	operations []bool
	captureErr error

	failures  []string
	leftAlone []string
}

// CaptureSubmodules records the state before a Git command of the repository
// that the action started in. It only reads; call it from a worker.
func CaptureSubmodules(c *HelperCommon, git *commands.GitCommand, generation int) *SubmoduleFollow {
	follow := &SubmoduleFollow{c: c, git: git, generation: generation}
	follow.snapshot, follow.captureErr = git.Submodule.CaptureSubmodules()
	// Without submodules there is nothing more to read.
	if follow.captureErr == nil && len(follow.snapshot) > 0 {
		follow.operations, follow.captureErr = operationsInProgress(git)
	}
	return follow
}

// Keep leaves the submodules that are, or contain, one of the paths exactly as
// they are.
func (self *SubmoduleFollow) Keep(paths []string) {
	self.snapshot = self.snapshot.Keeping(paths)
}

// Follow updates the submodules that the command, which ended with commandErr,
// left behind. It does nothing when the command failed or left the parent in the
// middle of an operation; g u s updates then. It can fetch, so call it from a
// worker.
func (self *SubmoduleFollow) Follow(task gocui.Task, commandErr error) {
	if self == nil || commandErr != nil || !self.sameRepository() {
		return
	}
	if self.captureErr != nil {
		self.fail(self.captureErr)
		return
	}
	if len(self.snapshot) == 0 {
		return
	}
	operations, err := operationsInProgress(self.git)
	if err != nil {
		self.fail(err)
		return
	}
	for i, inProgress := range operations {
		// One from before the command, such as a bisect, is not its stop.
		if inProgress && !self.operations[i] {
			return
		}
	}

	_ = self.c.RunWithWaitingStatus(self.c.Tr.UpdatingSubmodulesStatus, task, func(task gocui.Task) error {
		result := self.git.Submodule.FollowSubmodules(self.snapshot, task)
		for _, failure := range result.Failed {
			self.failures = append(self.failures, SubmoduleFailure(failure.Path, failure.Err))
		}
		self.leftAlone = result.LeftAlone
		return nil
	})
}

// Report queues what was not updated on the UI thread. Nothing is said when
// every submodule followed.
func (self *SubmoduleFollow) Report() {
	if self == nil || (len(self.failures) == 0 && len(self.leftAlone) == 0) {
		return
	}
	self.c.OnUIThread(func() error {
		self.Show()
		return nil
	})
}

// Show is Report for a caller that is on the UI thread.
func (self *SubmoduleFollow) Show() {
	if self == nil || !self.sameRepository() {
		return
	}
	if len(self.failures) > 0 {
		self.c.Alert(self.c.Tr.SubmodulesNotUpdatedTitle, strings.Join(self.failures, "\n"))
	}
	self.ToastLeftAlone()
}

// Failures has one entry per failure. A caller with an alert of its own puts
// them into it, because a second alert would be dropped while the first is open,
// and calls ToastLeftAlone instead of Show.
func (self *SubmoduleFollow) Failures() []string {
	if self == nil || !self.sameRepository() {
		return nil
	}
	return slices.Clone(self.failures)
}

func (self *SubmoduleFollow) ToastLeftAlone() {
	if self == nil || !self.sameRepository() || len(self.leftAlone) == 0 {
		return
	}
	self.c.Toast(utils.ResolvePlaceholderString(self.c.Tr.SubmodulesLeftAtOwnCommit,
		map[string]string{"paths": strings.Join(self.leftAlone, ", ")}))
}

func (self *SubmoduleFollow) sameRepository() bool {
	return self.c.Git() == self.git && self.c.State().GetRepoGeneration() == self.generation
}

// fail records that no submodule could be looked at.
func (self *SubmoduleFollow) fail(err error) {
	self.failures = append(self.failures, utils.ResolvePlaceholderString(self.c.Tr.SubmodulesStateUnreadable,
		map[string]string{"error": indentError(err)}))
}

// SubmoduleFailure is the line of an alert for a submodule that was not
// updated.
func SubmoduleFailure(path string, err error) string {
	return promptmark.Folder(path) + ": " + indentError(err)
}

// indentError keeps the layout of Git's error under the line that it follows.
func indentError(err error) string {
	return strings.ReplaceAll(strings.TrimSpace(err.Error()), "\n", "\n  ")
}

// operationsInProgress says which of merge, rebase, cherry-pick, revert and
// bisect the repository is in the middle of.
func operationsInProgress(git *commands.GitCommand) ([]bool, error) {
	var result []bool
	for _, check := range []func() (bool, error){
		git.Status.IsInMergeState,
		git.Status.IsInRebase,
		git.Status.IsInCherryPick,
		git.Status.IsInRevert,
	} {
		inProgress, err := check()
		if err != nil {
			return nil, err
		}
		result = append(result, inProgress)
	}
	return append(result, git.Bisect.GetInfo().Started()), nil
}

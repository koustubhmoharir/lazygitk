package helpers

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/i18n"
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
	leftAlone []git_commands.SubmoduleLeftAlone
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
			self.failures = append(self.failures, SubmoduleFailure(self.c.Tr, failure.Path, failure.Err))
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

// Show is Report for a caller that is on the UI thread. One submodule that was
// left alone is a toast, unless its line is long; otherwise the lines are in an
// alert.
func (self *SubmoduleFollow) Show() {
	if self == nil || !self.sameRepository() {
		return
	}
	lines := self.Lines()
	if len(lines) == 0 {
		return
	}
	if len(self.failures) == 0 && len(lines) == 1 && utf8.RuneCountInString(lines[0]) <= 100 {
		self.c.Toast(lines[0])
		return
	}
	self.c.Alert(self.c.Tr.SubmodulesNotUpdatedTitle, strings.Join(lines, "\n"))
}

// Lines has a line for each failure, and then for each submodule that was left
// alone. A caller with an alert of its own puts them into it, because a second
// alert would be dropped while the first is open, and does not call Show.
func (self *SubmoduleFollow) Lines() []string {
	if self == nil || !self.sameRepository() {
		return nil
	}
	lines := slices.Clone(self.failures)
	for _, left := range self.leftAlone {
		lines = append(lines, leftAloneLine(self.c.Tr, left))
	}
	return lines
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
// updated. A refused update is worded as the update's.
func SubmoduleFailure(tr *i18n.TranslationSet, path string, err error) string {
	var way *git_commands.SubmoduleInTheWay
	if errors.As(err, &way) {
		return InTheWayError(tr, tr.SubmoduleInTheWayUpdate, map[string]string{"path": path}, err).Error()
	}
	return promptmark.Folder(path) + ": " + indentError(err)
}

// leftAloneLine says in a line why a submodule was not moved to the commit that
// is recorded now. The reasons are plain text, as a toast or alert shows them.
func leftAloneLine(tr *i18n.TranslationSet, left git_commands.SubmoduleLeftAlone) string {
	values := map[string]string{
		"path":     left.Path,
		"head":     utils.ShortHash(left.Head),
		"recorded": utils.ShortHash(left.Recorded),
		"inner":    left.Inner,
		"counts":   leftAloneCounts(tr, left),
	}
	template := tr.SubmoduleLeftAloneUnknown
	switch left.Reason {
	case git_commands.SubmoduleLeftAloneElsewhere:
		template = tr.SubmoduleLeftAloneElsewhere
	case git_commands.SubmoduleLeftAloneInside:
		template = tr.SubmoduleLeftAloneInside
	case git_commands.SubmoduleLeftAloneKept:
		template = tr.SubmoduleLeftAloneKept
	}
	return utils.ResolvePlaceholderString(template, values)
}

// leftAloneCounts says how far the submodule's commit is from the recorded one,
// in brackets with a leading space, or "" when it was not counted.
func leftAloneCounts(tr *i18n.TranslationSet, left git_commands.SubmoduleLeftAlone) string {
	if !left.Counted {
		return ""
	}
	ahead, behind := strconv.Itoa(left.Ahead), strconv.Itoa(left.Behind)
	switch {
	case left.Ahead > 0 && left.Behind > 0:
		return " " + utils.ResolvePlaceholderString(tr.SubmoduleAheadBehind,
			map[string]string{"ahead": ahead, "behind": behind})
	case left.Ahead > 0:
		return " " + utils.ResolvePlaceholderString(tr.SubmoduleAhead, map[string]string{"count": ahead})
	case left.Behind > 0:
		return " " + utils.ResolvePlaceholderString(tr.SubmoduleBehind, map[string]string{"count": behind})
	}
	return ""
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

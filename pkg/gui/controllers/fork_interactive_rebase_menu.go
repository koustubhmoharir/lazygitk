package controllers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/stefanhaller/git-todo-parser/todo"
)

// Fork: g i opens a menu that chooses where an interactive rebase starts, and it is the only
// way to start one with a pause from Commits. Edit, move up and move down, and the drag of a
// commit, act only on the todo list of a rebase that is paused; outside a rebase they say how
// to start one (see startInteractiveRebaseFirstReason).
//
// The menu's items act on what was selected when it opened. The commit list and the
// selection are captured then, and the start uses only those values.

// quickStartInteractiveRebase is the g i handler. It replaces upstream's direct start from
// the base commit of the branch, or from the selected commit, with the menu.
func (self *LocalCommitsController) quickStartInteractiveRebase() error {
	selectedCommits, startIdx, _ := self.context().GetSelectedItems()

	branchItem, err := self.branchInteractiveRebaseItem()
	if err != nil {
		return err
	}
	selectedItem, err := self.selectedInteractiveRebaseItem(selectedCommits, startIdx)
	if err != nil {
		return err
	}

	return self.c.Menu(types.CreateMenuOptions{
		Title: self.c.Tr.QuickStartInteractiveRebase,
		Items: []*types.MenuItem{branchItem, selectedItem},
	})
}

// branchInteractiveRebaseItem starts from the base commit of the checked-out branch, as upstream's
// quick start did. The commits and the base come from Git. If the branch has no base to start
// from, the item is disabled with the reason.
func (self *LocalCommitsController) branchInteractiveRebaseItem() (*types.MenuItem, error) {
	item := &types.MenuItem{
		CommandID: "commit.rebase-interactive.branch",
		Verb:      "interactive-rebase",
		Label:     self.c.Tr.InteractiveRebaseBranchItem,
		Keys:      menuKey('b'),
	}

	base, err := self.captureBranchBase()
	if err != nil {
		item.DisabledReason = &types.DisabledReason{Text: err.Error(), ShowErrorInPanel: true}
		return item, nil
	}

	count, err := self.c.Git().Commit.CountCommitsAbove(base.targets.Commits[0].Hash())
	if err != nil {
		return nil, err
	}
	item.Label = self.interactiveRebaseItemLabel(self.c.Tr.InteractiveRebaseBranchItem, count)
	item.OnPress = func() error {
		return self.startInteractiveRebaseWithEdit(base)
	}
	return item, nil
}

// captureBranchBase captures the base that the quick start rebases the checked-out branch from,
// as a target of its own. Git finds it; a branch with no base has the reason as its error.
func (self *LocalCommitsController) captureBranchBase() (*historyTarget, error) {
	_, base, err := self.c.Git().Rebase.CurrentBranchCommits(self.c.Model().MainBranches)
	if errors.Is(err, git_commands.ErrRebaseUnbornHead) {
		return nil, errors.New(self.c.Tr.RebaseUnbornBranch)
	}
	if err != nil {
		var noOwn *git_commands.NoOwnCommitsError
		if errors.As(err, &noOwn) {
			return nil, errors.New(noOwnCommitsText(self.c.Tr, noOwn.Reason))
		}
		return nil, err
	}
	return captureHistoryTarget(self.c, base)
}

// noOwnCommitsText says why the checked-out branch has no commits to rebase.
func noOwnCommitsText(tr *i18n.TranslationSet, reason git_commands.NoOwnCommitsReason) string {
	switch reason {
	case git_commands.NoOwnCommitsHeadMerge:
		return tr.NoOwnCommitsMerge
	case git_commands.NoOwnCommitsOnMain:
		return tr.NoOwnCommitsOnMain
	default:
		return tr.NoOwnCommitsRoot
	}
}

// selectedInteractiveRebaseItem starts the rebase from the selected commits, as edit does
// outside a rebase. It uses the cursor or a range, so an explicit set disables it. The targets
// are captured when the menu opens; a refusal from Git is the item's disabled reason.
func (self *LocalCommitsController) selectedInteractiveRebaseItem(
	selectedCommits []*models.Commit, startIdx int,
) (*types.MenuItem, error) {
	item := &types.MenuItem{
		CommandID: "commit.rebase-interactive.selected",
		Verb:      "interactive-rebase",
		Label:     self.c.Tr.InteractiveRebaseSelectedItem,
		Keys:      menuKey('s'),
		Tooltip:   self.c.Tr.InteractiveRebaseSelectedTooltip,
	}

	if self.context().HasCommitSet() {
		item.DisabledReason = &types.DisabledReason{Text: self.c.Tr.ClearCommitSelectionFirst}
		return item, nil
	}
	if len(selectedCommits) == 0 {
		item.DisabledReason = &types.DisabledReason{Text: self.c.Tr.NoItemSelected}
		return item, nil
	}

	target, err := captureHistoryTarget(self.c, commitHashes(selectedCommits)...)
	if err != nil {
		item.DisabledReason = &types.DisabledReason{Text: err.Error(), ShowErrorInPanel: true}
		return item, nil
	}

	// The rebase starts at the oldest selected commit, which is the last of the targets.
	oldest := target.targets.Commits[target.targets.Count-1]
	count, err := self.c.Git().Commit.CountCommitsAbove(oldest.Hash())
	if err != nil {
		return nil, err
	}
	label := self.c.Tr.InteractiveRebaseSelectedItem
	// The rebase pauses at each of the commits, which a collapsed row doesn't show.
	if self.context().SelectionHidesCommits() {
		label = fmt.Sprintf(self.c.Tr.InteractiveRebaseCollapsedItem, len(selectedCommits))
	}
	item.Label = self.interactiveRebaseItemLabel(label, count)
	item.OnPress = func() error {
		return self.startEditRebase(target)
	}
	return item, nil
}

// interactiveRebaseItemLabel appends how many commits the rebase replays after its pause.
func (self *LocalCommitsController) interactiveRebaseItemLabel(label string, count int) string {
	countText := fmt.Sprintf(self.c.Tr.ReplayCommitsMany, count)
	if count == 1 {
		countText = fmt.Sprintf(self.c.Tr.ReplayCommitsOne, count)
	}
	return fmt.Sprintf(self.c.Tr.InteractiveRebaseItemWithCount, label, countText)
}

// startEditRebase is the part of edit that starts a rebase outside one, on the targets captured
// when the menu opened. A non-merge commit is edited with a rebase that changes the actions of
// the selection; a merge commit starts the rebase at that commit instead, because it cannot be
// set to edit.
func (self *LocalCommitsController) startEditRebase(target *historyTarget) error {
	oldest := target.targets.Commits[target.targets.Count-1]
	if !oldest.IsMerge() {
		return self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{
			Message:              self.c.Tr.RebasingStatus,
			HideWorkingTreeState: true,
		}, func(gocui.Task) error {
			// Fork: the start is reviewed for ignored files; see fork_rebase_ignored_review.go.
			return runWithIgnoredRebaseReview(self.c, func(rebase *git_commands.RebaseCommands) error {
				if err := target.verify(); err != nil {
					return err
				}
				return rebase.InteractiveRebase(target.targets.Commits, 0, target.targets.Count-1, todo.Edit, "")
			}, func(err error) error {
				return self.c.Helpers().MergeAndRebase.CheckMergeOrRebaseWithRefreshOptions(
					err, types.RefreshOptions{BatchUIUpdates: true})
			})
		})
	}

	return self.startInteractiveRebaseWithEdit(target)
}

// startInteractiveRebaseFirstReason disables edit, move up and move down outside a rebase.
// It applies exactly when no rebase state is set; during a cherry-pick, revert or merge the
// reasons of the command itself still apply. The key is read from the binding, so it names
// the key that the user has.
func (self *LocalCommitsController) startInteractiveRebaseFirstReason() *types.DisabledReason {
	if self.isRebasing() {
		return nil
	}

	key := self.c.CommandKeyLabel("commit.rebase-interactive", self.context().GetViewName())
	if key == "" {
		return &types.DisabledReason{Text: self.c.Tr.StartInteractiveRebaseFirst}
	}
	return &types.DisabledReason{Text: fmt.Sprintf(self.c.Tr.StartInteractiveRebaseFirstWithKey, key)}
}

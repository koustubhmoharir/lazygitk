package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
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
	commits := self.c.Model().Commits
	selectedCommits, startIdx, endIdx := self.context().GetSelectedItems()

	branchItem, err := self.branchInteractiveRebaseItem()
	if err != nil {
		return err
	}
	selectedItem, err := self.selectedInteractiveRebaseItem(commits, selectedCommits, startIdx, endIdx)
	if err != nil {
		return err
	}

	return self.c.Menu(types.CreateMenuOptions{
		Title: self.c.Tr.QuickStartInteractiveRebase,
		Items: []*types.MenuItem{branchItem, selectedItem},
	})
}

// branchInteractiveRebaseItem starts from the base commit of the branch, as upstream's quick
// start did. If there is no base, the item is disabled with the reason.
func (self *LocalCommitsController) branchInteractiveRebaseItem() (*types.MenuItem, error) {
	item := &types.MenuItem{
		CommandID: "commit.rebase-interactive.branch",
		Verb:      "interactive-rebase",
		Label:     self.c.Tr.InteractiveRebaseBranchItem,
		Keys:      menuKey('b'),
	}

	base, err := self.findCommitForQuickStartInteractiveRebase()
	if err != nil {
		item.DisabledReason = &types.DisabledReason{Text: err.Error(), ShowErrorInPanel: true}
		return item, nil
	}

	count, err := self.c.Git().Commit.CountCommitsAbove(base.Hash())
	if err != nil {
		return nil, err
	}
	item.Label = self.interactiveRebaseItemLabel(self.c.Tr.InteractiveRebaseBranchItem, count)
	item.OnPress = func() error {
		return self.startInteractiveRebaseWithEdit([]*models.Commit{base})
	}
	return item, nil
}

// selectedInteractiveRebaseItem starts the rebase from the selected commits, as edit does
// outside a rebase. It uses the cursor or a range, so an explicit set disables it.
func (self *LocalCommitsController) selectedInteractiveRebaseItem(
	commits []*models.Commit, selectedCommits []*models.Commit, startIdx int, endIdx int,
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
	if len(selectedCommits) == 0 || endIdx < 0 || endIdx >= len(commits) {
		item.DisabledReason = &types.DisabledReason{Text: self.c.Tr.NoItemSelected}
		return item, nil
	}

	// The rebase starts at the oldest selected commit, which is the last of the range.
	count, err := self.c.Git().Commit.CountCommitsAbove(commits[endIdx].Hash())
	if err != nil {
		return nil, err
	}
	item.Label = self.interactiveRebaseItemLabel(self.c.Tr.InteractiveRebaseSelectedItem, count)
	item.OnPress = func() error {
		return self.startEditRebase(commits, selectedCommits, startIdx, endIdx)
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

// startEditRebase is the part of edit that starts a rebase outside one, on the commits and
// selection captured when the menu opened. A non-merge commit is edited with a rebase that
// changes the actions of the selection; a merge commit starts the rebase at that commit
// instead, because it cannot be set to edit.
func (self *LocalCommitsController) startEditRebase(
	commits []*models.Commit, selectedCommits []*models.Commit, startIdx int, endIdx int,
) error {
	if !commits[endIdx].IsMerge() {
		return self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{
			Message:              self.c.Tr.RebasingStatus,
			HideWorkingTreeState: true,
		}, func(gocui.Task) error {
			// Fork: the start is reviewed for ignored files; see fork_rebase_ignored_review.go.
			return runWithIgnoredRebaseReview(self.c, func(rebase *git_commands.RebaseCommands) error {
				return rebase.InteractiveRebase(commits, startIdx, endIdx, todo.Edit, "")
			}, func(err error) error {
				return self.c.Helpers().MergeAndRebase.CheckMergeOrRebaseWithRefreshOptions(
					err, types.RefreshOptions{BatchUIUpdates: true})
			})
		})
	}

	return self.startInteractiveRebaseWithEdit(selectedCommits)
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

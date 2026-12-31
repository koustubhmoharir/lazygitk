package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// selectedResetBindings are s h, s m and s s, which reset the current branch to the
// selected item. selection says why no item can be the target; a soft reset is also
// unavailable while Git refuses one.
func selectedResetBindings(c *ControllerCommon, selection func() *types.DisabledReason, reset func(string) error) []*types.Binding {
	soft := func() *types.DisabledReason {
		if reason := selection(); reason != nil {
			return reason
		}
		return resetSoftRefusal(c)
	}
	return []*types.Binding{
		{CommandID: "branch.reset.hard", Verb: "reset-hard", Description: c.Tr.Actions.HardReset, OpensMenu: true, GetDisabledReason: selection, Handler: func() error { return reset("hard") }},
		{CommandID: "branch.reset.mixed", Verb: "reset-mixed", Description: c.Tr.Actions.MixedReset, OpensMenu: true, GetDisabledReason: selection, Handler: func() error { return reset("mixed") }},
		{CommandID: "branch.reset.soft", Verb: "reset-soft", Description: c.Tr.Actions.SoftReset, OpensMenu: true, GetDisabledReason: soft, Handler: func() error { return reset("soft") }},
	}
}

// resetSoftRefusal is why Git refuses a soft reset in the working tree's state, as the
// model shows it, or nil. The reset asks Git again when it runs.
func resetSoftRefusal(c *ControllerCommon) *types.DisabledReason {
	state := c.Model().WorkingTreeStateAtLastCommitRefresh
	hasUnmerged := lo.SomeBy(c.Model().Files, func(file *models.File) bool { return file.HasMergeConflicts })
	reason := helpers.ResetSoftRefusalText(c.Tr, state.Merging, hasUnmerged)
	if reason == "" {
		return nil
	}
	return &types.DisabledReason{Text: reason}
}

// resetSelectionReason says why the selected commit can't be the target of a reset, or nil.
func (self *BasicCommitsController) resetSelectionReason() *types.DisabledReason {
	selected, start, end := self.context.GetSelectedItems()
	if set, ok := self.context.(context.CommitSetHolder); ok && set.MultiSelectActive() || len(selected) > 1 || start != end {
		return &types.DisabledReason{Text: self.c.Tr.ResetSeveralCommits}
	}
	if len(selected) != 1 || selected[0] == nil || !isFullSelectedCommitOID(selected[0].Hash()) {
		return &types.DisabledReason{Text: self.c.Tr.ResetSelectCommit}
	}
	return nil
}

// resetSelectionReason says why the selected branch can't be the target of a reset, or nil.
func (self *BranchesController) resetSelectionReason() *types.DisabledReason {
	if self.context().GetList().AreMultipleItemsSelected() {
		return &types.DisabledReason{Text: self.c.Tr.ResetSeveralBranches}
	}
	if self.getSelectedItem() == nil {
		return &types.DisabledReason{Text: self.c.Tr.ResetSelectCommit}
	}
	return nil
}

func (self *BasicCommitsController) addSelectedResetBindings(bindings []*types.Binding) []*types.Binding {
	reset := func(mode string) error {
		return self.withItem(func(commit *models.Commit) error {
			return helpers.ResetCurrentToCapturedSourceMode(self.c.HelperCommon, commit.Hash(), commit.Hash(), mode)
		})()
	}
	return append(selectedResetBindings(self.c, self.resetSelectionReason, reset), bindings...)
}

func (self *BranchesController) addSelectedResetBindings(bindings []*types.Binding) []*types.Binding {
	reset := func(mode string) error {
		return self.withItem(func(branch *models.Branch) error {
			return helpers.ResetCurrentToCapturedSourceMode(self.c.HelperCommon, branch.Name, branch.FullRefName(), mode)
		})()
	}
	return append(selectedResetBindings(self.c, self.resetSelectionReason, reset), bindings...)
}

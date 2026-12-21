package controllers

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// mergeCommitTip resolves the selected commit to a local branch before opening
// the captured branch merge flow. The flow revalidates the selected object ID.
func (self *LocalCommitsController) mergeCommitTip() error {
	commits, start, end := self.context().GetSelectedItems()
	if len(commits) != 1 || start != end || commits[0] == nil {
		return errors.New("select one commit")
	}
	oid := commits[0].Hash()
	branches := branchSyncCommitTips(oid, self.c.Model().Branches)
	if len(branches) == 0 {
		return errors.New("selected commit is not a local branch tip")
	}
	open := func(branch *models.Branch) error {
		if branch.Head {
			return helpers.MergeFetchedTrackingAt(self.c.HelperCommon, branch.FullRefName(), oid)
		}
		return helpers.MergeBranchTipIntoCurrent(self.c.HelperCommon, branch.FullRefName(), oid)
	}
	if len(branches) == 1 {
		return open(branches[0])
	}
	items := make([]*types.MenuItem, 0, len(branches))
	for _, branch := range branches {
		items = append(items, &types.MenuItem{CommandID: "branch.merge-selected-into-current.choose-tip", Verb: "merge", Label: branch.Name, OpensMenu: true, OnPress: func() error { return open(branch) }})
	}
	return self.c.Menu(types.CreateMenuOptions{Title: "Choose branch at selected commit", Items: items})
}

func (self *LocalCommitsController) mergeCommitTipBinding(opts types.KeybindingsOpts) *types.Binding {
	return &types.Binding{CommandID: "branch.merge-selected-into-current", Verb: "merge", Keys: opts.GetKeys(opts.Config.Branches.MergeIntoCurrentBranch), Handler: self.mergeCommitTip, GetDisabledReason: func() *types.DisabledReason {
		commits, start, end := self.context().GetSelectedItems()
		if len(commits) != 1 || start != end || commits[0] == nil {
			return &types.DisabledReason{Text: "select one commit"}
		}
		if len(branchSyncCommitTips(commits[0].Hash(), self.c.Model().Branches)) == 0 {
			return &types.DisabledReason{Text: "selected commit is not a local branch tip", Inapplicable: true}
		}
		return nil
	}, Description: self.c.Tr.BranchSyncMergeSelectedIntoCurrent, Tooltip: self.c.Tr.MergeBranchTooltip, OpensMenu: true}
}

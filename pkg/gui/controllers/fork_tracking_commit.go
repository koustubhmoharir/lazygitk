package controllers

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Both operations start from a local tip. Capture the repository, name and
// commit before the chooser opens. The worker revalidates the commit in Git.
func (self *LocalCommitsController) chooseCommitTip(commandID, verb string, open func(*branchSyncTarget, string, bool) error) error {
	oid, branches, reason := self.branchTipSelection()
	if reason != nil {
		return errors.New(reason.Text)
	}
	items := make([]*types.MenuItem, 0, len(branches))
	for _, branch := range branches {
		target := newBranchSyncTarget(self.c, branchSyncSource{name: branch.Name, selected: true})
		current := branch.Head
		choose := func() error {
			if err := target.checkRepository(); err != nil {
				return err
			}
			return open(target, oid, current)
		}
		if len(branches) == 1 {
			return choose()
		}
		items = append(items, &types.MenuItem{
			CommandID: commandID, Verb: verb, Label: branch.Name,
			OpensMenu: verb == "merge", OnPress: choose,
		})
	}
	return self.c.Menu(types.CreateMenuOptions{Title: "Choose branch at selected commit", Items: items})
}

func (self *LocalCommitsController) mergeCommitTip() error {
	return self.chooseCommitTip("branch.merge-selected-into-current.choose-tip", "merge", func(target *branchSyncTarget, oid string, current bool) error {
		ref := "refs/heads/" + target.source.name
		if current {
			return helpers.MergeFetchedTrackingAt(self.c.HelperCommon, ref, oid)
		}
		return helpers.MergeBranchTipIntoCurrent(self.c.HelperCommon, ref, oid)
	})
}

func (self *LocalCommitsController) fastForwardCommitTip() error {
	return self.chooseCommitTip("branch.fast-forward-selected.choose-tip", "fast-forward", func(target *branchSyncTarget, oid string, _ bool) error {
		return fastForwardCapturedTarget(target, []string{target.source.name}, oid)
	})
}

func (self *LocalCommitsController) branchTipSelection() (string, []*models.Branch, *types.DisabledReason) {
	commits, start, end := self.context().GetSelectedItems()
	if len(commits) != 1 || start != end || commits[0] == nil {
		return "", nil, &types.DisabledReason{Text: "select one commit"}
	}
	oid := commits[0].Hash()
	branches := branchSyncCommitTips(oid, self.c.Model().Branches)
	if len(branches) == 0 {
		return "", nil, &types.DisabledReason{Text: "selected commit is not a local branch tip", Inapplicable: true}
	}
	return oid, branches, nil
}

func (self *LocalCommitsController) mergeCommitTipBinding(opts types.KeybindingsOpts) *types.Binding {
	return &types.Binding{
		CommandID: "branch.merge-selected-into-current", Verb: "merge",
		Keys:    opts.GetKeys(opts.Config.Branches.MergeIntoCurrentBranch),
		Handler: self.mergeCommitTip,
		GetDisabledReason: func() *types.DisabledReason {
			_, _, reason := self.branchTipSelection()
			return reason
		},
		Description: self.c.Tr.BranchSyncMergeSelectedIntoCurrent,
		DescriptionFunc: func() string {
			_, branches, _ := self.branchTipSelection()
			if len(branches) > 1 {
				return "Choose a branch to merge…"
			}
			if len(branches) == 1 && branches[0].Head {
				return mergeTrackingLabel
			}
			return self.c.Tr.BranchSyncMergeSelectedIntoCurrent
		},
		Tooltip: self.c.Tr.MergeBranchTooltip, OpensMenu: true,
	}
}

const mergeTrackingLabel = "Merge or fast-forward from fetched tracking branch…"

func (self *LocalCommitsController) fastForwardCommitTipBinding(opts types.KeybindingsOpts) *types.Binding {
	return &types.Binding{
		CommandID: "branch.fast-forward-selected", Verb: "fast-forward",
		Keys:    opts.GetKeys(opts.Config.Branches.FastForward),
		Handler: self.fastForwardCommitTip,
		GetDisabledReason: func() *types.DisabledReason {
			_, _, reason := self.branchTipSelection()
			if reason == nil {
				return nil
			}
			// Not Inapplicable: that would hide the whole b group, so b would do nothing and
			// the following f would run the global Fetch. Keep the group open and show why.
			shown := *reason
			shown.Inapplicable = false
			return &shown
		},
		Description: self.c.Tr.BranchSyncFastForwardSelected,
		Tooltip:     self.c.Tr.BranchSyncFastForwardTooltip,
	}
}

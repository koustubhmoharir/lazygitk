package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// hardResetToHead is "Hard reset" of the reset menu of Files. It replaces
// upstream's confirmation and ResetHard: it looks at the submodules first, and
// asks what to do with those that have changes.
func (self *FilesController) hardResetToHead() error {
	target := newSubmoduleTarget(self.c, nil)
	return self.c.WithWaitingStatus(self.c.Tr.BranchSyncInspecting, func(gocui.Task) error {
		if err := target.checkRepository(); err != nil {
			return err
		}
		plan, err := target.git.Submodule.InspectSubmoduleReset("HEAD")
		if err != nil {
			return err
		}
		self.c.OnUIThread(func() error {
			if err := target.checkRepository(); err != nil {
				return err
			}
			said := helpers.SubmoduleResetSaid(self.c.Tr, plan)
			if said != "" {
				return helpers.OfferSubmoduleReset(self.c.HelperCommon, helpers.SubmoduleResetOffer{
					Title:  self.c.Tr.Actions.HardReset,
					Prompt: self.c.Tr.ResetHardConfirmation,
					Plan:   plan,
					Choose: func(stash bool) error { return self.runHardResetToHead(target, said, stash) },
				})
			}
			return self.c.ConfirmIf(helpers.IsWorkingTreeDirtyExceptSubmodules(self.c.Model().Files, self.c.Model().Submodules),
				types.ConfirmOpts{
					Title:         self.c.Tr.Actions.HardReset,
					Prompt:        self.c.Tr.ResetHardConfirmation,
					HandleConfirm: func() error { return self.runHardResetToHead(target, said, false) },
				})
		})
		return nil
	})
}

func (self *FilesController) runHardResetToHead(target *submoduleTarget, said string, stash bool) error {
	if err := target.checkRepository(); err != nil {
		return err
	}
	self.c.LogAction(self.c.Tr.Actions.HardReset)
	return self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: self.c.Tr.ResettingStatus}, func(task gocui.Task) error {
		if err := target.checkRepository(); err != nil {
			return err
		}
		plan, err := helpers.ReinspectSubmoduleReset(self.c.HelperCommon, target.git, "HEAD", said)
		if err != nil {
			self.c.RefreshFromWorker(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES, types.SUBMODULES}})
			return err
		}
		report, err := helpers.ResetWithSubmodules(self.c.HelperCommon, target.git, target.generation, task, plan, stash,
			func() error { return target.git.WorkingTree.ResetHardToHead(plan.HasSubmodules) })
		// Also after a failure: a part may have been done.
		scope := []types.RefreshableView{types.FILES}
		if plan.HasSubmodules {
			scope = append(scope, types.SUBMODULES)
		}
		self.c.RefreshFromWorker(types.RefreshOptions{Scope: scope})
		report()
		return err
	})
}

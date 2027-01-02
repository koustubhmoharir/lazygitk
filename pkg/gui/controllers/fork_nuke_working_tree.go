package controllers

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
)

// nukeWorkingTree is "Nuke working tree" of the reset menu of Files. It reads
// what happens to the submodules before asking.
func (self *FilesController) nukeWorkingTree() error {
	target := newSubmoduleTarget(self.c, nil)
	return self.c.WithWaitingStatus(self.c.Tr.InspectingSubmodulesStatus, func(gocui.Task) error {
		if err := target.checkRepository(); err != nil {
			return err
		}
		plan, err := target.git.Submodule.InspectSubmoduleNuke()
		if err != nil {
			return helpers.InTheWayError(self.c.Tr, self.c.Tr.SubmoduleInTheWayNuke, nil, err)
		}
		self.c.OnUIThread(func() error {
			if err := target.checkRepository(); err != nil {
				return err
			}
			prompt := nukePrompt(self.c.Tr, plan)
			self.c.Confirm(types.ConfirmOpts{
				Title:         self.c.Tr.Actions.NukeWorkingTree,
				Prompt:        prompt,
				HandleConfirm: func() error { return self.nuke(target, plan, prompt) },
			})
			return nil
		})
		return nil
	})
}

// nukePrompt says everything that the plan does to submodules.
func nukePrompt(tr *i18n.TranslationSet, plan git_commands.SubmoduleResetPlan) string {
	return helpers.JoinParagraphs(tr.NukeTreeConfirmation, helpers.StashedSubmodulesWarning(tr, plan.Stash),
		helpers.StagedCommitsWarning(tr, plan.Unstage), helpers.LeftBehindWarning(tr, plan.LeftBehind),
		helpers.NewSubmodulesNote(tr, plan.New))
}

func (self *FilesController) nuke(target *submoduleTarget, confirmed git_commands.SubmoduleResetPlan, prompt string) error {
	if err := target.checkRepository(); err != nil {
		return err
	}
	self.c.LogAction(self.c.Tr.Actions.NukeWorkingTree)
	return self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: self.c.Tr.ResettingStatus}, func(task gocui.Task) error {
		if err := target.checkRepository(); err != nil {
			return err
		}
		// Also after a failure: a part may have been done.
		scope := []types.RefreshableView{types.FILES}
		if confirmed.HasSubmodules {
			scope = append(scope, types.SUBMODULES)
		}
		defer self.c.RefreshFromWorker(types.RefreshOptions{Scope: scope})

		plan, err := target.git.Submodule.InspectSubmoduleNuke()
		if err != nil {
			return helpers.InTheWayError(self.c.Tr, self.c.Tr.SubmoduleInTheWayNuke, nil, err)
		}
		// Nothing is to happen that the confirmation did not say.
		if nukePrompt(self.c.Tr, plan) != prompt {
			return errors.New(self.c.Tr.SubmodulesChangedDiscardMsg)
		}
		if err := helpers.StashSubmoduleChanges(target.git, plan); err != nil {
			return err
		}
		if err := target.git.WorkingTree.ResetHardToHead(plan.HasSubmodules); err != nil {
			return err
		}
		if err := target.git.WorkingTree.RemoveUntrackedFiles(); err != nil {
			return err
		}

		failures := helpers.UpdateResetSubmodules(self.c.Tr, target.git, plan, task)
		self.c.OnUIThread(func() error {
			if len(failures) > 0 {
				helpers.AlertSubmoduleFailures(self.c.HelperCommon, failures)
			} else if self.c.UserConfig().Gui.AnimateExplosion {
				self.animateExplosion()
			}
			return nil
		})
		return nil
	})
}

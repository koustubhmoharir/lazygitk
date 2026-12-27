package controllers

import (
	"errors"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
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
			return err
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
func nukePrompt(tr *i18n.TranslationSet, plan git_commands.SubmoduleNukePlan) string {
	markPaths := func(paths []string) []string {
		return lo.Map(paths, func(p string, _ int) string { return promptmark.Path(p) })
	}
	stash, untracked := "", ""
	if len(plan.Stash) > 0 {
		stash = utils.ResolvePlaceholderString(tr.NukeStashesSubmodules,
			map[string]string{"paths": strings.Join(markPaths(plan.Stash), "\n")})
	}
	if len(plan.New) > 0 {
		untracked = utils.ResolvePlaceholderString(tr.NukeKeepsNewSubmodules,
			map[string]string{"paths": strings.Join(markPaths(plan.New), ", ")})
	}
	return joinParagraphs(tr.NukeTreeConfirmation, stash, stagedCommitsWarning(tr, plan.Unstage),
		leftBehindWarning(tr, plan.LeftBehind), untracked)
}

func (self *FilesController) nuke(target *submoduleTarget, confirmed git_commands.SubmoduleNukePlan, prompt string) error {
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
			return err
		}
		// Nothing is to happen that the confirmation did not say.
		if nukePrompt(self.c.Tr, plan) != prompt {
			return errors.New(self.c.Tr.SubmodulesChangedSinceConfirmation)
		}
		if err := target.git.Submodule.UnstageSubmoduleCommits(plan.Unstage); err != nil {
			return err
		}
		for _, p := range plan.Stash {
			if err := target.git.Submodule.Stash(&models.SubmoduleConfig{Path: p}); err != nil {
				return err
			}
		}
		if err := target.git.WorkingTree.ResetHardToHead(plan.HasSubmodules); err != nil {
			return err
		}
		if err := target.git.WorkingTree.RemoveUntrackedFiles(); err != nil {
			return err
		}

		var failures []string
		for _, p := range plan.Restored {
			if err := target.git.Submodule.UpdateToRecorded(&models.SubmoduleConfig{Path: p}, false, task); err != nil {
				failures = append(failures, helpers.SubmoduleFailure(p, err))
			}
		}
		self.c.OnUIThread(func() error {
			if len(failures) > 0 {
				self.c.Alert(self.c.Tr.SubmodulesNotUpdatedTitle, strings.Join(failures, "\n"))
			} else if self.c.UserConfig().Gui.AnimateExplosion {
				self.animateExplosion()
			}
			return nil
		})
		return nil
	})
}

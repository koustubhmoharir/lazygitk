package controllers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// renameCapturedBranch runs the selected-branch rename without consulting the
// branch list again. The name, repository instance, and repository generation
// captured here remain the target for every later prompt and callback.
func (self *BranchesController) renameCapturedBranch(name string) error {
	target := newBranchSyncTarget(self.c, branchSyncSource{name: name, selected: true})
	flow := &branchRenameFlow{controller: self, target: target}
	return target.inspect(func(info git_commands.BranchSyncInfo) error {
		flow.info = info
		// A branch in use by a Git operation can't be renamed, so refuse before asking for a name.
		if info.Reservation.Kind != "" && info.Reservation.Kind != "checkout" {
			return errors.New(helpers.BranchReservationText(self.c.HelperCommon, "rename", info.Name, info.Reservation))
		}
		return flow.promptName()
	})
}

type branchRenameFlow struct {
	controller *BranchesController
	target     *branchSyncTarget
	info       git_commands.BranchSyncInfo
}

func (flow *branchRenameFlow) promptName() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	flow.controller.c.Prompt(types.PromptOpts{
		Title:               fmt.Sprintf(flow.controller.c.Tr.BranchRenameNamePrompt, flow.info.Name),
		InitialContent:      flow.info.Name,
		PreserveWhitespace:  true,
		AllowEditSuggestion: true,
		HandleClose:         flow.target.checkRepository,
		HandleConfirm:       flow.prepare,
	})
	return nil
}

// prepare approves the rename of the captured branch to newName, and applies
// it. The rename changes only branch metadata, so the name is the only question.
func (flow *branchRenameFlow) prepare(newName string) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	return flow.controller.c.WithWaitingStatus(fmt.Sprintf(flow.controller.c.Tr.BranchRenameStatus, flow.info.Name), func(gocui.Task) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		plan, err := flow.target.git.Sync.PrepareBranchRename(flow.info.Name, flow.info.OID, newName)
		if err != nil {
			return flow.renameError(newName, err)
		}
		if !plan.NeedsUpdate() {
			return nil
		}
		return flow.apply(plan)
	})
}

// renameError says in the user's words why a rename to newName was refused.
func (flow *branchRenameFlow) renameError(newName string, err error) error {
	c := flow.controller.c
	var reserved git_commands.BranchReservedError
	switch {
	case errors.Is(err, git_commands.ErrBranchRenameExists):
		return fmt.Errorf(c.Tr.BranchRenameExists, newName)
	case errors.Is(err, git_commands.ErrBranchRenameConfigured):
		return fmt.Errorf(c.Tr.BranchRenameConfigured, newName, newName)
	case errors.As(err, &reserved):
		return errors.New(helpers.BranchReservationText(c.HelperCommon, "rename", flow.info.Name, reserved.Reservation))
	}
	return err
}

func (flow *branchRenameFlow) apply(plan git_commands.BranchRenamePlan) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	flow.controller.c.LogAction(flow.controller.c.Tr.Actions.RenameBranch)
	err := flow.target.git.Sync.ApplyBranchRename(plan)
	if repositoryErr := flow.target.checkRepository(); repositoryErr != nil {
		return errors.Join(err, repositoryErr)
	}
	if err != nil {
		flow.controller.c.RefreshFromWorker(types.RefreshOptions{Scope: []types.RefreshableView{types.BRANCHES, types.WORKTREES}})
		return flow.renameError(plan.NewName(), err)
	}
	if flow.info.UpstreamRemote != "" || flow.info.UpstreamRef != "" {
		flow.controller.c.OnUIThread(func() error {
			flow.controller.c.Toast(fmt.Sprintf(flow.controller.c.Tr.BranchRenamedTracking, plan.NewName(), flow.trackingName()))
			return nil
		})
	}
	flow.controller.c.RefreshFromWorker(types.RefreshOptions{
		Scope: []types.RefreshableView{types.BRANCHES, types.WORKTREES},
		Then: func() error {
			if err := flow.target.checkRepository(); err != nil {
				return err
			}
			for i, branch := range flow.controller.c.Model().Branches {
				if branch.Name == plan.NewName() {
					flow.controller.context().SetSelection(i)
					flow.controller.context().HandleRender()
					break
				}
			}
			return nil
		},
	})
	return nil
}

// trackingName names the branch that the renamed branch still tracks, such as origin/main.
func (flow *branchRenameFlow) trackingName() string {
	ref := helpers.ShortBranchName(flow.info.UpstreamRef)
	if flow.info.UpstreamRemote == "" || flow.info.UpstreamRemote == "." {
		return ref
	}
	return flow.info.UpstreamRemote + "/" + ref
}

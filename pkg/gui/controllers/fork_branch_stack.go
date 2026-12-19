package controllers

import (
	"errors"
	"slices"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
)

// Fork: the branches stacked below a branch are read from Git when the command runs, so
// the stack does not depend on which commits the Commits list loaded or how it is filtered
// (see helpers.BranchesBelowInStack). Git lists the branches whose tips lie in the branch's
// unmerged history, closest first; the main branches are left out, as upstream does by name.
func (self *SyncController) branchesBelowInStack(currentBranch *models.Branch) ([]*models.Branch, error) {
	mainBranches := self.c.Model().MainBranches
	if mainBranches == nil {
		return nil, errors.New("main branch information is not loaded; refresh and try again")
	}
	info, err := self.c.Git().Sync.InspectBranchSync(currentBranch.Name)
	if err != nil {
		return nil, err
	}
	members, err := self.c.Git().Sync.InspectBranchStack(currentBranch.Name, info.OID, mainBranches.Get())
	if err != nil {
		return nil, err
	}
	mainNames := self.c.UserConfig().Git.MainBranches
	members = slices.DeleteFunc(members, func(member git_commands.BranchStackMember) bool {
		return slices.Contains(mainNames, member.Name)
	})
	return helpers.BranchesBelowInStack(members, self.c.Model().Branches), nil
}

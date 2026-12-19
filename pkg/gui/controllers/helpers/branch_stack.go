package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
)

// Fork: the branches stacked below a branch come from Git (see
// git_commands.InspectBranchStack), not from the Commits rows. Upstream read the rows, which
// show every branch by default, can be filtered and are limited, so a row's status could say
// that a commit was merged when it only lay on another branch. Here the members are already
// the stacked branches in Git's walk order, and this only maps them to the loaded branches.
//
// Members whose branch is not in the loaded list are left out; the list is refreshed before
// the next command, and the callers filter the rest by the branch's own state.
func BranchesBelowInStack(
	members []git_commands.BranchStackMember,
	branches []*models.Branch,
) []*models.Branch {
	branchesByName := make(map[string]*models.Branch, len(branches))
	for _, branch := range branches {
		branchesByName[branch.Name] = branch
	}

	result := []*models.Branch{}
	for _, member := range members {
		if branch, ok := branchesByName[member.Name]; ok {
			result = append(result, branch)
		}
	}

	return result
}

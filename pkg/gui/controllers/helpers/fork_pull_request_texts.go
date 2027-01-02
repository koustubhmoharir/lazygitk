package helpers

import "fmt"

// Fork: the reason that a pull request command cannot act on a branch. The branch is named
// where the command knows it; a command with no branch says it is about this branch.
func (self *HostHelper) NoPullRequestText(branchName string) string {
	if branchName == "" {
		return self.c.Tr.NoPullRequestForBranch
	}
	return fmt.Sprintf(self.c.Tr.PullRequestNotFound, branchName)
}

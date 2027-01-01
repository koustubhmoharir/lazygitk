package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: suggestions for the branch that a local branch tracks. Remote branches
// come first (origin/main), then the local branches other than the branch
// itself, each name once. The typed name is resolved against Git's refs when it
// is submitted, so a suggestion is only a convenience.
func (self *SuggestionsHelper) GetTrackingBranchSuggestionsFunc(branchName string) func(string) []*types.Suggestion {
	seen := map[string]bool{}
	var names []string
	add := func(name string) {
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	for _, name := range self.getRemoteBranchNames("/") {
		add(name)
	}
	for _, branch := range self.c.Model().Branches {
		// The detached HEAD entry is not a branch.
		if !branch.DetachedHead && branch.Name != branchName {
			add(branch.Name)
		}
	}
	return FilterFunc(names)
}

package components

import (
	"fmt"
)

// ReviewBranchDeleteMenu checks the title and the accelerator-prefixed menu
// entries of a branch deletion. The reasons that disable an entry are checked
// by the caller, as tooltips.
func (self *Common) ReviewBranchDeleteMenu(title string) *MenuDriver {
	menu := self.t.ExpectPopup().Menu()
	menu.Title(Equals(title))
	menu.ContainsLines(
		MatchesRegexp(`^[[:space:]]*c → Delete local`),
		MatchesRegexp(`^[[:space:]]*r → Delete remote`),
		MatchesRegexp(`^[[:space:]]*b → Delete local and remote`),
	)
	return menu
}

// ReviewCurrentBranchDeleteMenu also checks that the local and compound entries
// are disabled because the branch is the current one.
func (self *Common) ReviewCurrentBranchDeleteMenu(title, branch string) *MenuDriver {
	menu := self.ReviewBranchDeleteMenu(title)
	reason := Contains("Can't delete " + branch + ": it is the current branch.")
	menu.Select(MatchesRegexp(`^[[:space:]]*c → Delete local`)).Tooltip(reason)
	menu.Select(MatchesRegexp(`^[[:space:]]*b → Delete local and remote`)).Tooltip(reason)
	return menu
}

// ReviewCheckedOutBranchDeleteMenu also checks that the local and compound
// entries are disabled because another worktree has the branch checked out.
// The reason names that worktree's path, which must not be its Git directory.
func (self *Common) ReviewCheckedOutBranchDeleteMenu(title, branch, worktreeName string) *MenuDriver {
	menu := self.ReviewBranchDeleteMenu(title)
	reason := Contains("Can't delete " + branch + ": it is checked out in the worktree at ").
		Contains("/" + worktreeName).
		DoesNotContain("/.git/")
	menu.Select(MatchesRegexp(`^[[:space:]]*c → Delete local`)).Tooltip(reason)
	menu.Select(MatchesRegexp(`^[[:space:]]*b → Delete local and remote`)).Tooltip(reason)
	return menu
}

// AssertRefOID checks a fully-qualified Git ref without resolving an ambiguous name.
func (self *Common) AssertRefOID(ref, expected string) *Common {
	self.t.assertWithRetries(func() (bool, string) {
		actual := self.t.Git().GetCommitHash(ref)
		return actual == expected, fmt.Sprintf("Expected %s to remain at %s, but got %s", ref, expected, actual)
	})
	return self
}

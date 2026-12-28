package helpers

import "github.com/jesseduffield/lazygit/pkg/commands/models"

// subCommitsStatusRef is the ref whose upstream says which commits of Sub-commits are
// pushed. A range is a collapsed row of Commits, so it gets the statuses that Commits
// gives, by the checked-out branch.
func (self *RefreshHelper) subCommitsStatusRef(env refreshEnv, ref models.Ref, oldestCommit string) models.Ref {
	if oldestCommit == "" {
		return ref
	}
	return self.determineCheckedOutRef(env)
}

// subCommitsViewStillShows reports whether Sub-commits is still the view of ref and
// oldestCommit, so that a load for them may be published. It runs on the UI thread.
func (self *RefreshHelper) subCommitsViewStillShows(ref models.Ref, oldestCommit string) bool {
	view := self.c.Contexts().SubCommits
	current := view.GetRef()
	return current != nil && current.FullRefName() == ref.FullRefName() && view.GetOldestCommit() == oldestCommit
}

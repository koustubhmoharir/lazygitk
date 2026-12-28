package context

import "github.com/jesseduffield/lazygit/pkg/commands/models"

// Fork: Sub-commits can show only a range of commits: those of a collapsed row of the
// simplified graph, from GetOldestCommit up to the ref.

func (self *SubCommitsViewModel) GetOldestCommit() string {
	return self.oldestCommit
}

// SetRange sets the commits to show: those of ref, or those from oldestCommit up to ref.
// A selection belongs to what it was made on, so showing something else clears it. Showing
// the same again keeps it and only drops a run in progress, so that reopening adds nothing
// to the set (see fork_commit_multi_select.go). Escape clears it when it leaves the view.
func (self *SubCommitsViewModel) SetRange(ref models.Ref, oldestCommit string) {
	if self.ref == nil || self.ref.FullRefName() != ref.FullRefName() || self.oldestCommit != oldestCommit {
		self.ClearMultiSelection()
	} else {
		self.DropRun()
	}
	self.ref = ref
	self.oldestCommit = oldestCommit
}

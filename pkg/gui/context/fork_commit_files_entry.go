package context

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the commit files list is entered for a commit from Commits, from the diffs of commit files, and
// from the blame. The entry sets the list up the same way in each, and State and Restore let the blame put
// back the list it found, when it has entered it for another commit.

// CommitFilesEntry is how the list is set up when it is entered for a commit or a range of them.
type CommitFilesEntry struct {
	Ref         models.Ref
	RefRange    *types.RefRange
	FullListing bool
	CanRebase   bool
	// Parent is the pane that Escape in the list returns to.
	Parent     types.Context
	WindowName string
	// TitlePrefix is the prefix of the title that the pane entered from has.
	TitlePrefix string
}

// Enter sets the list up for the entry: its filter is cleared, its selection is the first file, and it
// returns to its parent.
func (self *CommitFilesContext) Enter(entry CommitFilesEntry) {
	self.ClearFilter()
	self.ReInit(entry.Ref, entry.RefRange)
	// The listing mode is set after ReInit, which keeps the mode on refreshes.
	self.SetFullListingMode(entry.FullListing)
	self.SetSelection(0)
	self.SetCanRebase(entry.CanRebase)
	self.SetParentContext(entry.Parent)
	self.SetWindowName(entry.WindowName)
	self.GetView().TitlePrefix = entry.TitlePrefix
}

// CommitFilesState is what the list shows: its entry, its selection and its filter.
type CommitFilesState struct {
	Entry     CommitFilesEntry
	Selection int
	Filter    string
}

// SetGlobAside lifts a glob that hides a file that is opened directly, until PutGlobBack.
func (self *CommitFilesContext) SetGlobAside() {
	self.asideGlob = self.Glob()
	self.SetGlob(nil)
	self.SetTree()
}

// PutGlobBack restores the glob that SetGlobAside lifted, if any.
func (self *CommitFilesContext) PutGlobBack() {
	if self.asideGlob == nil {
		return
	}
	self.SetGlob(self.asideGlob)
	self.asideGlob = nil
	self.SetTree()
}

// HasCommit reports whether the list has a commit to show, which the first entry into it gives.
func (self *CommitFilesContext) HasCommit() bool {
	return self.GetRef() != nil
}

// State returns what the list shows now, for Restore.
func (self *CommitFilesContext) State() CommitFilesState {
	return CommitFilesState{
		Entry: CommitFilesEntry{
			Ref:         self.GetRef(),
			RefRange:    self.GetRefRange(),
			FullListing: self.IsFullListing(),
			CanRebase:   self.GetCanRebase(),
			Parent:      self.GetParentContext(),
			WindowName:  self.GetWindowName(),
			TitlePrefix: self.GetView().TitlePrefix,
		},
		Selection: self.GetSelectedLineIdx(),
		Filter:    self.GetFilter(),
	}
}

// Restore puts back what State returned, as the list was: its commit, mode, parent, filter and selection.
func (self *CommitFilesContext) Restore(state CommitFilesState) {
	self.Enter(state.Entry)
	if state.Filter != "" {
		self.SetFilter(state.Filter, false)
	}
	self.SetSelection(state.Selection)
}

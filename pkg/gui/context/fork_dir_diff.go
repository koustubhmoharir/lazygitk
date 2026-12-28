package context

import (
	"sync"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// Fork: the list of the paths that differ between two directories (n d), which owns that
// comparison (see fork_file_comparison.go). It is a tree like a commit's files, but needs no
// repository. The listing is made and dropped by controllers/fork_dir_comparison.go.

// DirDiffContext is the list's context.
type DirDiffContext struct {
	*filetree.CommitFileTreeViewModel
	*ListContextTrait

	// Roots are the two compared directories, the left one first.
	Roots [2]string
	// Entries are the paths that differ, with git's status letters; an entry that a save made
	// equal has none until the directories are compared again.
	Entries []*models.CommitFile
	// Note is what the list says while it has no entries.
	Note string
	// ShownPath is the path of the entry whose files the edit session holds, or "".
	ShownPath string
	// Listing numbers the listings, so that the result of one that was replaced is dropped.
	Listing int
	// CancelListing cancels the latest listing, and Listings counts those that are running,
	// which remove their temporary repository before they end.
	CancelListing func()
	Listings      sync.WaitGroup

	source *StatusContext
}

var (
	_ types.IListContext        = (*DirDiffContext)(nil)
	_ types.IFilterableContext  = (*DirDiffContext)(nil)
	_ types.DiffMainViewContext = (*DirDiffContext)(nil)
)

func NewDirDiffContext(c *ContextCommon, status *StatusContext) *DirDiffContext {
	self := &DirDiffContext{CancelListing: func() {}, source: status}
	viewModel := filetree.NewCommitFileTreeViewModel(
		func() []*models.CommitFile { return self.Entries },
		c.Common,
		c.UserConfig().Gui.ShowFileTree,
	)
	viewModel.SetTree()
	self.CommitFileTreeViewModel = viewModel

	getDisplayStrings := func(_ int, _ int) [][]string {
		if viewModel.Len() == 0 {
			return [][]string{{self.EmptyNote()}}
		}
		showFileIcons := icons.IsIconEnabled() && c.UserConfig().Gui.ShowFileIcons
		lines := presentation.RenderDirDiffTree(viewModel, showFileIcons, &c.UserConfig().Gui.CustomIcons)
		return lo.Map(lines, func(line string, _ int) []string { return []string{line} })
	}

	self.ListContextTrait = &ListContextTrait{
		Context: NewSimpleContext(NewBaseContext(NewBaseContextOpts{
			View:       c.Views().DirDiff,
			WindowName: "dirDiff",
			Key:        DIR_DIFF_CONTEXT_KEY,
			Kind:       types.SIDE_CONTEXT,
			Focusable:  true,
		})),
		ListRenderer: ListRenderer{list: viewModel, getDisplayStrings: getDisplayStrings},
		c:            c,
	}
	return self
}

// EmptyNote is what stands in for the entries while none are shown.
func (self *DirDiffContext) EmptyNote() string {
	if len(self.Entries) > 0 && self.IsPathFiltered() {
		return "No matching files"
	}
	return self.Note
}

// Lists reports whether the path is one of the entries.
func (self *DirDiffContext) Lists(path string) bool {
	return lo.ContainsBy(self.Entries, func(entry *models.CommitFile) bool { return entry.Path == path })
}

// SelectedEntry is the selected file, or nil when a folder or nothing is selected.
func (self *DirDiffContext) SelectedEntry() *models.CommitFile {
	return self.GetSelectedFile()
}

func (self *DirDiffContext) GetDiffMainViewType() types.DiffMainViewType {
	if self.SelectedEntry() == nil {
		return types.DiffMainViewTypeNone
	}
	return self.source.GetDiffMainViewType()
}

func (self *DirDiffContext) GetFocusedMainViewDiffSource() types.FocusedMainViewDiffSource {
	return self.source.GetFocusedMainViewDiffSource()
}

// ShowsBuiltinDiff says that the built-in view shows the selected file (see builtinDiffShower).
func (self *DirDiffContext) ShowsBuiltinDiff() bool {
	return self.source.Comparing() && self.SelectedEntry() != nil
}

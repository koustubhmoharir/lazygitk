package context

import (
	"slices"
	"strings"
	"sync/atomic"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// Fork: the All files list, which shows every file of the working tree in place of Files in pane 2
// (see controllers/fork_all_files_controller.go). It is a view of its own in the files window, as the
// commit files list is in its window. Its entries are read by the controllers; this file holds the
// state that the entries are built from, and the rows it draws.

// AllFilesContext is the list's context.
type AllFilesContext struct {
	*filetree.FileTreeViewModel
	*ListContextTrait

	// Base is the listing of the last refresh: the tracked, changed and top-level ignored entries.
	// Its Opened field is not used; the open folders are in Opened.
	Base filetree.AllFilesListing
	// Opened holds, by path, the ignored folders that are open, with the entries read from each.
	// An open folder is one that has an entry here, even an empty one.
	Opened map[string][]filetree.IgnoredEntry
	// Refreshes numbers the refreshes that have started, so that a result that is not the latest
	// one is dropped.
	Refreshes int
	// Shown says that the list is on the context stack. It is read only while it is shown.
	Shown bool
	// AfterLoad are the callbacks that wait for the listing that is read now (see controllers/helpers).
	AfterLoad []func()
	// Deleting is the deletion of ignored files that runs now, or nil (see controllers/fork_all_files_delete.go).
	Deleting *IgnoredDeletion
}

// IgnoredDeletion is a deletion of ignored files that runs in the background. Escape asks it to stop
// before its next file.
type IgnoredDeletion struct {
	stop atomic.Bool
}

// Stopped reports whether Escape has asked the deletion to stop. It is safe to call from the worker.
func (self *IgnoredDeletion) Stopped() bool {
	return self.stop.Load()
}

var (
	_ types.IListContext        = (*AllFilesContext)(nil)
	_ types.IFilterableContext  = (*AllFilesContext)(nil)
	_ types.DiffMainViewContext = (*AllFilesContext)(nil)
)

func NewAllFilesContext(c *ContextCommon) *AllFilesContext {
	self := &AllFilesContext{Opened: map[string][]filetree.IgnoredEntry{}}
	viewModel := filetree.NewFileTreeViewModel(
		func() []*models.File { return c.Model().AllFiles },
		c.Common,
		c.UserConfig().Gui.ShowFileTree,
	)
	self.FileTreeViewModel = viewModel

	getDisplayStrings := func(_ int, _ int) [][]string {
		if viewModel.Glob() != nil && viewModel.MatchCount() == 0 {
			return [][]string{{"No matching files"}}
		}
		showFileIcons := icons.IsIconEnabled() && c.UserConfig().Gui.ShowFileIcons
		lines := presentation.RenderAllFilesTree(viewModel, self.IsOpenFolder, c.Model().Submodules, showFileIcons, &c.UserConfig().Gui.CustomIcons, c.UserConfig().Gui.ShowRootItemInFileTree, c.Tr)
		return lo.Map(lines, func(line string, _ int) []string {
			return []string{line}
		})
	}

	self.ListContextTrait = &ListContextTrait{
		Context: NewSimpleContext(NewBaseContext(NewBaseContextOpts{
			View:       c.Views().AllFiles,
			WindowName: "files",
			Key:        ALL_FILES_CONTEXT_KEY,
			Kind:       types.SIDE_CONTEXT,
			Focusable:  true,
			Transient:  true,
		})),
		ListRenderer: ListRenderer{
			list:              viewModel,
			getDisplayStrings: getDisplayStrings,
		},
		c: c,
	}

	return self
}

// IsOpenFolder reports whether the ignored folder at the path is open.
func (self *AllFilesContext) IsOpenFolder(path string) bool {
	_, open := self.Opened[path]
	return open
}

// OpenFolders returns the paths of the open ignored folders, sorted, so that two sets of open
// folders can be compared as slices.
func (self *AllFilesContext) OpenFolders() []string {
	folders := lo.Keys(self.Opened)
	slices.Sort(folders)
	return folders
}

// CloseFolder closes the ignored folder at the path, and those inside it.
func (self *AllFilesContext) CloseFolder(path string) {
	for open := range self.Opened {
		if open == path || strings.HasPrefix(open, path+"/") {
			delete(self.Opened, open)
		}
	}
}

// ListedFiles builds the entries of the list from its listing.
func (self *AllFilesContext) ListedFiles() []*models.File {
	listing := self.Base
	listing.Opened = self.Opened
	return filetree.BuildAllFiles(listing)
}

// StopDeleting asks the running deletion of ignored files to stop before its next file. It reports whether
// one was running, so that Escape takes the key only then.
func (self *AllFilesContext) StopDeleting() bool {
	if self.Deleting == nil {
		return false
	}
	self.Deleting.stop.Store(true)
	return true
}

// GetDiffMainViewType says that the main view shows no diff: the pane 0 views of the list are file
// contents, folder listings and the views of submodules, which are drawn by the controller.
func (self *AllFilesContext) GetDiffMainViewType() types.DiffMainViewType {
	return types.DiffMainViewTypeNone
}

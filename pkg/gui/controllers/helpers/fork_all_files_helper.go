package helpers

import (
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: the All files list (v f in Files) is read here: git's tracked and ignored entries, and the
// folders that are open, are read on a worker; the results are applied on the UI thread only if
// nothing newer has started. See filetree/fork_all_files.go for what the entries are, and
// context/fork_all_files.go for the state they are kept in.

type AllFilesHelper struct {
	c *HelperCommon
}

func NewAllFilesHelper(c *HelperCommon) *AllFilesHelper {
	return &AllFilesHelper{c: c}
}

// Show makes the list the one that is on the screen in place of Files. It reads the listing first, and
// then calls then, with the folders closed except those above the path selected in Files.
func (self *AllFilesHelper) Show(selectedPath string, then func()) {
	ctx := self.c.Contexts().AllFiles
	ctx.Shown = true
	ctx.Opened = map[string][]filetree.IgnoredEntry{}
	ctx.Base = filetree.AllFilesListing{}
	self.c.Model().AllFiles = nil

	// The callbacks wait in the context: a newer listing that starts meanwhile runs them too, so that
	// the list is shown once.
	ctx.AfterLoad = append(ctx.AfterLoad, func() {
		collapseDirectoriesBelowRoot(ctx)
		if selectedPath != "" {
			ctx.ExpandToPath(selectedPath)
			if index, found := ctx.GetIndexForPath(selectedPath); found {
				ctx.SetSelection(index)
			}
		}
		self.c.PostRefreshUpdate(ctx)
		then()
	})
	self.load()
}

// runAfterLoad runs the callbacks that wait for a listing, once it is applied.
func runAfterLoad(ctx *context.AllFilesContext) {
	callbacks := ctx.AfterLoad
	ctx.AfterLoad = nil
	for _, callback := range callbacks {
		callback()
	}
}

// Leave stops the list: its results that are still on the way are dropped, and it is read again only
// when it is shown next.
func (self *AllFilesHelper) Leave() {
	ctx := self.c.Contexts().AllFiles
	ctx.Shown = false
	ctx.Refreshes++
	ctx.AfterLoad = nil
}

// OpenFolder reads the ignored folder at the path, and shows its entries. An unreadable folder stays
// closed, and the reason is shown.
func (self *AllFilesHelper) OpenFolder(path string) {
	ctx := self.c.Contexts().AllFiles
	if ctx.IsOpenFolder(path) {
		return
	}
	generation := self.c.State().GetRepoGeneration()
	worktree := self.c.Git().RepoPaths.WorktreePath()
	self.c.OnWorker(func(gocui.Task) error {
		entries, err := filetree.ReadIgnoredFolder(worktree, path)
		self.c.OnUIThread(func() error {
			if generation != self.c.State().GetRepoGeneration() || !ctx.Shown {
				return nil
			}
			if err != nil {
				self.c.ErrorToast(utils.ResolvePlaceholderString(self.c.Tr.AllFilesFolderUnreadable, map[string]string{
					"path":   path,
					"reason": err.Error(),
				}))
				return nil
			}
			ctx.Opened[path] = entries
			self.rebuild(path)
			return nil
		})
		return nil
	})
}

// CollapseAll closes every folder, the ignored ones too, and collapses the tree.
func (self *AllFilesHelper) CollapseAll() {
	ctx := self.c.Contexts().AllFiles
	ctx.Opened = map[string][]filetree.IgnoredEntry{}
	ctx.CollapseAll()
	self.rebuild("")
}

// CloseFolder closes the open ignored folder at the path, and the folders inside it.
func (self *AllFilesHelper) CloseFolder(path string) {
	ctx := self.c.Contexts().AllFiles
	ctx.CloseFolder(path)
	self.rebuild(path)
}

// rebuild builds the entries again from the listing and the open folders, and selects the row at
// the path if there is one.
func (self *AllFilesHelper) rebuild(selectPath string) {
	ctx := self.c.Contexts().AllFiles
	self.c.Model().AllFiles = ctx.ListedFiles()
	ctx.SetTree()
	if index, found := ctx.GetIndexForPath(selectPath); found {
		ctx.SetSelection(index)
	}
	self.c.PostRefreshUpdate(ctx)
}

// load reads the listing of the repository on a worker, and applies it on the UI thread unless
// something newer has started or the list has been left. The callbacks that wait for a listing run
// once it is applied; if it can't be read, a list that is not on the screen yet is not shown.
func (self *AllFilesHelper) load() {
	ctx := self.c.Contexts().AllFiles
	ctx.Refreshes++
	refresh := ctx.Refreshes
	generation := self.c.State().GetRepoGeneration()
	worktree := self.c.Git().RepoPaths.WorktreePath()
	changed := slices.Clone(self.c.Model().Files)
	openFolders := ctx.OpenFolders()
	workingTree := self.c.Git().WorkingTree

	self.c.OnWorker(func(gocui.Task) error {
		listing, folders, err := readAllFilesListing(workingTree, worktree, changed, openFolders)
		// The entries are built here, off the UI thread, with the folders that were read.
		var files []*models.File
		if err == nil {
			listing.Opened = folders
			files = filetree.BuildAllFiles(listing)
		}
		self.c.OnUIThread(func() error {
			if generation != self.c.State().GetRepoGeneration() || refresh != ctx.Refreshes || !ctx.Shown {
				return nil
			}
			if err != nil {
				if len(ctx.AfterLoad) > 0 {
					self.Leave()
				}
				return err
			}
			ctx.Base = listing
			if slices.Equal(openFolders, ctx.OpenFolders()) {
				// The folders that are open are the ones that were read, so their entries are those.
				ctx.Opened = folders
				self.c.Model().AllFiles = files
			} else {
				ctx.Opened = mergeOpenedFolders(ctx.Opened, folders, openFolders)
				self.c.Model().AllFiles = ctx.ListedFiles()
			}
			ctx.SetTree()
			self.c.PostRefreshUpdate(ctx)
			runAfterLoad(ctx)
			return nil
		})
		return nil
	})
}

// readAllFilesListing reads what the list is built from, on a worker. The folders that are open are
// read again. One that can't be read, or that Git doesn't report as ignored any more (such as when a
// file in it has been added), is left out, so that it is not open any more.
func readAllFilesListing(
	workingTree interface {
		IgnoredRepoPaths() ([]string, error)
		AllRepoFiles() ([]string, error)
	},
	worktree string,
	changed []*models.File,
	openFolders []string,
) (filetree.AllFilesListing, map[string][]filetree.IgnoredEntry, error) {
	tracked, err := workingTree.AllRepoFiles()
	if err != nil {
		return filetree.AllFilesListing{}, nil, err
	}
	ignoredPaths, err := workingTree.IgnoredRepoPaths()
	if err != nil {
		return filetree.AllFilesListing{}, nil, err
	}

	ignored := make([]filetree.IgnoredEntry, 0, len(ignoredPaths))
	for _, path := range ignoredPaths {
		trimmed, isDir := filetree.TrimIgnoredDirSlash(path)
		ignored = append(ignored, filetree.NewIgnoredEntry(worktree, trimmed, isDir))
	}

	folders := make(map[string][]filetree.IgnoredEntry, len(openFolders))
	for _, folder := range openFolders {
		if !isInIgnoredFolder(folder, ignored) {
			continue
		}
		if entries, err := filetree.ReadIgnoredFolder(worktree, folder); err == nil {
			folders[folder] = entries
		}
	}

	listing := filetree.AllFilesListing{Tracked: tracked, Ignored: ignored, Changed: changed}
	return listing, folders, nil
}

// isInIgnoredFolder reports whether the folder is one of the ignored entries, or inside one.
func isInIgnoredFolder(folder string, ignored []filetree.IgnoredEntry) bool {
	return slices.ContainsFunc(ignored, func(entry filetree.IgnoredEntry) bool {
		return entry.IsDir && (folder == entry.Path || strings.HasPrefix(folder, entry.Path+"/"))
	})
}

// mergeOpenedFolders gives the folders that are open now their entries: the ones read for this
// listing, and those opened while it was read, which keep what they were read with. A folder that
// was read for the listing but has been closed since is not open any more.
func mergeOpenedFolders(current map[string][]filetree.IgnoredEntry, read map[string][]filetree.IgnoredEntry, readFolders []string) map[string][]filetree.IgnoredEntry {
	merged := make(map[string][]filetree.IgnoredEntry, len(current))
	for folder, entries := range current {
		if fresh, ok := read[folder]; ok {
			merged[folder] = fresh
		} else if !slices.Contains(readFolders, folder) {
			merged[folder] = entries
		}
	}
	return merged
}

// reloadAllFilesIfShown reads the list again after Files has been refreshed, keeping its open folders,
// its selection and its filters. It is called on the UI thread, after the Files model has been written.
func reloadAllFilesIfShown(c *HelperCommon) {
	if c.Contexts().AllFiles.Shown {
		NewAllFilesHelper(c).load()
	}
}

// collapseDirectoriesBelowRoot closes every folder but the root item (".", when it is shown), so that the
// top-level entries are visible when the list opens.
func collapseDirectoriesBelowRoot(ctx interface {
	GetAllItems() []*filetree.FileNode
	CollapsedPaths() *filetree.CollapsedPaths
}) {
	for _, node := range ctx.GetAllItems() {
		if !node.IsFile() && node.GetInternalPath() != "." {
			ctx.CollapsedPaths().Collapse(node.GetInternalPath())
		}
	}
}

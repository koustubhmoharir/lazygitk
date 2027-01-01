package controllers

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// Fork: what pane 0 shows for the selected entry of the All files list. A file is its content on
// disk, a folder lists its entries, and a submodule or a repository of its own is what Files shows
// for it. The subtitle of an ignored entry names the rule that ignores it.

func (self *AllFilesController) GetOnRenderToMain() func() {
	return func() {
		node := self.context().GetSelected()
		if node == nil {
			self.renderToMain(types.NewRenderStringTask(filetree.EmptyListMessage(self.context(), self.c.Tr.NoChangedFiles)), "")
			return
		}
		switch {
		case node.File == nil || self.isIgnoredFolder(node):
			self.renderFolder(node)
		case node.File.DirectoryKind != models.NotADirectory:
			// An untracked folder of its own, or a repository: what Files shows for it.
			(&FilesController{c: self.c}).renderDirectoryEntry(node.File)
		case node.File.IsSubmodule(self.c.Model().Submodules):
			self.renderSubmodule(node)
		default:
			self.renderFile(node)
		}
	}
}

func (self *AllFilesController) renderToMain(task types.UpdateTask, subtitle string) {
	self.c.RenderToMainViews(types.RefreshMainOpts{
		Pair: self.c.MainViewPairs().Normal,
		Main: &types.ViewUpdateOpts{
			Title:    self.c.Tr.AllFilesContentTitle,
			SubTitle: subtitle,
			Task:     task,
		},
	})
}

// renderFile shows the content of a file on disk. A link shows its target, and a file that is gone,
// or one that can't be read as a file (a pipe would block its reader), says so.
func (self *AllFilesController) renderFile(node *filetree.FileNode) {
	path := node.GetPath()
	fullPath := filepath.Join(self.c.Git().RepoPaths.WorktreePath(), filepath.FromSlash(path))
	info, err := os.Lstat(fullPath)
	switch {
	case os.IsNotExist(err):
		self.renderToMain(types.NewRenderStringTask(self.c.Tr.FileDeletedOnDisk), "")
	case err != nil:
		self.renderToMain(types.NewRenderStringTask(err.Error()), "")
	case info.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(fullPath)
		if err != nil {
			target = err.Error()
		}
		self.renderToMain(types.NewRenderStringTask(target), "")
	case !info.Mode().IsRegular():
		self.renderToMain(types.NewRenderStringTask(self.c.Tr.FileNotRegular), "")
	default:
		open := func() (io.ReadCloser, error) { return os.Open(fullPath) }
		self.renderToMain(types.NewDiskFileContentTask(open, path), "")
	}
	if node.File.ShortStatus == filetree.IgnoredStatus {
		self.updateIgnoreSubtitle(path)
	}
}

// shows reports whether pane 0 still shows the entry at the path: the list is the focused side panel
// of the same repository, and the entry is selected.
func (self *AllFilesController) shows(path string, generation int) bool {
	node := self.context().GetSelected()
	return generation == self.c.State().GetRepoGeneration() &&
		self.c.Context().CurrentSide().GetKey() == self.context().GetKey() &&
		node != nil && node.GetPath() == path
}

// updateIgnoreSubtitle names the rule that ignores the path, read off the UI thread. The answer is
// dropped when pane 0 shows something else by then.
func (self *AllFilesController) updateIgnoreSubtitle(path string) {
	git := self.c.Git().WorkingTree
	generation := self.c.State().GetRepoGeneration()
	self.c.OnWorker(func(gocui.Task) error {
		subtitle := self.ignoreSubtitle(git, path)
		self.c.OnUIThread(func() error {
			if self.shows(path, generation) {
				self.c.Views().Main.Subtitle = subtitle
			}
			return nil
		})
		return nil
	})
}

// ignoreSubtitle names the rule that ignores the path, or is "" when there is none.
func (self *AllFilesController) ignoreSubtitle(git *git_commands.WorkingTreeCommands, path string) string {
	rule, ignored, err := git.IgnoreRuleFor(path)
	if err != nil {
		self.c.Log.Error(err)
	}
	if !ignored {
		return ""
	}
	return utils.ResolvePlaceholderString(self.c.Tr.IgnoredBySubtitle, map[string]string{
		"pattern": rule.Pattern,
		"source":  rule.Source,
		"line":    strconv.Itoa(rule.Line),
	})
}

// renderFolder lists the entries of a folder: those the list shows under it, or for a closed ignored
// folder, those on disk, which are read off the UI thread.
func (self *AllFilesController) renderFolder(node *filetree.FileNode) {
	path := node.GetPath()
	if !self.isIgnoredFolder(node) || self.context().IsOpenFolder(path) {
		self.renderToMain(types.NewRenderStringTask(self.folderText(path, self.listedEntries(path))), "")
		if self.isIgnoredFolder(node) {
			self.updateIgnoreSubtitle(path)
		}
		return
	}
	worktree := self.c.Git().RepoPaths.WorktreePath()
	git := self.c.Git().WorkingTree
	generation := self.c.State().GetRepoGeneration()
	self.c.OnWorker(func(gocui.Task) error {
		entries, err := filetree.ReadIgnoredFolder(worktree, path)
		subtitle := self.ignoreSubtitle(git, path)
		self.c.OnUIThread(func() error {
			if !self.shows(path, generation) {
				return nil
			}
			text := ""
			if err != nil {
				text = err.Error()
			} else {
				rows := lo.Map(entries, func(entry filetree.IgnoredEntry, _ int) folderRow {
					return folderRow{name: entryName(entry.Path, entry.IsDir), status: filetree.IgnoredStatus}
				})
				text = self.folderText(path, rows)
			}
			self.renderToMain(types.NewRenderStringTask(text), subtitle)
			return nil
		})
		return nil
	})
}

// entryName is the last part of the path, with a slash for a folder.
func entryName(path string, isDir bool) string {
	name := path[strings.LastIndex(path, "/")+1:]
	if isDir {
		name += "/"
	}
	return name
}

// listedEntries are the immediate entries of the folder in the list, each with the status that the
// list shows for it. The root folder is ".".
func (self *AllFilesController) listedEntries(folder string) []folderRow {
	prefix := folder + "/"
	if folder == "." || folder == "" {
		prefix = ""
	}
	seen := map[string]bool{}
	var rows []folderRow
	for _, file := range self.c.Model().AllFiles {
		rest, inFolder := strings.CutPrefix(file.Path, prefix)
		if !inFolder {
			continue
		}
		name, _, nested := strings.Cut(rest, "/")
		if seen[name] {
			continue
		}
		seen[name] = true
		if nested {
			status := filetree.UnchangedStatus
			if self.context().IsOpenFolder(prefix + name) {
				status = filetree.IgnoredStatus
			}
			rows = append(rows, folderRow{name: name + "/", status: status})
			continue
		}
		rows = append(rows, folderRow{name: entryName(name, self.isIgnoredFolderFile(file)), status: file.ShortStatus})
	}
	return rows
}

// isIgnoredFolderFile reports whether a list entry is a closed ignored folder.
func (self *AllFilesController) isIgnoredFolderFile(file *models.File) bool {
	return file.ShortStatus == filetree.IgnoredStatus && file.DirectoryKind == models.PlainDirectory
}

// folderText is the page of a folder: its path, the number of entries, and a row for each, folders
// first.
func (self *AllFilesController) folderText(folder string, rows []folderRow) string {
	if len(rows) == 0 {
		return self.c.Tr.AllFilesFolderEmpty
	}
	folders, files := lo.FilterReject(rows, func(row folderRow, _ int) bool { return strings.HasSuffix(row.name, "/") })
	sortRowsByName(folders)
	sortRowsByName(files)
	title := utils.ResolvePlaceholderString(self.c.Tr.FolderListingTitle, map[string]string{"path": folder})
	count := folderEntriesText(self.c.Tr.FolderListingEntries, self.c.Tr.FolderListingEntry, len(rows))
	return title + "  " + count + "\n\n" + formatFolderRows(append(folders, files...))
}

// renderSubmodule shows the change of a submodule as Files does.
func (self *AllFilesController) renderSubmodule(node *filetree.FileNode) {
	cmdObj := self.c.Git().WorkingTree.WorktreeFileDiffCmdObj(node, git_commands.DiffModeRaw, false, []string{node.GetPath()})
	self.c.RenderToMainViews(types.RefreshMainOpts{
		Pair: self.c.MainViewPairs().Normal,
		Main: &types.ViewUpdateOpts{
			Title: self.c.Tr.DiffTitle,
			Task:  types.NewMainViewDiffTask(cmdObj.GetCmd()),
		},
	})
}

// GetOnClick: a click on the arrow of a folder toggles it. An ignored folder's arrow comes after its
// "!! " status, so it is three columns further in than Files' arrows.
func (self *AllFilesController) GetOnClick() func(opts gocui.ViewMouseBindingOpts) error {
	return func(opts gocui.ViewMouseBindingOpts) error {
		clickedIdx := self.context().GetSelectedLineIdx()
		node := self.context().FileTreeViewModel.Get(clickedIdx)
		if node == nil || (node.File != nil && !self.isIgnoredFolder(node)) {
			return nil
		}
		visualDepth := self.context().FileTreeViewModel.GetVisualDepth(clickedIdx)
		arrowStartCol := visualDepth * 2
		if self.isIgnoredFolder(node) {
			arrowStartCol += len(filetree.IgnoredStatus) + 1
		}
		if opts.X < arrowStartCol || opts.X > arrowStartCol+1 {
			return nil
		}
		if node.File == nil && !self.isIgnoredFolder(node) {
			self.context().ToggleCollapsed(node.GetInternalPath())
			self.c.PostRefreshUpdate(self.context())
			return nil
		}
		if self.context().IsOpenFolder(node.GetPath()) {
			self.c.Helpers().AllFiles.CloseFolder(node.GetPath())
		} else {
			self.c.Helpers().AllFiles.OpenFolder(node.GetPath())
		}
		return nil
	}
}

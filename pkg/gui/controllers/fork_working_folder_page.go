package controllers

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: a folder of the working tree, selected in Files while the built-in view is the renderer, is shown
// as a page of its files, as a commit is (see gui/fork_commit_view_task.go). The page lists the files under
// the folder that the Files panel shows, with the comparison that the panel shows; the page is read-only,
// and Enter on a file opens it in its own view (see fork_working_folder_open.go).

// renderWorkingFolderPage draws the page of the selected folder, and reports whether it did. It reports
// false for anything else, which the other renderers keep. Unsaved edits of a working file are asked about
// first, since the page replaces the file.
func renderWorkingFolderPage(c *ControllerCommon, node *filetree.FileNode) bool {
	files := c.Contexts().Files
	if node == nil || node.File != nil || !files.ShowsBuiltinFolderPage() {
		return false
	}
	if session := files.EditSession(); session != nil && session.AnyModified() {
		files.GuardLeaving(func() { renderWorkingFolderPage(c, node) })
		return true
	}
	files.SetEditSession(nil)
	task := folderPageTask(c, node)
	c.RenderToMainViews(types.RefreshMainOpts{
		Pair: c.MainViewPairs().Normal,
		Main: &types.ViewUpdateOpts{
			Title:    comparisonLabel(c.Tr, files.Comparison()),
			SubTitle: task.Options.Subtitle,
			Task:     task,
		},
	})
	return true
}

// folderPageTask returns the page of the folder that node is, as the Files panel shows it. The files it
// lists are read on the render's goroutine, when the page is drawn.
func folderPageTask(c *ControllerCommon, node *filetree.FileNode) *types.CommitViewTask {
	files := c.Contexts().Files
	comparison := files.Comparison()
	headUnborn := headIsUnborn(c)
	dir := node.GetPath()

	// The files of the folder in the order of the Files panel, which filters have already been applied to.
	var listed []models.File
	for _, file := range filesInDir[models.File, *models.File](filesInTree(files.GetRoot().Raw()), dir) {
		listed = append(listed, *file)
	}
	// The identity says what the page is of. The options and the files are not in it, so that the page keeps
	// its place when either changes.
	identity := fmt.Sprintf("working-folder\x00%s\x00%d", dir, comparison)
	paths := pathsForDiffOf(c, node)
	options := c.Helpers().Diff.CommitViewOptions()

	heading := folderHeading(c, dir)
	noChanges := describeNoChanges(c, comparison)
	return &types.CommitViewTask{
		Key:      fmt.Sprintf("%s\x00%d\x00%t", identity, options.Context, options.IgnoreWhitespace),
		Identity: identity,
		Paths:    paths,
		Source:   c.Git().Commit,
		Options:  options,
		Folder: &types.CommitViewFolder{
			Heading:  heading,
			TabIndex: int(comparison),
			List: func() (types.CommitViewFiles, error) {
				files, err := listWorkingFolder(gitOfFolder{git: c.Git()}, newFileSideReader(c), c.Tr, listed, paths, comparison, headUnborn, noChanges)
				if err != nil {
					return files, err
				}
				files.Tabs = folderTabs(c, headUnborn)
				return files, nil
			},
		},
	}
}

// folderPageDiff returns the diff of the comparison of each file among paths, in order, as the page of
// a folder lists them. A file is copied once, whatever the number of its paths.
func (self *WorkingTreeDiffActions) folderPageDiff(paths []string) string {
	var diff strings.Builder
	copied := map[string]bool{}
	for _, path := range paths {
		file := modelFileAt(self.c, path)
		if file == nil || copied[file.Path] {
			continue
		}
		copied[file.Path] = true
		filePaths := []string{file.Path}
		if file.PreviousPath != "" {
			filePaths = append(filePaths, file.PreviousPath)
		}
		cmdObj := self.c.Git().WorkingTree.ComparisonDiffCmdObj(file, self.context().Comparison(), headIsUnborn(self.c), git_commands.DiffModePlain, filePaths)
		// An error means there is no diff of the file, as in PlainDiff.
		out, _ := cmdObj.RunWithOutput()
		diff.WriteString(out)
	}
	return diff.String()
}

// folderHeading is the heading of a folder's page: the folder's path, or for the root the name of the worktree's folder.
func folderHeading(c *ControllerCommon, dir string) string {
	if dir == "." {
		return filepath.Base(c.Git().RepoPaths.WorktreePath())
	}
	return dir
}

// folderTabs returns the tabs of the folder's page, which name the comparisons as a file's do. HEAD is the
// commit it names, or Empty before the first commit.
func folderTabs(c *ControllerCommon, headUnborn bool) []string {
	head := "Empty"
	if !headUnborn {
		hash, err := c.Git().Commit.ResolveRefCommitHash("HEAD")
		if err != nil {
			return nil
		}
		head = shortHash(hash)
	}
	return comparisonTabs(head, "Stgd", "Work")
}

// describeNoChanges is what the page says when none of the files changed.
func describeNoChanges(c *ControllerCommon, comparison git_commands.WorkingFileComparison) string {
	oldName, newName := comparisonSideNames(c.Tr, comparison)
	return fmt.Sprintf(c.Tr.WorkingComparisonNoChanges, oldName, newName)
}

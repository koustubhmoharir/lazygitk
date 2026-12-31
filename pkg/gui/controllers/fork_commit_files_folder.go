package controllers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/samber/lo"
)

// Fork: a folder of the Commit files panel, selected while the built-in view is the renderer, is shown as a page
// of its files, as a folder of Files is (see fork_working_folder_page.go). The files are those the panel lists
// under the folder: between the trees of a commit, a range or a stash, or of a comparison of two commits, which
// the page shows as a commit's page does (see gui/fork_commit_view_task.go). A comparison with the index or the
// working tree lists its files from git's diff, and each file's sides are those the comparison's view names.
// Enter on a file opens it in the panel, and Escape goes back to the folder's page (fork_working_folder_open.go).

// renderCommitFilesFolderPage draws the page of the selected folder of the Commit files panel, and reports whether
// it did. It reports false for anything else, which the other renderers keep. A comparison with the working tree
// replaces the working file's view, so unsaved edits of it are asked about first.
func (self *CommitFilesController) renderCommitFilesFolderPage() bool {
	ctx := self.context()
	if !ctx.ShowsBuiltinFolderPage() {
		return false
	}
	node := ctx.GetSelected()
	paths := self.pathsForDiff(node)
	if len(paths) == 0 {
		// A folder with no file in view keeps its one line (see the Commit files renderer), since the page would
		// otherwise list the whole commit.
		return false
	}
	r := ctx.Comparison
	if r != nil && r.Right == "" {
		files := self.c.Contexts().Files
		if session := files.EditSession(); session != nil && session.AnyModified() {
			files.GuardLeaving(func() { self.renderCommitFilesFolderPage() })
			return true
		}
		files.SetEditSession(nil)
	}

	task := self.commitFilesFolderTask(node, paths)
	title := self.c.Tr.Patch
	update := types.RefreshMainOpts{Pair: self.c.MainViewPairs().Normal}
	if r != nil {
		title = r.Label()
	} else {
		update.Secondary = secondaryPatchPanelUpdateOpts(self.c)
	}
	update.Main = &types.ViewUpdateOpts{Title: title, SubTitle: task.Options.Subtitle, Task: task}
	self.c.RenderToMainViews(update)
	return true
}

// commitFilesFolderTask returns the page of the folder that node is, of the files that paths name.
func (self *CommitFilesController) commitFilesFolderTask(node *filetree.CommitFileNode, paths []string) *types.CommitViewTask {
	c := self.c
	ctx := self.context()
	options := c.Helpers().Diff.CommitViewOptions()
	dir := node.GetPath()
	heading := folderHeading(c, dir)

	if r := ctx.Comparison; r != nil && r.Right == "" {
		identity := fmt.Sprintf("commit-files-comparison\x00%s\x00%s", r.Left, dir)
		return &types.CommitViewTask{
			Key:           fmt.Sprintf("%s\x00%s\x00%d\x00%t", identity, strings.Join(paths, "\x00"), options.Context, options.IgnoreWhitespace),
			Identity:      identity,
			Paths:         paths,
			InCommitFiles: true,
			Source:        c.Git().Commit,
			Options:       options,
			Folder: &types.CommitViewFolder{
				Heading: heading,
				List: func() (types.CommitViewFiles, error) {
					return listComparisonFolder(gitOfFolder{git: c.Git()}, newFileSideReader(c), c.Tr, r, paths)
				},
			},
		}
	}

	from, to := ctx.GetFromAndToForDiff()
	if ctx.Comparison == nil {
		// A reverse diff compares the ends the other way round, as the file's view does.
		var reverse bool
		from, reverse = c.Modes().Diffing.GetFromAndReverseArgsForDiff(from)
		if reverse {
			from, to = to, from
		}
	}
	identity := fmt.Sprintf("commit-files\x00%s\x00%s\x00%s", from, to, dir)
	return &types.CommitViewTask{
		Key:        fmt.Sprintf("%s\x00%s\x00%d\x00%t", identity, strings.Join(paths, "\x00"), options.Context, options.IgnoreWhitespace),
		Identity:   identity,
		RangeTitle: heading,
		From:       from,
		To:         to,
		// The log's path filter is read as a pattern by ChangedFilesBetween, so a folder's name is made literal.
		Paths:         literalPathspecs(paths),
		InCommitFiles: true,
		Source:        c.Git().Commit,
		Options:       options,
	}
}

// literalPathspecs returns the paths with git's literal magic, so that a folder named a*b[1] matches only the
// folder of that name, where the paths are read without GIT_LITERAL_PATHSPECS (as ChangedFilesBetween reads them).
func literalPathspecs(paths []string) []string {
	return lo.Map(paths, func(path string, _ int) string { return ":(literal)" + path })
}

// listComparisonFolder lists the files of a folder's page of a comparison with the index or the working tree. git's
// diff of the comparison, with the ends that RevisionDiff gives it, names them; each file's sides are those that
// comparisonSides names, and the page's reader reads them.
func listComparisonFolder(git folderGit, reader *fileSideReader, tr *i18n.TranslationSet, r *context.Comparison, paths []string) (types.CommitViewFiles, error) {
	changes, err := git.revisionChanges(r.RevisionComparison, paths)
	if err != nil {
		return types.CommitViewFiles{}, err
	}
	left := tr.WorkingSideStaged
	if r.Left != git_commands.ComparisonIndex {
		left = shortHash(r.Left)
	}
	result := types.CommitViewFiles{
		Sides:     map[string][2]types.FileRevision{},
		Notes:     map[string]string{},
		NoChanges: fmt.Sprintf(tr.WorkingComparisonNoChanges, left, tr.WorkingSideWorking),
	}
	var listed []string
	for _, change := range changes {
		if _, found := result.Sides[change.Path]; found {
			// git lists a conflicted file a second time, with what the working file changed.
			continue
		}
		file := &models.CommitFile{Path: change.Path}
		if change.OldPath != change.Path {
			file.PreviousPath = change.OldPath
		}
		oldSide, newSide := comparisonSides(r, file)
		if change.NewMode == git_commands.GitModeSubmodule && newSide.Source == types.FileInWorkingTree {
			// A submodule on disk is at the commit it has checked out; git gives no object for it.
			if head, err := git.submoduleHead(change.Path); err == nil {
				change.NewObject = head
			}
		}
		if change.Status == "U" {
			result.Notes[change.Path] = tr.WorkingFolderConflict
		}
		result.Changed = append(result.Changed, change)
		result.Sides[change.Path] = [2]types.FileRevision{oldSide, newSide}
		listed = append(listed, change.Path, change.OldPath)
	}

	filtered, err := git.filtered(listed)
	if err != nil {
		return types.CommitViewFiles{}, err
	}
	result.Reader = &folderFileReader{stats: map[types.FileRevision]types.FileStat{}, filtered: filtered, base: reader}
	return result, nil
}

// shortHash returns the first eight characters of a commit's hash, as the labels of comparisons do.
func shortHash(hash string) string {
	return hash[:min(8, len(hash))]
}

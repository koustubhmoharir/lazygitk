package controllers

import (
	"fmt"
	"slices"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the built-in view shows the diff of one file that a commit changed, in the changed-files
// listing, in place of Git's own diff (see types.FileDiffTask). The full listing
// shows contents instead. Which files it shows is decided by
// context.CommitFilesContext.ShowsBuiltinDiff, which the main view asks as well. The file's two versions are read by the render, from the revisions
// the diff compares; git's own coloured diff of the file is the fallback.

// renderBuiltinFileDiff renders the selected file in the built-in view, and reports whether it
// did. It reports false for anything else, which Git's own diff keeps.
func (self *CommitFilesController) renderBuiltinFileDiff(node *filetree.CommitFileNode) bool {
	if !self.context().ShowsBuiltinDiff() {
		return false
	}

	from, to := self.context().GetFromAndToForDiff()
	oldSide, newSide := fileDiffRevisions(node.File, from, to)

	// The fallback is the diff of the same paths that Git's own diff would show.
	cmdObj := self.c.Git().WorkingTree.ShowFileDiffCmdObj(from, to, false, self.pathsForDiff(node), git_commands.DiffModeRaw)

	options := builtinDiffOptions(self.c)
	var oldHash, newHash string
	var workerOldHash, workerNewHash string
	// Fork: the file's changed lines show the occurrences of the text filter, when the files of a commit
	// that the Commits panel entered are listed (see ShowsOccurrences).
	var text string
	if self.context().ShowsOccurrences() {
		text = self.c.Modes().Filtering.GetText()
	}
	task := &types.FileDiffTask{
		Key:        fmt.Sprintf("builtin\x00%s\x00%s\x00%s\x00%s\x00%d\x00%t\x00%s", oldSide.Rev, oldSide.Path, newSide.Rev, newSide.Path, options.Context, options.IgnoreWhitespace, text),
		Path:       newSide.Path,
		HeaderPath: titlePathOf(oldSide, newSide),
		Old:        oldSide,
		New:        newSide,
		Reader:     newFileSideReader(self.c),
		Fallback:   cmdObj.GetCmd(),
		Options:    options,
		Text:       text,
		Prepare: func(task *types.FileDiffTask) error {
			for _, pair := range []struct {
				side *types.FileRevision
				hash *string
			}{{&task.Old, &workerOldHash}, {&task.New, &workerNewHash}} {
				if pair.side.Source == types.FileAbsent || pair.side.Rev == models.EmptyTreeCommitHash {
					pair.side.Source = types.FileAbsent
					*pair.hash = "Empty"
					continue
				}
				if pair.side.Source == types.FileInWorkingTree || pair.side.Rev == "" {
					*pair.hash = "Work"
					continue
				}
				hash, err := self.c.Git().Commit.ResolveRefCommitHash(pair.side.Rev)
				if err != nil {
					return err
				}
				pair.side.Rev = hash
				*pair.hash = hash[:min(8, len(hash))]
			}
			if task.Text != "" {
				// The file's occurrences are its changed lines, and only a file that Git names for the text
				// has any. Its old path is asked too, so that a rename is found as it is listed.
				counted, err := self.c.Git().Commit.FilesWithTextChange(from, to, task.Text, []string{newSide.Path, oldSide.Path})
				if err != nil {
					self.c.Log.Error(err)
				}
				if !slices.Contains(counted, newSide.Path) {
					task.Text = ""
				}
			}
			return nil
		},
		Loaded: func(_ types.FileDiffLoad) {
			old, new := workerOldHash, workerNewHash
			self.c.OnUIThreadBackground(func() error {
				oldHash, newHash = old, new
				return nil
			})
		},
	}

	// The files of a commit mostly compare the same two versions, so the title stays while a move to
	// another file waits to be read.
	versions := fmt.Sprintf("%d %s\x00%d %s", oldSide.Source, oldSide.Rev, newSide.Source, newSide.Rev)
	title := "…"
	if self.lastDiffTitle.versions == versions {
		title = self.lastDiffTitle.title
	}

	view := self.c.MainViewPairs().Normal.Main.GetView()
	manager := self.c.GetOrCreateViewBufferManagerForView(view)
	manager.AddPaintHookForNextTask(task.Key, func() {
		view.Title = "…"
		if oldHash != "" && newHash != "" {
			view.Title = fmt.Sprintf("%s vs %s", oldHash, newHash)
			self.lastDiffTitle.versions, self.lastDiffTitle.title = versions, view.Title
		}
	}, func() {})

	self.c.RenderToMainViews(types.RefreshMainOpts{
		Pair: self.c.MainViewPairs().Normal,
		Main: &types.ViewUpdateOpts{
			Title:    title,
			SubTitle: self.c.Helpers().Diff.IgnoringWhitespaceSubTitle(),
			Task:     task,
		},
		Secondary: secondaryPatchPanelUpdateOpts(self.c),
	})
	return true
}

// builtinDiffOptions returns how the built-in view lays out a diff now.
func builtinDiffOptions(c *ControllerCommon) types.FileDiffOptions {
	return c.Helpers().Diff.BuiltinDiffOptions()
}

// fileDiffRevisions returns the two versions of a changed file that its diff compares: the file
// at from, under its previous path when the commit renamed it, and the file at to. A side the
// revision doesn't have is empty when read.
func fileDiffRevisions(file *models.CommitFile, from string, to string) (types.FileRevision, types.FileRevision) {
	oldSide := types.FileRevision{Source: types.FileInCommit, Rev: from, Path: file.Path}
	if file.PreviousPath != "" {
		oldSide.Path = file.PreviousPath
	}
	newSide := types.FileRevision{Source: types.FileInCommit, Rev: to, Path: file.Path}
	return oldSide, newSide
}

package controllers

import (
	"fmt"
	"math"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the built-in view shows the diff of one file that a commit changed, in the changed-files
// listing, in place of the renderer the user chose (see types.FileDiffTask). The full listing
// shows contents instead. Which files it shows is decided by
// context.CommitFilesContext.ShowsBuiltinDiff, which the main view and the renderer keys ask as well. The file's two versions are read by the render, from the revisions
// the diff compares; git's own coloured diff of the file is the fallback.

// renderBuiltinFileDiff renders the selected file in the built-in view, and reports whether it
// did. It reports false for anything else, which the other renderers keep.
func (self *CommitFilesController) renderBuiltinFileDiff(node *filetree.CommitFileNode) bool {
	if !self.context().ShowsBuiltinDiff() {
		return false
	}

	from, to := self.context().GetFromAndToForDiff()
	from, reverse := self.c.Modes().Diffing.GetFromAndReverseArgsForDiff(from)
	oldSide, newSide := fileDiffRevisions(node.File, from, to, reverse)

	// The fallback is the diff of the same paths that the other renderers would show.
	cmdObj := self.c.Git().WorkingTree.ShowFileDiffCmdObj(from, to, reverse, self.pathsForDiff(node), git_commands.DiffModeRaw)

	options := builtinDiffOptions(self.c)
	var oldHash, newHash string
	var workerOldHash, workerNewHash string
	task := &types.FileDiffTask{
		Key:        fmt.Sprintf("builtin\x00%s\x00%s\x00%s\x00%s\x00%d\x00%t", oldSide.Rev, oldSide.Path, newSide.Rev, newSide.Path, options.Context, options.IgnoreWhitespace),
		Path:       newSide.Path,
		HeaderPath: newSide.Path,
		Old:        oldSide,
		New:        newSide,
		Reader:     newFileSideReader(self.c),
		Fallback:   cmdObj.GetCmd(),
		Options:    options,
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

	view := self.c.MainViewPairs().Normal.Main.GetView()
	manager := self.c.GetOrCreateViewBufferManagerForView(view)
	manager.AddPaintHookForNextTask(task.Key, func() {
		view.Title = "…"
		if oldHash != "" && newHash != "" {
			view.Title = fmt.Sprintf("%s vs %s", oldHash, newHash)
		}
	}, func() {})

	self.c.RenderToMainViews(types.RefreshMainOpts{
		Pair: self.c.MainViewPairs().Normal,
		Main: &types.ViewUpdateOpts{
			Title:    "…",
			SubTitle: self.c.Helpers().Diff.IgnoringWhitespaceSubTitle(),
			Task:     task,
		},
		Secondary: secondaryPatchPanelUpdateOpts(self.c),
	})
	return true
}

// builtinDiffOptions returns how the built-in view lays out a diff now: the whole file when the
// user has chosen it, otherwise the configured context size, and whitespace as the user has set it.
// The notes are the interface's text, as the view shows them.
func builtinDiffOptions(c *ControllerCommon) types.FileDiffOptions {
	contextLines := filediff.WholeFile
	if !c.State().GetDiffRendererConfigManager().ShowsWholeFile() {
		contextLines = int(min(c.UserConfig().Git.DiffContextSize, math.MaxInt32))
	}
	tr := c.Tr
	return types.FileDiffOptions{
		Context:            contextLines,
		IgnoreWhitespace:   c.UserConfig().Git.IgnoreWhitespaceInDiffView,
		FoldFormat:         tr.DiffFoldedLines,
		NoFinalNewlineNote: tr.DiffNoFinalNewlineNote,
		CarriageReturnNote: tr.DiffCarriageReturnNote,
		LargeSubtitle:      tr.DiffNotBuiltinLargeSubtitle,
		Subtitle:           c.Helpers().Diff.IgnoringWhitespaceSubTitle(),
		Layout:             c.State().GetDiffRendererConfigManager().Layout(),
		TabWidth:           c.UserConfig().Gui.TabWidth,
		WrapLines:          c.UserConfig().Gui.WrapLinesInDiffView,
	}
}

// fileDiffRevisions returns the two versions of a changed file that its diff compares: the file
// at from, under its previous path when the commit renamed it, and the file at to. A reverse
// diff compares them the other way round. A side the revision doesn't have is empty when read.
func fileDiffRevisions(file *models.CommitFile, from string, to string, reverse bool) (types.FileRevision, types.FileRevision) {
	oldSide := types.FileRevision{Source: types.FileInCommit, Rev: from, Path: file.Path}
	if file.PreviousPath != "" {
		oldSide.Path = file.PreviousPath
	}
	newSide := types.FileRevision{Source: types.FileInCommit, Rev: to, Path: file.Path}
	if reverse {
		return newSide, oldSide
	}
	return oldSide, newSide
}

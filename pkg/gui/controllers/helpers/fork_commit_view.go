package helpers

import (
	"fmt"
	"math"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the task that shows a commit, or a range, as the built-in view's page of it (see
// gui/fork_commit_view_task.go), which GetUpdateTaskForRenderingCommitsDiff returns in place of
// git's patch while the built-in view is shown.

// BuiltinDiffOptions returns how the built-in view lays out a diff now: the whole file when the
// user has chosen it, otherwise the configured context size, and whitespace as the user has set
// it. The notes are the interface's text, as the view shows them.
func (self *DiffHelper) BuiltinDiffOptions() types.FileDiffOptions {
	contextLines := filediff.WholeFile
	if !self.c.State().GetBuiltinDiffViewState().ShowsWholeFile() {
		contextLines = self.contextSize()
	}
	tr := self.c.Tr
	return types.FileDiffOptions{
		Context:            contextLines,
		IgnoreWhitespace:   self.c.UserConfig().Git.IgnoreWhitespaceInDiffView,
		FoldFormat:         tr.DiffFoldedLines,
		NoFinalNewlineNote: tr.DiffNoFinalNewlineNote,
		CarriageReturnNote: tr.DiffCarriageReturnNote,
		Subtitle:           self.IgnoringWhitespaceSubTitle(),
		Layout:             self.c.State().GetBuiltinDiffViewState().Layout(),
		TabWidth:           self.c.UserConfig().Gui.TabWidth,
		WrapLines:          self.c.UserConfig().Gui.WrapLinesInDiffView,
	}
}

func (self *DiffHelper) contextSize() int {
	return int(min(self.c.UserConfig().Git.DiffContextSize, math.MaxInt32))
}

// CommitViewOptions returns how a page of commits or of a folder lays out its files: with their
// context, whatever the choice of the whole file (t d a), which opens a file of the page. It is not in
// the key either, so that the choice renders nothing again.
func (self *DiffHelper) CommitViewOptions() types.FileDiffOptions {
	options := self.BuiltinDiffOptions()
	options.Context = self.contextSize()
	return options
}

// GetUpdateTaskForCommitsPanel is GetUpdateTaskForRenderingCommitsDiff for the Commits panel. Its
// page shows the occurrences of the text filter, which the other panels' pages do not.
func (self *DiffHelper) GetUpdateTaskForCommitsPanel(commit *models.Commit, refRange *types.RefRange) types.UpdateTask {
	if task := self.commitViewTask(commit, refRange, self.c.Modes().Filtering.GetText()); task != nil {
		return task
	}
	return self.GetUpdateTaskForRenderingCommitsDiff(commit, refRange)
}

// commitViewTask returns the page of the commit, or of the range when there is one, or nil when
// the main view shows the commit as a patch. A text, when given, is the text whose occurrences the
// page shows (see types.CommitViewTask.Text).
func (self *DiffHelper) commitViewTask(commit *models.Commit, refRange *types.RefRange, text string) types.UpdateTask {
	if !context.ShowsCommitView(commit) {
		return nil
	}
	options := self.CommitViewOptions()
	task := &types.CommitViewTask{
		Source:  self.c.Git().Commit,
		Options: options,
		Text:    text,
	}
	if refRange != nil {
		from, to := refRange.From, refRange.To
		task.From, task.To = from.ParentRefName(), to.RefName()
		task.RangeTitle = fmt.Sprintf("%s %s-%s", self.c.Tr.ShowingDiffForRange, from.ShortRefName(), to.ShortRefName())
		task.Paths = self.filterPathsForRange(from, to)
	} else {
		task.Commit = commit.Hash()
		task.Paths = self.FilterPathsForCommit(commit)
	}
	// The identity is the page without its options, which a change of them keeps. A text is part of
	// it, so that a page with another text is shown from its first occurrence.
	task.Identity = strings.Join(append([]string{task.Commit, task.From, task.To}, task.Paths...), "\x00")
	if text != "" {
		task.Identity += "\x00text\x00" + text
	}
	task.Key = fmt.Sprintf("commit-view\x00%s\x00%s\x00%s\x00%s\x00%d\x00%t\x00%s",
		task.Commit, task.From, task.To, strings.Join(task.Paths, "\x00"), options.Context, options.IgnoreWhitespace, text)
	return task
}

// StashViewTask returns the page of a stash entry, under the entry's description (see
// types.CommitViewTask.Stash).
func (self *DiffHelper) StashViewTask(stash *models.StashEntry) types.UpdateTask {
	options := self.CommitViewOptions()
	identity := "stash\x00" + stash.Description()
	return &types.CommitViewTask{
		Key:        fmt.Sprintf("%s\x00%d\x00%t", identity, options.Context, options.IgnoreWhitespace),
		Identity:   identity,
		RangeTitle: stash.Description(),
		// The full name, since a branch may be named stash too.
		From:    stash.FullRefName() + "^",
		To:      stash.FullRefName(),
		Stash:   true,
		Source:  self.c.Git().Commit,
		Options: options,
	}
}

// MainViewTitle is the main view's title over a commit's diff: the panel's own, or the commit
// view's for its page.
func (self *DiffHelper) MainViewTitle(task types.UpdateTask, otherwise string) string {
	if _, ok := task.(*types.CommitViewTask); ok {
		return self.c.Tr.CommitViewTitle
	}
	return otherwise
}

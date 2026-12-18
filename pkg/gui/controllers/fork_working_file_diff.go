package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
)

// Fork: the built-in view shows a working file as one of three comparisons, named by the tabs of
// the main view: Committed and Working (the default), Committed and Staged, and Staged and
// Working. Each comparison is a diff of two of the file's three versions (see workingFileSides).
// Its fallback is git's own diff of the same comparison. The Files panel renders it, and it is
// the only pane: the other pane is not shown for a working file in this view.

// renderBuiltinWorkingDiff renders the selected working file in the built-in view, and reports
// whether it did. It reports false for anything else, which the other renderers keep.
func (self *FilesController) renderBuiltinWorkingDiff(node *filetree.FileNode) bool {
	if !self.context().ShowsBuiltinDiff() {
		return false
	}

	comparison := self.context().Comparison()
	headUnborn := headIsUnborn(self.c)
	oldSide, newSide, staged := workingFileSides(node.File, comparison, headUnborn)
	tr := self.c.Tr

	options := builtinDiffOptions(self.c)
	oldName, newName := comparisonSideNames(tr, comparison)
	options.NoChangesNote = fmt.Sprintf(tr.WorkingComparisonNoChanges, oldName, newName)
	if staged != nil {
		options.HiddenStagedNote = fmt.Sprintf(tr.WorkingComparisonHiddenStaged, comparisonLabel(tr, git_commands.ComparisonCommittedStaged))
	}

	cmdObj := self.c.Git().WorkingTree.ComparisonDiffCmdObj(node.File, comparison, headUnborn, git_commands.DiffModeRaw, self.pathsForDiff(node))
	task := &types.FileDiffTask{
		Key: fmt.Sprintf("working\x00%d\x00%s\x00%s\x00%d\x00%t",
			comparison, oldSide.Key(), newSide.Key(), options.Context, options.IgnoreWhitespace),
		Path:     newSide.Path,
		Old:      oldSide,
		New:      newSide,
		Staged:   staged,
		Reader:   newFileSideReader(self.c),
		Fallback: cmdObj.GetCmd(),
		Options:  options,
		Tabs:     comparisonTabs(tr),
		TabIndex: int(comparison),
	}

	self.c.RenderToMainViews(types.RefreshMainOpts{
		Pair: self.c.MainViewPairs().Normal,
		Main: &types.ViewUpdateOpts{
			Title:    comparisonLabel(tr, comparison),
			SubTitle: options.Subtitle,
			Task:     task,
		},
	})
	return true
}

// workingFileSides returns the two versions the comparison compares, and the index's version when
// the comparison is Committed and Working, which may hide the staged changes. The committed version
// is the file's previous path when a staged rename moved it, and it is absent while HEAD has no commit.
func workingFileSides(file *models.File, comparison git_commands.WorkingFileComparison, headUnborn bool) (
	oldSide types.FileRevision, newSide types.FileRevision, staged *types.FileRevision,
) {
	committed := types.FileRevision{Source: types.FileInHead, Path: file.Path}
	if file.PreviousPath != "" {
		committed.Path = file.PreviousPath
	}
	if headUnborn {
		committed.Source = types.FileAbsent
	}
	index := types.FileRevision{Source: types.FileInIndex, Path: file.Path}
	working := types.FileRevision{Source: types.FileInWorkingTree, Path: file.Path}

	switch comparison {
	case git_commands.ComparisonCommittedStaged:
		return committed, index, nil
	case git_commands.ComparisonStagedWorking:
		return index, working, nil
	default:
		return committed, working, &index
	}
}

// headIsUnborn reports whether the current branch has no commit yet, so that HEAD has no
// committed version of any file.
func headIsUnborn(c *ControllerCommon) bool {
	for _, branch := range c.Model().Branches {
		if branch.Head {
			return branch.CommitHash == ""
		}
	}
	return false
}

// comparisonTabs returns the names of the three comparisons, in the order of the tabs.
func comparisonTabs(tr *i18n.TranslationSet) []string {
	return []string{
		comparisonLabel(tr, git_commands.ComparisonCommittedWorking),
		comparisonLabel(tr, git_commands.ComparisonCommittedStaged),
		comparisonLabel(tr, git_commands.ComparisonStagedWorking),
	}
}

// comparisonLabel names a comparison by the two versions it compares, such as Committed ↔ Working.
func comparisonLabel(tr *i18n.TranslationSet, comparison git_commands.WorkingFileComparison) string {
	oldName, newName := comparisonSideNames(tr, comparison)
	return fmt.Sprintf(tr.WorkingComparisonLabel, oldName, newName)
}

// comparisonSideNames returns the names of the two versions a comparison compares, the old one first.
func comparisonSideNames(tr *i18n.TranslationSet, comparison git_commands.WorkingFileComparison) (string, string) {
	switch comparison {
	case git_commands.ComparisonCommittedStaged:
		return tr.WorkingSideCommitted, tr.WorkingSideStaged
	case git_commands.ComparisonStagedWorking:
		return tr.WorkingSideStaged, tr.WorkingSideWorking
	default:
		return tr.WorkingSideCommitted, tr.WorkingSideWorking
	}
}

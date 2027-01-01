package controllers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
)

// Fork: Files-panel built-in and external comparisons of the selected working-tree
// file, or of a directory as a directory diff: d w (HEAD), d s (index) and d c
// (a typed commit, branch or tag). The left side is the base and the right side the working
// file. They reuse the historical difftool builders, so Git's literal-pathspec
// and tracked-file rules apply. Sticky diff mode is deliberately not consulted.

func (self *FilesController) workingFileDiffBindings() []*types.Binding {
	bindings := []*types.Binding{
		{
			CommandID: "diff.working-file.head", Verb: "diff-head",
			Handler:           self.withItem(self.diffWorkingFileWithHead),
			GetDisabledReason: self.require(self.singleItemSelected(self.workingFileHeadDisabledReason)),
			Description:       self.c.Tr.DiffWorkingFileWithHead,
		},
		{
			CommandID: "diff.working-file.staged", Verb: "diff-staged",
			Handler:           self.withItem(self.diffWorkingFileWithStaged),
			GetDisabledReason: self.require(self.singleItemSelected(self.workingFileStagedDisabledReason)),
			Description:       self.c.Tr.DiffWorkingFileWithStaged,
		},
		{
			CommandID: "diff.working-file.selected-commit", Verb: "diff-commit",
			Handler:           self.withItem(self.promptWorkingFileCommitDiff),
			GetDisabledReason: self.require(self.singleItemSelected(self.workingFileCommitDisabledReason)),
			Description:       self.c.Tr.DiffWorkingFileWithCommit, OpensMenu: true,
		},
	}
	return withExternalDiffBindings(bindings, map[string]func() error{
		"diff-head":   self.withItem(self.builtinDiffWorkingFileWithHead),
		"diff-staged": self.withItem(self.builtinDiffWorkingFileWithStaged),
		"diff-commit": self.withItem(self.builtinPromptWorkingFileCommitDiff),
	})
}

// untrackedWorkingFileDisabledReason rejects an untracked file, which has no
// base version for any of the comparisons. Directories are allowed; Git leaves
// their untracked files out of the comparison.
func (self *FilesController) untrackedWorkingFileDisabledReason(node *filetree.FileNode) *types.DisabledReason {
	if node.GetIsFile() && !node.GetIsTracked() {
		return &types.DisabledReason{Text: self.c.Tr.WorkingFileUntracked}
	}
	return nil
}

func (self *FilesController) workingFileHeadDisabledReason(node *filetree.FileNode) *types.DisabledReason {
	if reason := self.untrackedWorkingFileDisabledReason(node); reason != nil {
		return reason
	}
	// The model's current branch has no commit when HEAD is unborn.
	if headIsUnborn(self.c) {
		return &types.DisabledReason{Text: self.c.Tr.WorkingFileUnbornHead}
	}
	return nil
}

func (self *FilesController) workingFileStagedDisabledReason(node *filetree.FileNode) *types.DisabledReason {
	if reason := self.untrackedWorkingFileDisabledReason(node); reason != nil {
		return reason
	}
	if node.GetIsFile() && !node.GetHasUnstagedChanges() {
		return &types.DisabledReason{Text: self.c.Tr.WorkingFileNoUnstagedChanges}
	}
	return nil
}

func (self *FilesController) workingFileCommitDisabledReason(node *filetree.FileNode) *types.DisabledReason {
	return self.untrackedWorkingFileDisabledReason(node)
}

// workingFileDiffPaths returns the pathspec for a comparison with the working
// tree. Like the Files diffs, it includes the old path of a staged rename and,
// for a directory, the outside ends of renames that cross its boundary.
func (self *FilesController) workingFileDiffPaths(node *filetree.FileNode) ([]string, error) {
	paths := self.pathsForDiff(node)
	if len(paths) == 0 {
		// An empty pathspec would make Git compare the whole repository.
		return nil, errors.New(self.c.Tr.WorkingFileNoPathsMatchFilter)
	}
	return paths, nil
}

// diffWorkingFileWithHead compares HEAD (left) with the working tree (right).
func (self *FilesController) diffWorkingFileWithHead(node *filetree.FileNode) error {
	if reason := self.workingFileHeadDisabledReason(node); reason != nil {
		return disabledReasonError(reason)
	}
	head, err := self.c.Git().Diff.ResolveHeadDiffCommit()
	if err != nil {
		return err
	}
	paths, err := self.workingFileDiffPaths(node)
	if err != nil {
		return err
	}
	return runHistoricalRevisionDiff(self.c, head.OID, false, paths, !node.GetIsFile())
}

// diffWorkingFileWithStaged compares the index (left) with the working tree
// (right). It uses the plain difftool builder with no commit endpoints and does
// not read sticky diff mode.
func (self *FilesController) diffWorkingFileWithStaged(node *filetree.FileNode) error {
	if reason := self.workingFileStagedDisabledReason(node); reason != nil {
		return disabledReasonError(reason)
	}
	// Fork: literal pathspecs, so the selected name opens only that file
	// (fork_literal_pathspecs.go).
	cmd := self.c.Git().Diff.OpenLiteralDiffToolCmdObj(git_commands.DiffToolCmdOptions{
		Filepath:    node.GetPath(),
		IsDirectory: !node.GetIsFile(),
	})
	// Fork: no tool configured asks the user first (fork_external_tool.go).
	return self.c.Helpers().ExternalTool.WithExternalTool(git_commands.ExternalToolDiff, func(apply func(*oscommands.CmdObj) error) error {
		if err := apply(cmd); err != nil {
			return err
		}
		return self.c.RunSubprocessAndRefresh(cmd)
	}, nil)
}

// workingFileCommitPromptTitle is the question of comparing the file or folder with a commit.
func workingFileCommitPromptTitle(tr *i18n.TranslationSet, node *filetree.FileNode) string {
	return fmt.Sprintf(tr.WorkingFileCommitPrompt, node.GetPath())
}

// promptWorkingFileCommitDiff asks for a commit hash and compares it (left)
// with the working tree (right). The selection is captured before the prompt.
func (self *FilesController) promptWorkingFileCommitDiff(node *filetree.FileNode) error {
	if reason := self.workingFileCommitDisabledReason(node); reason != nil {
		return disabledReasonError(reason)
	}
	paths, err := self.workingFileDiffPaths(node)
	if err != nil {
		return err
	}
	directory := !node.GetIsFile()
	git := self.c.Git()
	generation := self.c.State().GetRepoGeneration()
	promptComparisonCommit(self.c, git, generation, workingFileCommitPromptTitle(self.c.Tr, node),
		func(left git_commands.HistoricalDiffCommit) error {
			return runHistoricalRevisionDiff(self.c, left.OID, false, paths, directory)
		})
	return nil
}

func (self *FilesController) builtinDiffWorkingFileWithHead(node *filetree.FileNode) error {
	if reason := self.workingFileHeadDisabledReason(node); reason != nil {
		return disabledReasonError(reason)
	}
	head, err := self.c.Git().Diff.ResolveHeadDiffCommit()
	if err != nil {
		return err
	}
	paths, err := self.workingFileDiffPaths(node)
	if err != nil {
		return err
	}
	if node.GetIsFile() && self.context().ShowsBuiltinDiff() && !self.c.Modes().Diffing.Active() {
		self.context().ShowComparisonLeaving(git_commands.ComparisonCommittedWorking, func() {
			if err := focusMainView(self.c, self.context(), -1); err != nil {
				self.c.ErrorToast(err.Error())
			}
		})
		return nil
	}
	return openComparison(self.c, head.OID, "", paths, !node.GetIsFile())
}

func (self *FilesController) builtinDiffWorkingFileWithStaged(node *filetree.FileNode) error {
	if reason := self.workingFileStagedDisabledReason(node); reason != nil {
		return disabledReasonError(reason)
	}
	paths, err := self.workingFileDiffPaths(node)
	if err != nil {
		return err
	}
	if node.GetIsFile() && self.context().ShowsBuiltinDiff() && !self.c.Modes().Diffing.Active() {
		self.context().ShowComparisonLeaving(git_commands.ComparisonStagedWorking, func() {
			if err := focusMainView(self.c, self.context(), -1); err != nil {
				self.c.ErrorToast(err.Error())
			}
		})
		return nil
	}
	return openComparison(self.c, git_commands.ComparisonIndex, "", paths, !node.GetIsFile())
}

func (self *FilesController) builtinPromptWorkingFileCommitDiff(node *filetree.FileNode) error {
	if reason := self.workingFileCommitDisabledReason(node); reason != nil {
		return disabledReasonError(reason)
	}
	paths, err := self.workingFileDiffPaths(node)
	if err != nil {
		return err
	}
	git, generation := self.c.Git(), self.c.State().GetRepoGeneration()
	promptComparisonCommit(self.c, git, generation, workingFileCommitPromptTitle(self.c.Tr, node), func(left git_commands.HistoricalDiffCommit) error {
		return openComparison(self.c, left.OID, "", paths, !node.GetIsFile())
	})
	return nil
}

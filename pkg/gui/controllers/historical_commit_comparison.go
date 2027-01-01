package controllers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

type historicalCommitComparisonTarget struct {
	c          *ControllerCommon
	git        *commands.GitCommand
	generation int
	left       git_commands.HistoricalDiffCommit
	paths      []string
	directory  bool
	selected   string
	input      string
}

func (target *historicalCommitComparisonTarget) checkRepository() error {
	return checkHistoricalRepository(target.c, target.git, target.generation)
}

// checkHistoricalRepository refuses to act when the repository has been
// switched since the comparison was captured against git and generation.
func checkHistoricalRepository(c *ControllerCommon, git *commands.GitCommand, generation int) error {
	if c.Git() != git || c.State().GetRepoGeneration() != generation {
		return errors.New(c.Tr.BranchSyncRepositoryChanged)
	}
	return nil
}

// promptPastedHistoricalCommit opens the pasted-hash prompt shared by the
// commit and working-file comparisons. The repository captured by git and
// generation is checked on close and on confirm. confirm receives only a hash
// that resolved to a commit (partial, full, unambiguous; see
// ResolveHistoricalComparisonCommit).
func promptPastedHistoricalCommit(c *ControllerCommon, git *commands.GitCommand, generation int, title string, confirm func(git_commands.HistoricalDiffCommit) error) {
	promptPastedHistoricalCommitWithInput(c, git, generation, title, "", func(input string, commit git_commands.HistoricalDiffCommit) error { return confirm(commit) })
}

func promptPastedHistoricalCommitWithInput(c *ControllerCommon, git *commands.GitCommand, generation int, title, initial string, confirm func(string, git_commands.HistoricalDiffCommit) error) {
	c.Prompt(types.PromptOpts{
		Title:          title,
		InitialContent: initial, PreserveWhitespace: true,
		HandleClose: func() error { return checkHistoricalRepository(c, git, generation) },
		HandleConfirm: func(input string) error {
			if err := checkHistoricalRepository(c, git, generation); err != nil {
				return err
			}
			commit, err := git.Diff.ResolveHistoricalComparisonCommit(input)
			if err != nil {
				return err
			}
			return confirm(input, commit)
		},
	})
}

func newHistoricalCommitComparisonTarget(c *ControllerCommon, oid string, paths []string, directory bool) (*historicalCommitComparisonTarget, error) {
	git := c.Git()
	generation := c.State().GetRepoGeneration()
	left, err := git.Diff.ResolveHistoricalComparisonCommit(oid)
	if err != nil {
		return nil, err
	}
	target := &historicalCommitComparisonTarget{
		c: c, git: git, generation: generation, left: left,
		paths: append([]string(nil), paths...), directory: directory, selected: oid,
	}
	if err := target.checkRepository(); err != nil {
		return nil, err
	}
	return target, nil
}

func (target *historicalCommitComparisonTarget) prompt(external bool) {
	promptPastedHistoricalCommitWithInput(target.c, target.git, target.generation,
		fmt.Sprintf(target.c.Tr.HistoricalDiffCommitPrompt, utils.ShortHash(target.selected)), target.input,
		func(input string, right git_commands.HistoricalDiffCommit) error {
			target.input = input
			return previewHistoricalComparison(target.c, target.left, right, target.paths, func(left, right git_commands.HistoricalDiffCommit) error {
				if err := target.checkRepository(); err != nil {
					return err
				}
				if !external {
					return openComparison(target.c, left.OID, right.OID, target.paths, target.directory)
				}
				cmd, err := target.git.Diff.HistoricalCommitComparisonCmdObj(left, right, target.paths, target.directory)
				if err != nil {
					return err
				}
				// Fork: no tool configured asks the user first (fork_external_tool.go).
				return target.c.Helpers().ExternalTool.WithExternalTool(git_commands.ExternalToolDiff, func(apply func(*oscommands.CmdObj) error) error {
					if err := apply(cmd); err != nil {
						return err
					}
					_, runErr := target.c.RunSubprocess(cmd)
					if target.c.Git() == target.git && target.c.State().GetRepoGeneration() == target.generation {
						target.c.Refresh(types.RefreshOptions{})
					}
					return runErr
				}, nil)
			}, func() { target.prompt(external) })
		})
}

func (self *BasicCommitsController) promptHistoricalCommitComparison() error {
	return self.promptHistoricalCommitComparisonMode(true)
}

func (self *BasicCommitsController) promptHistoricalCommitComparisonMode(external bool) error {
	commit, reason := self.historicalCommitSelection(false)
	if reason != nil {
		return disabledReasonError(reason)
	}
	target, err := newHistoricalCommitComparisonTarget(self.c, commit.Hash(), []string{"."}, true)
	if err != nil {
		return err
	}
	target.prompt(external)
	return nil
}

func (self *CommitFilesController) promptHistoricalCommitComparison() error {
	return self.promptHistoricalCommitComparisonMode(true)
}

func (self *CommitFilesController) promptHistoricalCommitComparisonMode(external bool) error {
	selection, reason := self.captureHistoricalFileSelection()
	if reason != nil {
		return disabledReasonError(reason)
	}
	paths := []string{selection.path}
	if selection.previousPath != "" && selection.previousPath != selection.path {
		paths = append(paths, selection.previousPath)
	}
	target, err := newHistoricalCommitComparisonTarget(self.c, selection.oid, paths, !selection.isFile)
	if err != nil {
		return err
	}
	target.prompt(external)
	return nil
}

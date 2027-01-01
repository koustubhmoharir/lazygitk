package controllers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type historicalCommitComparisonTarget struct {
	c          *ControllerCommon
	git        *commands.GitCommand
	generation int
	left       git_commands.HistoricalDiffCommit
	paths      []string
	directory  bool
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

// promptComparisonCommit opens the comparison prompt shared by the commit
// and working-file comparisons. The repository captured by git and generation
// is checked on close and on confirm. confirm receives only an input that
// resolved to a commit (see ResolveComparisonInput).
func promptComparisonCommit(c *ControllerCommon, git *commands.GitCommand, generation int, title string, confirm func(git_commands.HistoricalDiffCommit) error) {
	promptComparisonCommitWithInput(c, git, generation, title, "", func(input string, commit git_commands.HistoricalDiffCommit) error { return confirm(commit) })
}

func promptComparisonCommitWithInput(c *ControllerCommon, git *commands.GitCommand, generation int, title, initial string, confirm func(string, git_commands.HistoricalDiffCommit) error) {
	c.Prompt(types.PromptOpts{
		Title:          title,
		InitialContent: initial, PreserveWhitespace: true,
		FindSuggestionsFunc: c.Helpers().Suggestions.GetRefsSuggestionsFunc(),
		HandleClose:         func() error { return checkHistoricalRepository(c, git, generation) },
		HandleConfirm: func(input string) error {
			if err := checkHistoricalRepository(c, git, generation); err != nil {
				return err
			}
			commit, err := git.Diff.ResolveComparisonInput(input)
			if err != nil {
				return err
			}
			return confirm(input, commit)
		},
	})
}

// newHistoricalCommitComparisonTarget captures the commit that a comparison starts from.
func newHistoricalCommitComparisonTarget(c *ControllerCommon, left git_commands.HistoricalDiffCommit, paths []string, directory bool) (*historicalCommitComparisonTarget, error) {
	target := &historicalCommitComparisonTarget{
		c: c, git: c.Git(), generation: c.State().GetRepoGeneration(), left: left,
		paths: append([]string(nil), paths...), directory: directory,
	}
	if err := target.checkRepository(); err != nil {
		return nil, err
	}
	return target, nil
}

// promptHistoricalComparisonFrom prompts for the commit to compare left with.
// external launches the difftool instead of the built-in comparison.
func promptHistoricalComparisonFrom(c *ControllerCommon, left git_commands.HistoricalDiffCommit, paths []string, directory, external bool) error {
	target, err := newHistoricalCommitComparisonTarget(c, left, paths, directory)
	if err != nil {
		return err
	}
	target.prompt(external)
	return nil
}

func (target *historicalCommitComparisonTarget) prompt(external bool) {
	promptComparisonCommitWithInput(target.c, target.git, target.generation,
		fmt.Sprintf(target.c.Tr.HistoricalDiffCommitPrompt, comparisonName(target.left)), target.input,
		func(input string, right git_commands.HistoricalDiffCommit) error {
			target.input = input
			return resolveComparison(target.c, func(diff *git_commands.DiffCommands) (func() error, error) {
				left, right, _, err := orderComparison(diff, target.c.Tr, target.left, right)
				if err != nil {
					return nil, err
				}
				return func() error {
					return target.preview(left, right, external, func() { target.prompt(external) })
				}, nil
			})
		})
}

// preview shows the comparison of left and right, and compares them when it is
// confirmed. back runs when the preview is cancelled.
func (target *historicalCommitComparisonTarget) preview(left, right git_commands.HistoricalDiffCommit, external bool, back func()) error {
	return previewHistoricalComparison(target.c, left, right, target.paths, func(left, right git_commands.HistoricalDiffCommit) error {
		return target.compare(left, right, external)
	}, back)
}

// compare opens the comparison of left and right, or launches the difftool on
// it. It is refused when the repository has changed since the target was captured.
func (target *historicalCommitComparisonTarget) compare(left, right git_commands.HistoricalDiffCommit, external bool) error {
	if err := target.checkRepository(); err != nil {
		return err
	}
	if !external {
		return openRevisionComparison(target.c, comparisonBetween(left, right, target.paths, target.directory))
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
}

func (self *BasicCommitsController) promptHistoricalCommitComparison() error {
	return self.promptHistoricalCommitComparisonMode(true)
}

func (self *BasicCommitsController) promptHistoricalCommitComparisonMode(external bool) error {
	commit, reason := self.historicalCommitSelection(false)
	if reason != nil {
		return disabledReasonError(reason)
	}
	left, err := self.c.Git().Diff.ResolveHistoricalComparisonCommit(commit.Hash())
	if err != nil {
		return err
	}
	return promptHistoricalComparisonFrom(self.c, left, []string{"."}, true, external)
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
	left, err := self.c.Git().Diff.ResolveHistoricalComparisonCommit(selection.oid)
	if err != nil {
		return err
	}
	return promptHistoricalComparisonFrom(self.c, left, paths, !selection.isFile, external)
}

package controllers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

func markedSummary(summary string) string {
	hash, details, _ := strings.Cut(summary, " ")
	return promptmark.Hash(hash) + " " + details
}

// markedSide marks one side of a comparison: its summary, with the name of the
// ref that named it before the hash.
func markedSide(commit git_commands.HistoricalDiffCommit, summary string) string {
	if commit.Ref == "" {
		return markedSummary(summary)
	}
	return promptmark.RefAs(commit.Ref, git_commands.RefShortName(commit.Ref)) + " " + markedSummary(summary)
}

func previewHistoricalComparison(c *ControllerCommon, left, right git_commands.HistoricalDiffCommit, paths []string, compare func(left, right git_commands.HistoricalDiffCommit) error, back func()) error {
	git := c.Git()
	generation := c.State().GetRepoGeneration()
	leftSummary, err := git.Diff.ComparisonSummary(left.OID)
	if err != nil {
		return err
	}
	rightSummary, err := git.Diff.ComparisonSummary(right.OID)
	if err != nil {
		return err
	}
	var show func() error
	show = func() error {
		if err := checkHistoricalRepository(c, git, generation); err != nil {
			return err
		}
		return c.Menu(types.CreateMenuOptions{
			Title:  c.Tr.ComparisonPreviewTitle,
			Prompt: fmt.Sprintf("%s %s\n%s %s\n%s %s", promptmark.Label(c.Tr.DirActionLeftLabel), markedSide(left, leftSummary), promptmark.Label(c.Tr.DirActionRightLabel), markedSide(right, rightSummary), promptmark.Label(c.Tr.ComparePreviewFiles), strings.Join(markedPaths(paths), ", ")),
			Items: []*types.MenuItem{
				{CommandID: "comparison.confirm", Verb: "compare", Label: c.Tr.ComparePreviewCompare, OnPress: func() error { return compare(left, right) }},
				{CommandID: "comparison.swap", Verb: "swap", Label: c.Tr.ComparePreviewSwap, Keys: []gocui.Key{gocui.NewKeyRune('s')}, OnPress: func() error {
					left, right = right, left
					leftSummary, rightSummary = rightSummary, leftSummary
					return show()
				}},
			},
			OnCancel: func() error {
				if err := checkHistoricalRepository(c, git, generation); err != nil {
					return err
				}
				back()
				return nil
			},
		})
	}
	return show()
}

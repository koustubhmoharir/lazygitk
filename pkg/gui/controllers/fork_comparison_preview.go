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
			Title:  "Compare revisions",
			Prompt: fmt.Sprintf("%s %s\n%s %s\n%s %s", promptmark.Label("LEFT:"), markedSummary(leftSummary), promptmark.Label("RIGHT:"), markedSummary(rightSummary), promptmark.Label("Scope:"), strings.Join(markedPaths(paths), ", ")),
			Items: []*types.MenuItem{
				{CommandID: "comparison.confirm", Verb: "compare", Label: "Compare", OnPress: func() error { return compare(left, right) }},
				{CommandID: "comparison.swap", Verb: "swap", Label: "Swap left and right", Keys: []gocui.Key{gocui.NewKeyRune('s')}, OnPress: func() error {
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

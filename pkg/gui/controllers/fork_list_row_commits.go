package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: Enter on a collapsed row of the simplified graph lists only its commits, in
// Sub-commits. With a run in progress, and on any other commit, Enter lists the changed
// files; the explicit set, which can be elsewhere, doesn't matter.

// EnterListsRowCommits reports which of the two Enter does in list.
func EnterListsRowCommits(list types.Context) bool {
	commits, ok := list.(*context.LocalCommitsContext)
	return ok && commits.CursorOnCollapsedRow() && !commits.IsSelectingRange()
}

func (self *LocalCommitsController) listRowCommitsBinding() *types.Binding {
	return &types.Binding{
		CommandID:   "history.list-row-commits",
		Verb:        "list-row-commits",
		Description: self.c.Tr.ListRowCommits,
		Handler:     func() error { return listRowCommits(self.c) },
		GetDisabledReason: func() *types.DisabledReason {
			if !EnterListsRowCommits(self.context()) {
				return &types.DisabledReason{Text: self.c.Tr.NoApplicableCommandsInThisContext, Inapplicable: true}
			}
			return nil
		},
	}
}

// listRowCommits opens the commits of the row under the cursor of Commits.
func listRowCommits(c *ControllerCommon) error {
	list := c.Contexts().LocalCommits
	start, end := list.RowOf(list.GetSelectedLineIdx())
	commits := list.GetCommits()
	return c.Helpers().SubCommits.ViewSubCommits(helpers.ViewSubCommitsOpts{
		Ref:          commits[start],
		OldestCommit: commits[end].Hash(),
		TitleRef:     fmt.Sprintf(c.Tr.CollapsedCommitCount, end-start+1),
		Context:      list,
	})
}

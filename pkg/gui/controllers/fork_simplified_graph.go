package controllers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: w s switches the simplified commit graph on and off. It is bound to Commits
// only; see context/fork_simplified_graph.go.

// cursorShowsOneCommit disables a command for one commit while the cursor is on a collapsed
// row. It is for the commands that take the cursor commit of an ordinary range, and so can't
// use singleItemSelected, which would refuse the range too.
func (self *BasicCommitsController) cursorShowsOneCommit() *types.DisabledReason {
	if cursorOnCollapsedRow(self.context) {
		return &types.DisabledReason{Text: self.c.Tr.RangeSelectNotSupported, Inapplicable: true}
	}
	return nil
}

// cursorOnCollapsedRow is false for the lists that have no rows.
func cursorOnCollapsedRow(list types.Context) bool {
	rows, ok := list.(interface{ CursorOnCollapsedRow() bool })
	return ok && rows.CursorOnCollapsedRow()
}

// titleWithHiddenCount adds the number of selected commits to the title of a question when
// the selection hides some of them.
func (self *LocalCommitsController) titleWithHiddenCount(title string, count int) string {
	if !self.context().SelectionHidesCommits() {
		return title
	}
	return fmt.Sprintf(self.c.Tr.TitleWithCommitCount, title, count)
}

// addSimplifiedGraphBinding is the integration point in LocalCommitsController.
func (self *LocalCommitsController) addSimplifiedGraphBinding(bindings []*types.Binding) []*types.Binding {
	// Right and Left are quiet when they have nothing to do, as in the file trees
	rowBinding := func(id string, description string, can func() bool, do func() bool) *types.Binding {
		return &types.Binding{
			CommandID:   id,
			Verb:        strings.TrimPrefix(id, "history."),
			Description: description,
			Handler: func() error {
				if do() {
					self.c.PostRefreshUpdate(self.context())
				}
				return nil
			},
			GetDisabledReason: func() *types.DisabledReason {
				if !can() {
					return &types.DisabledReason{Text: self.c.Tr.NoApplicableCommandsInThisContext, Inapplicable: true}
				}
				return nil
			},
		}
	}

	return append(bindings, rowBinding(
		"history.expand-commit-row", self.c.Tr.ExpandCommitRow,
		func() bool { return self.context().CursorOnCollapsedRow() },
		func() bool { return self.context().ExpandCursorRow() },
	), rowBinding(
		"history.collapse-commit-row", self.c.Tr.CollapseCommitRow,
		func() bool { return self.context().CanCollapseCursorSequence() },
		func() bool { return self.context().CollapseCursorSequence() },
	), self.listRowCommitsBinding(), &types.Binding{
		CommandID:   "history.toggle-simplified-graph",
		Verb:        "toggle-simplified-graph",
		Description: self.c.Tr.SimplifiedGraph,
		Handler:     self.toggleSimplifiedGraph,
		GetDisabledReason: func() *types.DisabledReason {
			filter := self.c.Modes().Filtering
			if filter.GetPath() != "" || filter.GetAuthor() != "" || filter.HasMessageOrTextFilter() {
				return &types.DisabledReason{Text: self.c.Tr.SimplifiedGraphWithLogFilter}
			}
			return nil
		},
	})
}

func (self *LocalCommitsController) toggleSimplifiedGraph() error {
	self.context().ToggleSimplifiedGraph()

	if self.context().GetSimplifiedGraph() {
		self.context().SetLimitCommits(false)
	}

	return self.c.WithWaitingStatus(self.c.Tr.LoadingCommits, func(gocui.Task) error {
		self.c.RefreshFromWorker(types.RefreshOptions{Scope: []types.RefreshableView{types.COMMITS}})
		return nil
	})
}

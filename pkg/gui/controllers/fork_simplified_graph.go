package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: w s switches the simplified commit graph on and off. It is bound to Commits
// only; see context/fork_simplified_graph.go.

// addSimplifiedGraphBinding is the integration point in LocalCommitsController.
func (self *LocalCommitsController) addSimplifiedGraphBinding(bindings []*types.Binding) []*types.Binding {
	return append(bindings, &types.Binding{
		CommandID:   "history.toggle-simplified-graph",
		Verb:        "toggle-simplified-graph",
		Description: self.c.Tr.SimplifiedGraph,
		Handler:     self.toggleSimplifiedGraph,
		GetDisabledReason: func() *types.DisabledReason {
			if self.c.Modes().Filtering.GetPath() != "" || self.c.Modes().Filtering.GetAuthor() != "" {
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

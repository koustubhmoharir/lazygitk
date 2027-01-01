package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: F3 and Shift+F3 go to the next and previous occurrence of the text filter in a commit's page or
// file (see helpers.DiffLineHelper.GotoOccurrence). They are bound in the focused main view, and in
// Commits and Commit files, where they act on the main view beside them. A search of the view itself
// keeps the keys, since the view handles them first. The keys are in keymap/default_paths.go only, as
// n and N, upstream's keys of the next and previous match, have other uses in Commits.
func occurrenceKeyBindings(c *ControllerCommon, view func() *gocui.View) []*types.Binding {
	disabled := func() *types.DisabledReason {
		// While the view is still being read, its first occurrence can be further down.
		manager := c.GetViewBufferManagerForView(view())
		loading := manager != nil && manager.IsLoading()
		if c.Modes().Filtering.GetText() == "" || view().OccurrenceCount() == 0 && !loading {
			return &types.DisabledReason{Text: c.Tr.NoOccurrences, Inapplicable: true}
		}
		return nil
	}
	return []*types.Binding{
		{
			CommandID:         "search.next-occurrence",
			Verb:              "next-occurrence",
			Handler:           func() error { return c.Helpers().DiffLine.GotoOccurrence(view(), true) },
			GetDisabledReason: disabled,
			Description:       c.Tr.NextOccurrence,
		},
		{
			CommandID:         "search.previous-occurrence",
			Verb:              "previous-occurrence",
			Handler:           func() error { return c.Helpers().DiffLine.GotoOccurrence(view(), false) },
			GetDisabledReason: disabled,
			Description:       c.Tr.PreviousOccurrence,
		},
	}
}

// pageViewOfCommits is the main view of the pane that shows a commit's page.
func pageViewOfCommits(c *ControllerCommon) func() *gocui.View {
	return func() *gocui.View { return c.MainViewPairs().Normal.Main.GetView() }
}

package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: t d m is the blame's option to detect lines moved or copied (git blame -M -C). It is listed in
// the t d menu wherever the focus is, and crossed out outside the blame view. Changing it draws the
// blame again, with its line selected, and it stays on for the session.
func blameToggleMovesBinding(c *ControllerCommon) *types.Binding {
	return &types.Binding{
		CommandID: "blame.toggle-moves",
		Verb:      "toggle-moves",
		Handler: func() error {
			blame := c.Contexts().Blame
			blame.SetDetectMoves(!blame.DetectMoves())
			c.Helpers().Blame.Refresh()
			return nil
		},
		GetDisabledReason: func() *types.DisabledReason {
			if c.Context().Current().GetKey() != context.BLAME_CONTEXT_KEY {
				return &types.DisabledReason{Text: c.Tr.BlameOptionOutsideReason}
			}
			return nil
		},
		Checked:     func() bool { return c.Contexts().Blame.DetectMoves() },
		Description: c.Tr.BlameDetectMoves,
	}
}

package gui

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: blame uses the whole main area in every screen mode.
func (gui *Gui) blamingMainContextPair() types.MainContextPair {
	return types.NewMainContextPair(
		gui.State.Contexts.Blame,
		nil,
	)
}

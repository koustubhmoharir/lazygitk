package gui

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the blame view's main pair. The blame is the main pane, and its details pane is the normal
// secondary pane, which shows the commit the selected line comes from.
func (gui *Gui) blamingMainContextPair() types.MainContextPair {
	return types.NewMainContextPair(
		gui.State.Contexts.Blame,
		gui.State.Contexts.NormalSecondary,
	)
}

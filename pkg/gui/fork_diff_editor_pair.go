package gui

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the diff editor's main pair. The editor is the main pane, with no details pane beside it: the
// diff it edits is the one that Escape returns to.
func (gui *Gui) diffEditingMainContextPair() types.MainContextPair {
	return types.NewMainContextPair(gui.State.Contexts.DiffEditor, nil)
}

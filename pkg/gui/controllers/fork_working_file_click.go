package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: in the Staged ↔ Working comparison drawn side by side, a click in a column makes that side the
// active one, as F6 does, so that the user sees which side x and Ctrl+S act on. The click has already
// selected its row, which is kept. Clicks in the other comparisons, and in the inline layout, only select.

// activateClickedSide makes the side whose column holds the clicked column x the active one. It does
// nothing unless the pane shows the Staged ↔ Working comparison side by side, both sides can be edited,
// and the click lands in a column rather than on the bar.
func (e workingFileEditor) activateClickedSide(pane types.DiffPaneContext, x int) {
	session := e.shownIn(pane)
	if session == nil || session.Comparison() != git_commands.ComparisonStagedWorking || !session.CanSwitchSides() {
		return
	}
	view := pane.GetView()
	width := e.c.Helpers().DiffLine.RenderWidth(view)
	if !types.SplitDiff(e.c.State().GetDiffRendererConfigManager().Layout(), width, e.c.UserConfig().Gui.WrapLinesInDiffView) {
		return
	}
	side, ok := types.SideAtColumn(x, width)
	if !ok || side == session.Active() {
		return
	}
	session.SwitchActive()
	// The click keeps the line it selected, so the redraw puts the view back where it was.
	place := viewPlace{origin: view.OriginY(), cursor: view.SelectedLineIdx()}
	e.c.GocuiGui().BeginBlockingEvents()
	e.redraw(e.c.GocuiGui().EndBlockingEvents, &place)
}

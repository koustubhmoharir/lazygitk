package gui

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the built-in view's rows are sized from the width of the pane when they are side by side, so
// a change of that width draws the diff again. Rows that are inline wrap by themselves, and need no
// redraw. The line the user is reading is kept, as when the context size changes (see
// PreserveDiffPositionOnRerender).

// builtinDiffShower is a context whose selected file the built-in view shows as a diff.
type builtinDiffShower interface {
	ShowsBuiltinDiff() bool
}

// rerenderDiffLayoutOnWidthChange draws the diff of the main view again when the width it is laid out
// to has changed in a way that changes its side-by-side columns. It is called on each layout pass,
// and does nothing unless the width changed and the layout is side by side at either width.
func (gui *Gui) rerenderDiffLayoutOnWidthChange() {
	view := gui.Views.Main
	width := gui.renderWidth(view)
	oldWidth := gui.PrevLayout.DiffWidth
	gui.PrevLayout.DiffWidth = width
	if width == oldWidth {
		return
	}
	layout := gui.stateAccessor.GetDiffRendererConfigManager().Layout()
	wrap := gui.UserConfig().Gui.WrapLinesInDiffView
	if !types.SplitDiff(layout, width, wrap) && !types.SplitDiff(layout, oldWidth, wrap) {
		return
	}
	// The render is made once the layout is settled, when the view's width is known for the render.
	gui.afterLayout(func() error {
		current := gui.c.Context().CurrentSide()
		if shower, ok := current.(builtinDiffShower); !ok || !shower.ShowsBuiltinDiff() {
			return nil
		}
		gui.helpers.DiffLine.PreserveDiffPositionOnRerender(view)
		current.HandleRenderToMain()
		return nil
	})
}

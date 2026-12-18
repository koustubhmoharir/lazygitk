package gui

import "github.com/jesseduffield/lazygit/pkg/gui/context"

// rerenderBlameOnWidthChange draws the blame again, from the result it holds, when the width of the blame
// view changes, as a screen mode change or a terminal resize does. The blame's columns are sized from that
// width. Git is not run again: the line and the scroll the view is at are kept.
func (gui *Gui) rerenderBlameOnWidthChange() {
	if gui.Views.Blame == nil {
		return
	}
	width := gui.Views.Blame.InnerWidth()
	oldWidth := gui.PrevLayout.BlameWidth
	gui.PrevLayout.BlameWidth = width
	if width == oldWidth {
		return
	}
	gui.afterLayout(func() error {
		if gui.c.Context().Current().GetKey() != context.BLAME_CONTEXT_KEY {
			return nil
		}
		gui.helpers.Blame.Redraw()
		return nil
	})
}

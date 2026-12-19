package gui

import "github.com/jesseduffield/lazygit/pkg/gui/context"

// rerenderBlameOnWidthChange draws the blame again, from the result it holds, when the width of the blame
// view changes, as a screen mode change or a terminal resize does. The blame's columns are sized from that
// width. Git is not run again: the line and the scroll the view is at are kept.
func (gui *Gui) rerenderBlameOnWidthChange() {
	view := gui.Views.Blame
	paintedWidth := gui.PrevLayout.BlameWidth
	if view == nil || !view.Visible || paintedWidth < 0 || view.InnerWidth() == paintedWidth || gui.mainView() != view {
		return
	}
	gui.afterLayout(func() error {
		// Focus or a pending refresh can change before the layout completes.
		if gui.c.Context().CurrentStatic().GetKey() != context.BLAME_CONTEXT_KEY ||
			gui.PrevLayout.BlameWidth != paintedWidth || view.InnerWidth() == paintedWidth {
			return nil
		}
		if task := gui.helpers.Blame.ResizeTask(); task != nil {
			return gui.newBlameTask(view, task)
		}
		return nil
	})
}

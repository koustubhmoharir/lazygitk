package helpers

import "github.com/jesseduffield/lazygit/pkg/gocui"

// Fork: RenderWidth is the width a diff is laid out to in a view. The built-in view's side-by-side
// columns are sized from it, and a click in a column is found from it, so both read it here.

// RenderWidth is the width a render into view is laid out to: the view's own, less the columns the
// custom patch's marks take from it where they are drawn over the render (see ShowsInclusionGutter).
func (self *DiffLineHelper) RenderWidth(view *gocui.View) int {
	width := view.InnerWidth()
	if self.ShowsInclusionGutter(view) {
		width -= view.InclusionGutterWidthWhenShown()
	}
	return max(0, width)
}

package gui

// Fork: the top screen line of the editor's view. The view scrolls as little as it can to keep the caret
// on the screen, and after a change of the text or a switch of side it keeps the caret on the screen row
// it was on, since the rows above the caret may have appeared or vanished in the diff.

// scrollToShow returns the top screen line that brings screen line line into the n lines of the view
// that start at top, scrolling as little as possible. total is the number of screen lines of the layout.
func scrollToShow(top, n, line, total int) int {
	switch {
	case line < top:
		top = line
	case line >= top+n:
		top = line - n + 1
	}
	return clampTop(top, n, total)
}

// keepRow returns the top screen line that keeps the caret on the same screen row after a change: the caret
// was at oldLine with the view at oldTop, and is now at newLine. The distance from the top to the caret is
// kept, so that a row that appeared or vanished above it does not move the caret on the screen. The caller
// then brings the caret into view with scrollToShow, since the layout's end may have stopped the scroll.
func keepRow(oldTop, oldLine, newLine, n, total int) int {
	return clampTop(newLine-(oldLine-oldTop), n, total)
}

// clampTop returns top, brought into the range where the n lines of the view are all in the layout, or
// where the view starts at the top when the layout is shorter than the view.
func clampTop(top, n, total int) int {
	return min(max(top, 0), max(total-n, 0))
}

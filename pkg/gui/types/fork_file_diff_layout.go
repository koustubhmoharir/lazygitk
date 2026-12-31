package types

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

// Fork: the rules of the built-in view's side-by-side layout, which the rendering and the keys both
// need: which layout a pane's width gets, and which side a click in the pane lands in. They live
// here so that the controllers and the gui can share them. The drawing is in pkg/gui.

// SideBySideMinWidth is the width of a pane, in columns, from which the automatic layout puts the
// two sides side by side. Narrower panes show the diff inline.
const SideBySideMinWidth = 100

// ColumnSeparatorWidth is the width of the bar between the two columns of a side-by-side row.
const ColumnSeparatorWidth = 1

// minSideBySideWidth is the narrowest pane the side-by-side layout is drawn in: one column of text
// on each side, and the bar between them.
const minSideBySideWidth = 2 + ColumnSeparatorWidth

// SideBySideFor reports whether the rows of a diff are laid out side by side in a pane width columns
// wide. The automatic layout chooses by the width; a pane too narrow for two columns is shown inline,
// whichever layout is asked for.
func SideBySideFor(layout config.DiffLayout, width int) bool {
	return SplitDiff(layout, width, true)
}

// SplitDiff keeps more space for each column when long lines are clipped.
func SplitDiff(layout config.DiffLayout, width int, wrap bool) bool {
	if width < minSideBySideWidth {
		return false
	}
	switch layout {
	case config.DiffLayoutSideBySide:
		return true
	case config.DiffLayoutInline:
		return false
	case config.DiffLayoutAutomatic:
		if !wrap {
			return width >= 140
		}
		return width >= SideBySideMinWidth
	}
	return false
}

// ColumnWidthOf returns the width of each column of a side-by-side row in a pane width columns
// wide. The two columns are equal and the bar takes one column; a column left over when the width
// is even is not drawn.
func ColumnWidthOf(width int) int {
	return (width - ColumnSeparatorWidth) / 2
}

// SideAtColumn returns the side of a side-by-side row whose column holds the screen column x, of a
// pane width columns wide. The old side is on the left and the new one on the right. ok is false for
// the bar and for the column left over.
func SideAtColumn(x int, width int) (side filediff.Side, ok bool) {
	columnWidth := ColumnWidthOf(width)
	switch {
	case x >= 0 && x < columnWidth:
		return filediff.SideOld, true
	case x > columnWidth && x <= 2*columnWidth:
		return filediff.SideNew, true
	}
	return 0, false
}

package gocui

import "github.com/gdamore/tcell/v3"

// ReviewLine describes decorations on one visible screen line. Coordinates
// exclude the optional custom-patch gutter. End columns are exclusive.
type ReviewLine struct {
	Numbers           [2]ColumnRange
	Selection         ColumnRange
	Marker            int
	current, selected bool
}
type ColumnRange struct{ Start, End int }

func (l ReviewLine) paint(x int, ch string, fg, bg Attribute, current, selected bool) (string, Attribute, Attribute) {
	if x >= l.Selection.Start && x < l.Selection.End {
		return ch, ColorBlack, ColorCyan
	}
	if selected {
		for _, span := range l.Numbers {
			if x >= span.Start && x < span.End {
				if current && x == l.Marker && ch == " " {
					ch = "▶"
				}
				if current && l.Marker >= span.Start && l.Marker < span.End {
					return ch, ColorBlack | AttrBold, ColorCyan
				}
				return ch, ColorWhite | AttrBold, ColorBlue
			}
		}
	}
	return ch, fg, bg
}

// SearchMatchColumn returns the logical column of the current match for a
// text cursor following SelectSearchResult. A row-only match has no column.
func (v *View) SearchMatchColumn() int {
	i := v.searcher.currentSearchIndex
	if i < 0 || i >= len(v.searcher.searchPositions) {
		return -1
	}
	return v.searcher.searchPositions[i].XStart
}

// CursorStyle returns the terminal style for the active view. The default
// resets the shape when focus moves to a prompt or another pane.
func (v *View) cursorStyle() tcell.CursorStyle {
	if v.BarCaret {
		return tcell.CursorStyleSteadyBar
	}
	if v.ReviewKey != nil {
		return tcell.CursorStyleSteadyBlock
	}
	return tcell.CursorStyleDefault
}

package gocui

import "github.com/gdamore/tcell/v3"

// LineWrapping is how the view wraps one of its buffer lines, for what places a cursor or a
// highlight in the line's text.
type LineWrapping struct {
	// Starts holds, for each segment, the column of the unwrapped line that it begins at. A space
	// that the view breaks at is in no segment. It is empty for a line the view doesn't have.
	Starts []int
	// Width is the number of columns the view wraps at, or 0 when it doesn't wrap.
	Width int
}

// LineWrapping returns how the view wraps the buffer line now. It locks the view, so ReviewLine,
// which is called while the view is drawn, is given it instead.
func (v *View) LineWrapping(bufferLine int) LineWrapping {
	v.writeMutex.Lock()
	defer v.writeMutex.Unlock()

	v.refreshViewLinesIfNeeded()
	return v.lineWrapping(bufferLine)
}

// lineWrapping reads the wrapping from the view's own wrapped segments, which are slices of the
// line's cells. writeMutex must be held, and the view lines be current.
func (v *View) lineWrapping(bufferLine int) LineWrapping {
	if bufferLine < 0 || bufferLine >= len(v.buf.lines) {
		return LineWrapping{}
	}
	line := &v.buf.lines[bufferLine]
	if line.wrappedStarts == nil {
		column, cell := 0, 0
		for _, segment := range line.wrappedCells {
			for ; cell < cap(line.cells)-cap(segment); cell++ {
				column += line.cells[cell].width
			}
			line.wrappedStarts = append(line.wrappedStarts, column)
		}
	}
	return LineWrapping{Starts: line.wrappedStarts, Width: line.wrappedColumns}
}

// ReviewLine describes decorations on one visible screen line. Coordinates
// exclude the optional custom-patch gutter. End columns are exclusive.
type ReviewLine struct {
	Numbers   [2]ColumnRange
	Selection ColumnRange
	Marker    int
	// Plain says that the line has no decorations of its own, so that the view highlights it as it
	// does any selected line.
	Plain             bool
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

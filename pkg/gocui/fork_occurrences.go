package gocui

import "github.com/rivo/uniseg"

// Fork: occurrences are the places where a text occurs in a view's changed lines, which the owner of
// the view names as stops (see gui/fork_commit_view_occurrences.go). They are drawn as search matches,
// and F3 moves between the stops. They are kept apart from the search, so that they are only shown
// while no search is active, and a search started over them replaces them.
//
// A stop is a line of the owner's. Its matches are every case-sensitive, literal occurrence of the text in the
// line, on each screen line the line takes. A stop is shown at its first screen line that has a whole
// match, or at its first screen line when no match is whole (a match split by wrapping). A stop whose
// Match is false is shown, but its text is not highlighted, such as the heading of a file.
//
// The positions are worked out from the view's lines when they are read or drawn, so they follow the
// wrapping and the width. A stop that is not rendered yet has no position.

// OccurrenceStop is a line of the view that is an occurrence of the text. See the comment above.
type OccurrenceStop struct {
	// Line is the first buffer line of the stop, and Lines is how many it takes: a line that the
	// owner has wrapped itself takes several.
	Line, Lines int
	// Match says whether the text is highlighted in the line.
	Match bool
}

// occurrenceState is what a view shows of the occurrences of a text.
type occurrenceState struct {
	text  string
	stops []OccurrenceStop
	// current is the stop that the current match is on.
	current int
	// ys is the view line that each stop is shown at, or -1 while it isn't rendered. byY holds the
	// matches that are drawn on each view line.
	ys  []int
	byY map[int][]occurrenceMatch
}

// occurrenceMatch is a match of a stop on one screen line. The positions are as SearchPosition's.
type occurrenceMatch struct {
	SearchPosition
	stop int
}

// SetOccurrences shows the stops as the occurrences of text, and keeps the current stop when the
// stops are the same text's and the current one is still among them. It is called by the owner of
// the view, on the UI thread.
func (v *View) SetOccurrences(text string, stops []OccurrenceStop) {
	v.writeMutex.Lock()
	defer v.writeMutex.Unlock()

	if len(stops) == 0 {
		v.occurrences = nil
	} else {
		current := 0
		if v.occurrences != nil && v.occurrences.text == text && v.occurrences.current < len(stops) {
			current = v.occurrences.current
		}
		v.occurrences = &occurrenceState{text: text, stops: stops, current: current}
	}
	v.searcher.positionsStale = true
	v.needsRedraw = true
}

// ClearOccurrences stops showing the occurrences.
func (v *View) ClearOccurrences() {
	v.writeMutex.Lock()
	defer v.writeMutex.Unlock()

	v.occurrences = nil
	v.searcher.positionsStale = true
	v.needsRedraw = true
}

// OccurrenceCount returns the number of stops.
func (v *View) OccurrenceCount() int {
	v.writeMutex.Lock()
	defer v.writeMutex.Unlock()

	if v.occurrences == nil {
		return 0
	}
	return len(v.occurrences.stops)
}

// CurrentOccurrence returns the index of the current stop, or -1 when there are none.
func (v *View) CurrentOccurrence() int {
	v.writeMutex.Lock()
	defer v.writeMutex.Unlock()

	if v.occurrences == nil {
		return -1
	}
	return v.occurrences.current
}

// OccurrenceViewLine returns the view line that stop i is shown at, and false while the stop's line
// isn't rendered.
func (v *View) OccurrenceViewLine(i int) (int, bool) {
	v.writeMutex.Lock()
	defer v.writeMutex.Unlock()

	v.refreshViewLinesIfNeeded()
	v.refreshSearchPositionsIfNeeded()
	if v.occurrences == nil || i < 0 || i >= len(v.occurrences.ys) || v.occurrences.ys[i] < 0 {
		return 0, false
	}
	return v.occurrences.ys[i], true
}

// SelectOccurrence makes stop i the current one, and puts the cursor on its line. The line is scrolled
// into view as a search match is, or, when linesAbove is not negative, put that many lines below the
// top of the view. The columns scroll to the stop's first match, as for a search match.
func (v *View) SelectOccurrence(i int, linesAbove int) {
	v.writeMutex.Lock()
	v.refreshViewLinesIfNeeded()
	v.refreshSearchPositionsIfNeeded()
	o := v.occurrences
	if o == nil || i < 0 || i >= len(o.stops) || o.ys[i] < 0 {
		v.writeMutex.Unlock()
		return
	}
	o.current = i
	y := o.ys[i]
	var first *occurrenceMatch
	for _, m := range o.byY[y] {
		if m.stop == i {
			first = &m
			break
		}
	}
	if linesAbove >= 0 {
		// A view that shows all its lines is not scrolled, nor is one past its end.
		// In a low view, fewer lines are above it, so that it is on screen.
		linesAbove = min(linesAbove, max(0, v.InnerHeight()-1)/2)
		v.SetOriginY(max(0, min(y-linesAbove, len(v.viewLines)-v.InnerHeight())))
	} else {
		v.SetOriginY(calculateNewOrigin(y, v.oy, len(v.viewLines), v.InnerHeight()))
	}
	v.cx = v.ox
	v.cy = y - v.oy
	v.needsRedraw = true
	v.writeMutex.Unlock()

	// Fork: as a search match, the columns scroll to it, unless the view keeps its columns.
	if first != nil && !v.KeepOriginXOnSearch {
		v.scrollColumnsIntoView(first.XStart, first.XEnd)
	}
	if v.searcher.onSelectItem != nil {
		v.searcher.onSelectItem(v, y)
	}
}

// VisibleOccurrence returns the view line of the current stop when it is on screen, and the view shows
// occurrences.
func (v *View) VisibleOccurrence() (int, bool) {
	if v.IsSearching() {
		return 0, false
	}
	y, ok := v.OccurrenceViewLine(v.CurrentOccurrence())
	return y, ok && y >= v.OriginY() && y < v.OriginY()+v.InnerHeight()
}

// updateOccurrencePositions works out the view line of each stop and the matches on the lines. The
// caller holds writeMutex, and the view's lines are current.
func (v *View) updateOccurrencePositions() {
	o := v.occurrences
	o.ys = make([]int, len(o.stops))
	o.byY = map[int][]occurrenceMatch{}

	// The view lines of each stop's buffer line, in one pass over the view.
	spans := map[int][2]int{}
	for y, vline := range v.viewLines {
		stopLine := vline.linesY
		if stopLine < 0 || stopLine >= len(v.buf.lines) || v.buf.lines[stopLine].cells == nil {
			continue
		}
		span, seen := spans[stopLine]
		if !seen {
			span[0] = y
		}
		span[1] = y
		spans[stopLine] = span
	}

	for i, stop := range o.stops {
		o.ys[i] = -1
		whole := false
		for line := stop.Line; line < stop.Line+max(1, stop.Lines); line++ {
			span, ok := spans[line]
			if !ok {
				break
			}
			if o.ys[i] < 0 {
				o.ys[i] = span[0]
			}
			if !stop.Match {
				break
			}
			if y, ok := v.addOccurrenceMatches(i, line, span[0], span[1]-span[0]+1, o.text); ok && !whole {
				o.ys[i], whole = y, true
			}
		}
	}
}

// addOccurrenceMatches adds the matches of the text in a buffer line, which takes the view lines from
// first, and returns the first view line that has a whole match, if one has.
func (v *View) addOccurrenceMatches(i int, bufferLine int, first int, segments int, text string) (int, bool) {
	o := v.occurrences
	cells := v.buf.lines[bufferLine].cells
	starts := v.lineWrapping(bufferLine).Starts
	if len(starts) == 0 {
		starts = []int{0}
	}
	shownWhole := -1
	for _, column := range occurrenceColumns(cells, text) {
		xStart, xEnd := column[0], column[1]
		whole := -1
		for s := range min(segments, len(starts)) {
			segStart, segEnd := starts[s], 1<<30
			if s+1 < len(starts) {
				segEnd = starts[s+1]
			}
			from, to := max(xStart, segStart), min(xEnd, segEnd)
			if from >= to {
				continue
			}
			y := first + s
			o.byY[y] = append(o.byY[y], occurrenceMatch{
				SearchPosition: SearchPosition{XStart: from - segStart, XEnd: to - segStart, Y: y},
				stop:           i,
			})
			if from == xStart && to == xEnd && whole < 0 {
				whole = y
			}
		}
		if whole >= 0 && shownWhole < 0 {
			shownWhole = whole
		}
	}
	return shownWhole, shownWhole >= 0
}

// occurrenceColumns returns the columns that the text occupies in the cells of a line, as half-open
// ranges. The match is case-sensitive and literal, over whole graphemes.
func occurrenceColumns(cells []cell, text string) [][2]int {
	graphemes := stringToGraphemes(text)
	if len(graphemes) == 0 {
		return nil
	}
	width := uniseg.StringWidth(text)
	var columns [][2]int
	x := 0
	for start := range cells {
		found := start+len(graphemes) <= len(cells)
		for i := 0; found && i < len(graphemes); i++ {
			found = cells[start+i].chr == graphemes[i]
		}
		if found {
			columns = append(columns, [2]int{x, x + width})
		}
		x += cells[start].width
	}
	return columns
}

// isOccurrenceMatch is isPatternMatchedRune while the view shows occurrences. The matched text is not
// highlighted in a line number of a review, since the numbers are not part of the text.
func (v *View) isOccurrenceMatch(x, y int) (bool, bool) {
	adjustedY := y + v.oy
	adjustedX := v.contentX(x)
	if v.Highlight && v.ReviewLine != nil && !v.reviewLine.Plain {
		for _, span := range v.reviewLine.Numbers {
			if column := x - v.inclusionGutterWidth(); column >= span.Start && column < span.End {
				return false, false
			}
		}
	}
	for _, m := range v.occurrences.byY[adjustedY] {
		if adjustedX >= m.XStart && adjustedX < m.XEnd {
			return true, m.stop == v.occurrences.current
		}
	}
	return false, false
}

package gocui

import "slices"

// FreshLine returns the text that a buffer line should be drawn as by now, and false for a line that is up to
// date. It differs from the text that was written only in its colours. It is called with the view locked.
type FreshLine func(bufferLine int) (string, bool)

// SetFreshLine lets the writer of the view's content colour its lines after it wrote them, as syntax colours
// take longer than the text. At each draw, f is asked for the lines that the view shows, and only those. It
// goes with the content that is being rendered, or else with the content shown, and is dropped with it.
func (v *View) SetFreshLine(f FreshLine) {
	v.writeMutex.Lock()
	defer v.writeMutex.Unlock()

	if v.offscreen != nil {
		v.offscreen.freshLine = f
	} else {
		v.buf.freshLine = f
	}
	v.needsRedraw = true
}

// NewScratch returns a view that isn't shown, for writing a long content off the UI thread, before
// CopyContent hands it to v.
func (v *View) NewScratch() *View {
	scratch := NewView(v.name, 0, 0, v.x1-v.x0, v.y1-v.y0, v.outMode)
	scratch.TabWidth = v.TabWidth
	scratch.AutoRenderHyperLinks = v.AutoRenderHyperLinks
	return scratch
}

// Redraw makes the next frame draw the view again, though its content is the same.
func (v *View) Redraw() {
	v.writeMutex.Lock()
	defer v.writeMutex.Unlock()

	v.needsRedraw = true
}

// freshenLines replaces the lines on n view lines, from the first one on, that are not up to date. The view
// lines must be current.
func (v *View) freshenLines(first, n int) {
	if v.buf.freshLine == nil {
		return
	}
	for y := first; y < min(first+n, len(v.viewLines)); y++ {
		bufferLine := v.viewLines[y].linesY
		if y > first && v.viewLines[y].linesX > 0 {
			continue
		}
		text, ok := v.buf.freshLine(bufferLine)
		if !ok {
			continue
		}
		fresh := &viewBuffer{ei: newEscapeInterpreter(v.outMode)}
		fresh.write(v, []byte(text))
		line := &v.buf.lines[bufferLine]
		sameText := func(a, b cell) bool { return a.chr == b.chr }
		if len(fresh.lines) != 1 || !slices.EqualFunc(line.cells, fresh.lines[0].cells, sameText) {
			continue
		}
		// The old cells may be shared with a copy of the view's content, so they are left as they are.
		line.cells, line.trailingFillAttributes = fresh.lines[0].cells, fresh.lines[0].trailingFillAttributes
		line.wrappedCells = lineWrap(line.cells, line.wrappedColumns)
		start := y - v.viewLines[y].linesX
		for i, segment := range line.wrappedCells {
			v.viewLines[start+i].line = segment
			v.viewLines[start+i].trailingFillAttributes = line.segmentFill(i)
		}
	}
}

// segmentFill returns the trailing fill of wrapped segment j of the line. When the line opted in
// via '\x1b[K', the LAST segment uses those colors directly; earlier segments use the colors of
// their own last cell, so the trailing area matches the bg active where that segment ended rather
// than bleeding the '\x1b[K' bg back across color changes in the line.
func (l *lineType) segmentFill(j int) *trailingFillAttributes {
	segment := l.wrappedCells[j]
	switch {
	case l.trailingFillAttributes == nil:
		return nil
	case j == len(l.wrappedCells)-1:
		return l.trailingFillAttributes
	case len(segment) == 0:
		return nil
	}
	last := segment[len(segment)-1]
	return &trailingFillAttributes{fg: last.fgColor, bg: last.bgColor}
}

// onlyLines is what the last OverwriteOnlyLines wrote: lines from to to of count.
type onlyLines struct{ count, from, to int }

// OverwriteOnlyLines is OverwriteLinesAndClearEverythingElse for a view that is always written with it, and
// drawn as often as keys are typed. It touches only the lines it wrote before and the ones it writes now, so
// it takes no longer for a long content. The other lines have no wrapping (see LineWrapping).
func (v *View) OverwriteOnlyLines(lineCount int, y int, content string) {
	v.writeMutex.Lock()
	defer v.writeMutex.Unlock()

	last := v.onlyLines
	if last.count == 0 || last.count != len(v.buf.lines) || last.count != len(v.viewLines) {
		v.buf.lines, v.viewLines, last = nil, nil, onlyLines{}
	}
	for i := last.from; i < last.to; i++ {
		v.buf.lines[i] = lineType{}
		v.viewLines[i] = viewLine{linesY: i}
	}
	if missing := lineCount - len(v.buf.lines); missing > 0 {
		v.buf.lines = append(v.buf.lines, make([]lineType, missing)...)
	}
	v.setContentLineCount(lineCount)

	viewLines := v.viewLines
	v.overwriteLines(y, content)
	v.onlyLines = onlyLines{count: len(v.buf.lines), from: y, to: v.buf.wy + 1}
	v.searcher.positionsStale = true
	if v.Wrap {
		return
	}

	v.viewLines = viewLines
	if n := len(v.buf.lines); n < len(v.viewLines) {
		v.viewLines = v.viewLines[:n]
	}
	v.viewLines = slices.Grow(v.viewLines, len(v.buf.lines)-len(v.viewLines))
	for i := len(v.viewLines); i < len(v.buf.lines); i++ {
		v.viewLines = append(v.viewLines, viewLine{linesY: i})
	}
	for i := v.onlyLines.from; i < v.onlyLines.to; i++ {
		line := &v.buf.lines[i]
		line.wrappedCells, line.wrappedColumns, line.wrappedStarts = [][]cell{line.cells}, 0, nil
		v.viewLines[i] = viewLine{linesY: i, line: line.cells, trailingFillAttributes: line.trailingFillAttributes}
	}
	v.firstDirtyLine = len(v.buf.lines)
	v.tainted = false
}

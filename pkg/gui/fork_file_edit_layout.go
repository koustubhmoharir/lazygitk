package gui

import (
	"sort"
	"strconv"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the layout of the built-in view while a working file is edited. It lays the rows out as the read
// views do, with the whole file and no folding, but every line is wrapped to the width of its column, so
// that the cursor is always on the screen without scrolling sideways. The screen lines of the rows are
// counted, and kept as cumulative starts, so that the row on a screen line, and the screen line of a row,
// are found by a search. The layout answers the questions the editor asks of the screen: where a cursor
// position is drawn, which position a click lands on, and where a move up or down goes. The drawing of
// the screen lines is in fork_file_edit_frame.go.

// editSide is one side of the comparison, as the editor lays it out.
type editSide struct {
	// lines are the side's lines, not counting the empty line after its last line break.
	lines []filediff.Line
	// virtual is set when the side is editable and its text ends with a line break, or is empty, so
	// that the cursor can go to the empty line after the last line. That line has a row of its own,
	// which the read views do not show: it is the place a last line break leaves the cursor.
	virtual   bool
	highlight *editHighlight
}

// editLayoutInput is what a layout is made from: the two sides, how they are matched, and the screen.
type editLayoutInput struct {
	sides      [2]editSide
	matcher    filediff.Matcher
	layout     config.DiffLayout
	width      int
	tabWidth   int
	active     filediff.Side
	notes      diffNotes
	appearance fileHighlightAppearance
}

// editGeometry is where a side's text sits on the screen: its column's x, the width of the line numbers
// before the text, the width of the text, and the digits of the largest line number.
type editGeometry struct {
	x, prefix, textWidth int
	numWidth             int
}

// editLayout is the laid-out rows of a comparison, for one version of the text.
type editLayout struct {
	sides      [2]editSide
	styles     [2]fileSide
	sideBySide bool
	width      int
	tabWidth   int
	active     filediff.Side
	geometry   [2]editGeometry
	drawer     *inlineDiff
	// selectedBg is the background of selected text.
	selectedBg            string
	blockFirst, blockLast int
	showBlock             bool
	rows                  []filediff.Row
	blocks                []filediff.Block
	// starts[r] is the first screen line of row r, and starts[len(rows)] is the number of screen lines.
	starts []int
	// The arrays below are per side, and per line of the side including its virtual line. notes is the
	// note shown after each line's text, pairs the line each line is paired with (or -1), counts the
	// screen lines each line takes, and rowOf the row that shows each line (or -1).
	notes  [2][]string
	pairs  [2][]int
	counts [2][]int
	rowOf  [2][]int
}

// newEditLayout lays out the rows of the two sides. The blocks that differ are found by the matcher, from
// the lines of the sides, so that the rows are the read views' rows for the same text.
func newEditLayout(in editLayoutInput) *editLayout {
	width := max(in.width, 1)
	l := &editLayout{
		sides:      in.sides,
		sideBySide: types.SideBySideFor(in.layout, width),
		width:      width,
		tabWidth:   max(in.tabWidth, 1),
		active:     in.active,
	}
	for s := range l.sides {
		l.styles[s] = fileSide{style: l.sides[s].highlight.style}
	}
	oldLines, newLines := in.sides[filediff.SideOld].lines, in.sides[filediff.SideNew].lines
	blocks := in.matcher.Match(oldLines, newLines)
	l.blocks = blocks
	l.rows = filediff.BuildRows(blocks, len(oldLines), len(newLines), filediff.RowOptions{
		SideBySide: l.sideBySide,
		Context:    filediff.WholeFile,
	})
	if l.sides[filediff.SideOld].virtual || l.sides[filediff.SideNew].virtual {
		l.rows = append(l.rows, l.virtualRow())
	}
	l.indexLines(blocks, in.notes)
	l.setGeometry()
	l.drawer = newEditDrawer(in.appearance, l.geometry, l.columnWidth())
	l.selectedBg = selectionBackground(in.appearance)
	l.countLines()
	l.starts = make([]int, len(l.rows)+1)
	for r := range l.rows {
		l.starts[r+1] = l.starts[r] + l.rowHeight(r)
	}
	return l
}

// virtualRow returns the row of the empty lines after the last line breaks of the editable sides. The
// row is a context row when both sides have such a line, and a row that has no line on the other side
// otherwise, which the other side draws as a hatch.
func (l *editLayout) virtualRow() filediff.Row {
	row := filediff.Row{Kind: filediff.RowContext, Old: -1, New: -1}
	if l.sides[filediff.SideOld].virtual {
		row.Old = len(l.sides[filediff.SideOld].lines)
	}
	if l.sides[filediff.SideNew].virtual {
		row.New = len(l.sides[filediff.SideNew].lines)
	}
	return row
}

// indexLines fills in the per-line arrays from the blocks and the rows: which line is paired with which,
// the row each line is on, and the notes that the diff shows at the end of a line.
func (l *editLayout) indexLines(blocks []filediff.Block, notes diffNotes) {
	for s := range l.sides {
		n := len(l.sides[s].lines)
		l.notes[s] = make([]string, n)
		l.pairs[s] = filledInts(n, -1)
		l.rowOf[s] = filledInts(n+1, -1)
		if n > 0 && l.sides[s].lines[n-1].Ending == "" {
			l.notes[s][n-1] = notes.noFinalNewline
		}
	}
	for r, row := range l.rows {
		if row.Old >= 0 {
			l.rowOf[filediff.SideOld][row.Old] = r
		}
		if row.New >= 0 {
			l.rowOf[filediff.SideNew][row.New] = r
		}
	}
	oldLines, newLines := l.sides[filediff.SideOld].lines, l.sides[filediff.SideNew].lines
	forEachPair(blocks, func(o, n int) {
		l.pairs[filediff.SideOld][o], l.pairs[filediff.SideNew][n] = n, o
		if oldLines[o].Text == newLines[n].Text && oldLines[o].Ending != newLines[n].Ending {
			l.notes[filediff.SideOld][o] = endingNote(oldLines[o].Ending, l.notes[filediff.SideOld][o], notes)
			l.notes[filediff.SideNew][n] = endingNote(newLines[n].Ending, l.notes[filediff.SideNew][n], notes)
		}
	})
}

// filledInts returns n ints, all set to v.
func filledInts(n, v int) []int {
	ints := make([]int, n)
	for i := range ints {
		ints[i] = v
	}
	return ints
}

// setGeometry places the sides' text. Side by side, each side is a column of the pane, with its own line
// numbers. Inline, both sides share one column, and the line numbers of both come before the text.
func (l *editLayout) setGeometry() {
	for s := range l.sides {
		l.geometry[s].numWidth = numberWidth(l.sides[s].numberCount())
	}
	if l.sideBySide {
		columnWidth := types.ColumnWidthOf(l.width)
		for s := range l.geometry {
			g := &l.geometry[s]
			g.x = s * (columnWidth + types.ColumnSeparatorWidth)
			if numbersFit(columnWidth, g.numWidth) {
				g.prefix = g.numWidth + 1
			}
			g.textWidth = columnWidth - g.prefix
		}
		return
	}
	// The inline prefix is the two line-number columns, a space, the marker and a space.
	prefix := l.geometry[0].numWidth + 1 + l.geometry[1].numWidth + 3
	for s := range l.geometry {
		l.geometry[s].x = 0
		l.geometry[s].prefix = prefix
		l.geometry[s].textWidth = max(l.width-prefix, 1)
	}
}

// numberCount returns the largest line number that the side shows: its line count, plus one for its
// virtual line.
func (s editSide) numberCount() int {
	if s.virtual {
		return len(s.lines) + 1
	}
	return len(s.lines)
}

// numberWidth returns the digits of the largest line number, at least one.
func numberWidth(largest int) int {
	return len(strconv.Itoa(max(largest, 1)))
}

// countLines counts the screen lines of every line of both sides, for the columns they are drawn in.
func (l *editLayout) countLines() {
	for s := range l.sides {
		n := len(l.sides[s].lines)
		l.counts[s] = make([]int, n+1)
		for i := range n + 1 {
			l.counts[s][i] = l.sourceOf(filediff.Side(s), i).screenLineCount(l.geometry[s].textWidth)
		}
	}
}

// sourceOf returns the line at index i of a side as the editor draws it. The virtual line, at the index
// after the last line, has no text.
func (l *editLayout) sourceOf(s filediff.Side, i int) lineSource {
	lines := l.sides[s].lines
	if i >= len(lines) {
		return lineSource{tabWidth: l.tabWidth}
	}
	return lineSource{text: lines[i].Text, note: l.notes[s][i], tabWidth: l.tabWidth}
}

// rowHeight returns the number of screen lines of a row: the taller of its two columns side by side, or
// the line of the row inline.
func (l *editLayout) rowHeight(r int) int {
	row := l.rows[r]
	if !l.sideBySide {
		s, i := inlineSide(row)
		return l.counts[s][i]
	}
	height := 1
	if row.Old >= 0 {
		height = max(height, l.counts[filediff.SideOld][row.Old])
	}
	if row.New >= 0 {
		height = max(height, l.counts[filediff.SideNew][row.New])
	}
	return height
}

// inlineSide returns the side and line index that an inline row shows: the new side's line when there is
// one, and the old side's for a removed line.
func inlineSide(row filediff.Row) (filediff.Side, int) {
	if row.New >= 0 {
		return filediff.SideNew, row.New
	}
	return filediff.SideOld, row.Old
}

// lineOfSide returns the index of the line of a side that the row shows, or -1 when the row has none on
// that side.
func lineOfSide(row filediff.Row, s filediff.Side) int {
	if s == filediff.SideOld {
		return row.Old
	}
	return row.New
}

// height returns the number of screen lines of the layout.
func (l *editLayout) height() int {
	return l.starts[len(l.starts)-1]
}

// rowAt returns the row that holds a screen line. It is len(rows) for a line past the end.
func (l *editLayout) rowAt(line int) int {
	return sort.Search(len(l.rows), func(r int) bool {
		return l.starts[r+1] > line
	})
}

// nearestRowWith returns the row nearest to row r that shows a line of the side, or -1 when no row does.
// Side by side, the nearest row below is taken, or above when none is below: the line a click on a
// row without the side's line lands on. Inline, the nearest row either way is taken, with a tie going to
// the row below, so that a click on a removed line finds the nearest line of the side being edited.
func (l *editLayout) nearestRowWith(r int, s filediff.Side) int {
	has := func(i int) bool {
		return i >= 0 && i < len(l.rows) && lineOfSide(l.rows[i], s) >= 0
	}
	if has(r) {
		return r
	}
	if l.sideBySide {
		for i := r + 1; i < len(l.rows); i++ {
			if has(i) {
				return i
			}
		}
		for i := r - 1; i >= 0; i-- {
			if has(i) {
				return i
			}
		}
		return -1
	}
	for d := 1; r-d >= 0 || r+d < len(l.rows); d++ {
		if has(r + d) {
			return r + d
		}
		if has(r - d) {
			return r - d
		}
	}
	return -1
}

// caretAt returns the screen line and the column in the pane where the cursor at a position of the active
// side is drawn. ok is false when the position is not a line of the layout.
func (l *editLayout) caretAt(p filediff.Position) (line int, x int, ok bool) {
	s := l.active
	if p.Line < 0 || p.Line >= len(l.rowOf[s]) || l.rowOf[s][p.Line] < 0 {
		return 0, 0, false
	}
	k, cx, found := l.cellOf(s, p.Line, p.Offset)
	if !found {
		return 0, 0, false
	}
	g := l.geometry[s]
	return l.starts[l.rowOf[s][p.Line]] + k, g.x + g.prefix + cx, true
}

// cellOf returns the screen line of a line where the cell that starts at the offset is drawn, counted from
// the line's first screen line, and its column in the text. The first cell at the offset is taken, so a
// position at a tab is at its first space, and a position at the end of the text is before its note.
func (l *editLayout) cellOf(s filediff.Side, i int, offset int) (k, x int, found bool) {
	walkedAll := l.sourceOf(s, i).eachScreenCell(l.geometry[s].textWidth, func(kk, xx int, c editCell) bool {
		if c.offset != offset {
			return true
		}
		k, x = kk, xx
		return false
	})
	// The walk stops only when the callback does, and the callback stops at the cell it is looking for.
	return k, x, !walkedAll
}

// positionAt returns the side and the position that a click at a screen line and a pane column lands on.
// A column past the end of a line gives the end of its screen line: the position at the wrap point, or
// the end of the line on its last screen line. A row without a line of the clicked side gives the nearest
// line of that side (see nearestRowWith) at the same column. Inline, a click lands on the side being edited.
// ok is false for the bar between the columns, and for a layout with no lines.
func (l *editLayout) positionAt(line int, x int) (filediff.Side, filediff.Position, bool) {
	if l.height() == 0 {
		return 0, filediff.Position{}, false
	}
	line = min(max(line, 0), l.height()-1)
	s := l.active
	if l.sideBySide {
		side, ok := types.SideAtColumn(x, l.width)
		if !ok {
			return 0, filediff.Position{}, false
		}
		s = side
	}
	r := l.rowAt(line)
	nearest := l.nearestRowWith(r, s)
	if nearest < 0 {
		return 0, filediff.Position{}, false
	}
	k := 0
	if nearest == r {
		k = line - l.starts[r]
	}
	i := lineOfSide(l.rows[nearest], s)
	k = min(k, l.counts[s][i]-1)
	g := l.geometry[s]
	offset := l.offsetAt(s, i, k, max(x-g.x-g.prefix, 0))
	return s, filediff.Position{Line: i, Offset: offset}, true
}

// offsetAt returns the offset of the position at column rel of screen line k of a line. A column past the
// cells of the screen line is the cell that starts the next screen line, which is the wrap point, or the
// end of the line on its last screen line.
func (l *editLayout) offsetAt(s filediff.Side, i int, k int, rel int) int {
	offset, lastOffset := 0, 0
	l.sourceOf(s, i).eachScreenCell(l.geometry[s].textWidth, func(kk, x int, c editCell) bool {
		switch {
		case kk < k:
			return true
		case kk > k:
			offset = c.offset
			return false
		case rel < x+c.width:
			offset = c.offset
			return false
		}
		lastOffset = c.offset
		offset = lastOffset
		return true
	})
	return offset
}

// moveScreen returns the position that a move of count screen lines takes the caret to, from the caret's
// position p on the active side. A screen line counts only if it shows the active side's text: rows of the
// other side are skipped, and so are the lines of a row below the end of its own side's text. The column is
// wantX, a column in the pane that the caller keeps from move to move. ok is false when the caret cannot
// move that way.
func (l *editLayout) moveScreen(p filediff.Position, wantX int, count int) (filediff.Position, bool) {
	line, _, ok := l.caretAt(p)
	if !ok {
		return p, false
	}
	step := 1
	if count < 0 {
		step = -1
	}
	target, moved := line, false
	for range abs(count) {
		next, found := l.nextShowingLine(target, step)
		if !found {
			break
		}
		target, moved = next, true
	}
	if !moved {
		return p, false
	}
	s := l.active
	r := l.rowAt(target)
	i := lineOfSide(l.rows[r], s)
	g := l.geometry[s]
	offset := l.offsetAt(s, i, target-l.starts[r], max(wantX-g.x-g.prefix, 0))
	return filediff.Position{Line: i, Offset: offset}, true
}

// nextShowingLine returns the nearest screen line from line in the direction of step that shows the active
// side's text, and false when there is none.
func (l *editLayout) nextShowingLine(line int, step int) (int, bool) {
	s := l.active
	for t := line + step; t >= 0 && t < l.height(); t += step {
		r := l.rowAt(t)
		i := lineOfSide(l.rows[r], s)
		if i >= 0 && t-l.starts[r] < l.counts[s][i] {
			return t, true
		}
	}
	return 0, false
}

// abs returns the absolute value of n.
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Entries of the 256-colour palette nearest to the palette's Surface2: 240 is #585858 for Mocha's
// #585b70, and 249 is #b2b2b2 for Latte's #acb0be.
const (
	selectionEntryDark256  = 240
	selectionEntryLight256 = 249
)

// selectionBackground returns the escape sequence for the background of selected text.
func selectionBackground(appearance fileHighlightAppearance) string {
	if appearance.trueColor {
		return trueColourBackground(config.ForkPaletteSelection(appearance.lightBackground))
	}
	if appearance.lightBackground {
		return indexedBackground(selectionEntryLight256)
	}
	return indexedBackground(selectionEntryDark256)
}

// columnWidth returns the width of each column side by side, and 0 inline, where there are no columns.
func (l *editLayout) columnWidth() int {
	if !l.sideBySide {
		return 0
	}
	return types.ColumnWidthOf(l.width)
}

// newEditDrawer returns the drawing of the editor's rows: the colours and the widths of the line numbers
// that the read views use, so that the editor's rows look the same.
func newEditDrawer(appearance fileHighlightAppearance, geometry [2]editGeometry, columnWidth int) *inlineDiff {
	return &inlineDiff{
		formatter:    forkFileHighlightFormatter(appearance.trueColor),
		subduedStyle: forkLineNumberStyle(appearance.lightBackground),
		faintStyle:   forkFaintStyle(appearance.lightBackground),
		bgs:          forkDiffBackgrounds(appearance),
		oldWidth:     geometry[filediff.SideOld].numWidth,
		newWidth:     geometry[filediff.SideNew].numWidth,
		columnWidth:  columnWidth,
		escapes:      newEscapeMemo(),
	}
}

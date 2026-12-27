package gui

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

// escapeMemo formats tokens from the escapes that a style writes for each token type, for one goroutine's
// drawing. A frame, or the rows of a diff, format the same few types again and again, and chroma looks up every colour in its palette on each call, which is most
// of the cost of drawing a frame. The escapes are taken from a probe token, so the text is the formatter's own,
// and a token whose type has none is written as it is.
type escapeMemo struct {
	escapes map[escapeKey]escapePair
}

// escapeKey is a style and a token type, which is what the escapes depend on.
type escapeKey struct {
	style *chroma.Style
	typ   chroma.TokenType
}

// escapePair is the text the formatter writes before and after a token's text. ok is false when the probe
// could not be formatted in that way, and the token is formatted directly.
type escapePair struct {
	open, close string
	ok          bool
}

// newEscapeMemo returns an empty memo.
func newEscapeMemo() *escapeMemo {
	return &escapeMemo{escapes: make(map[escapeKey]escapePair)}
}

// format returns the token formatted in style, with the escapes that the memo has for its type.
func (m *escapeMemo) format(formatter chroma.Formatter, style *chroma.Style, token chroma.Token) string {
	key := escapeKey{style: style, typ: token.Type}
	pair, ok := m.escapes[key]
	if !ok {
		pair = probeEscapes(formatter, style, token.Type)
		m.escapes[key] = pair
	}
	if !pair.ok {
		return formatToken(formatter, style, chroma.Token{Type: token.Type, Value: token.Value})
	}
	return pair.open + token.Value + pair.close
}

// probeEscapes returns the escapes that the formatter writes around a token of the type, found by formatting
// a probe that holds no newline and no escape of its own.
func probeEscapes(formatter chroma.Formatter, style *chroma.Style, typ chroma.TokenType) escapePair {
	const probe = "\x00"
	open, close, found := strings.Cut(formatToken(formatter, style, chroma.Token{Type: typ, Value: probe}), probe)
	return escapePair{open: open, close: close, ok: found}
}

// Fork: the frame of the built-in view while a working file is edited: the screen lines that the view
// shows, from a top screen line. The rows are drawn as the read views draw them, with the same colours,
// line numbers, tints, changed words and hatching (see fork_file_diff_render.go and
// fork_file_diff_side_by_side.go), and the selection is drawn over them on the active side. A frame
// draws only the screen lines it shows, so its cost does not depend on the length of the file.

// frame returns n screen lines of the layout from the top screen line, each drawn as the view shows it.
// The caret's selection is drawn on the active side's text.
func (l *editLayout) frame(top, n int, caret filediff.Caret) []string {
	var lines []string
	top = max(top, 0)
	for r := l.rowAt(top); r < len(l.rows) && len(lines) < n; r++ {
		from := max(top-l.starts[r], 0)
		to := min(l.starts[r+1]-l.starts[r], from+n-len(lines))
		lines = append(lines, l.drawRow(r, from, to, caret)...)
	}
	return lines
}

// drawRow returns the screen lines from..to of a row, counted from the row's first screen line.
func (l *editLayout) drawRow(r, from, to int, caret filediff.Caret) []string {
	row := l.rows[r]
	if l.sideBySide {
		return l.drawSideBySideRow(row, from, to, caret)
	}
	return l.drawInlineRow(row, from, to, caret)
}

// drawSideBySideRow returns the screen lines of a row in its two columns, with the bar between them. A side
// with no line on the row is hatched, and a side whose line is shorter than the row is blank below it.
func (l *editLayout) drawSideBySideRow(row filediff.Row, from, to int, caret filediff.Caret) []string {
	d := l.drawer
	left := l.screenRuns(filediff.SideOld, row.Old, from, to, caret)
	right := l.screenRuns(filediff.SideNew, row.New, from, to, caret)
	lines := make([]string, to-from)
	for i := range lines {
		first := from+i == 0
		lines[i] = l.columnText(filediff.SideOld, row, left, i, first) +
			d.subdued(columnBar) +
			l.columnText(filediff.SideNew, row, right, i, first) +
			resetStyle
	}
	return lines
}

// columnText returns one screen line of a side's column: the line's number on its first screen line, its
// runs, and the padding to the column's width. A side with no line on the row is a hatch on every screen
// line, and a line that is shorter than its row is blank in the column's background.
func (l *editLayout) columnText(s filediff.Side, row filediff.Row, runs [][]run, i int, first bool) string {
	idx := lineOfSide(row, s)
	c := l.column(s, row, idx)
	switch {
	case idx < 0:
		return l.drawer.hatchedColumn()
	case runs[i] == nil:
		return l.drawer.blankColumn(c.bg)
	}
	g := l.geometry[s]
	return l.drawer.columnLine(c, first, g.prefix, runs[i], g.textWidth)
}

// column describes a side's part of a row: a changed row's line is tinted as its change, and the numbers of
// the side being edited are drawn in the text colour.
func (l *editLayout) column(s filediff.Side, row filediff.Row, idx int) column {
	c := column{
		side:          &l.styles[s],
		index:         idx,
		numWidth:      l.geometry[s].numWidth,
		activeNumbers: s == l.active,
		selectedBg:    l.selectedBg,
	}
	if row.Kind != filediff.RowChange || idx < 0 {
		return c
	}
	if s == filediff.SideOld {
		c.bg, c.wordBg = l.drawer.bgs.removed, l.drawer.bgs.removedWord
	} else {
		c.bg, c.wordBg = l.drawer.bgs.added, l.drawer.bgs.addedWord
	}
	return c
}

// drawInlineRow returns the screen lines of an inline row. The first screen line has the line numbers and
// the marker of the change; the lines the text wraps onto are indented past them.
func (l *editLayout) drawInlineRow(row filediff.Row, from, to int, caret filediff.Caret) []string {
	d := l.drawer
	s, idx := inlineSide(row)
	runs := l.screenRuns(s, idx, from, to, caret)
	c := l.column(s, row, idx)
	g := l.geometry[s]
	oldNumber, newNumber := 0, 0
	if row.Old >= 0 {
		oldNumber = row.Old + 1
	}
	if row.New >= 0 {
		newNumber = row.New + 1
	}
	lines := make([]string, to-from)
	for i := range lines {
		var b strings.Builder
		if from+i == 0 {
			paint(&b, c.bg, d.subdued(d.numbers(oldNumber, newNumber))+" "+inlineMarker(row)+" ")
		} else {
			paint(&b, c.bg, strings.Repeat(" ", g.prefix))
		}
		d.paintRuns(&b, c, runs[i], g.textWidth)
		b.WriteString(resetStyle)
		lines[i] = b.String()
	}
	return lines
}

// inlineMarker returns the marker of an inline row: "-" for a removed line, "+" for an added one, and a
// space for a line that is the same on both sides.
func inlineMarker(row filediff.Row) string {
	switch {
	case row.Kind != filediff.RowChange:
		return " "
	case row.New < 0:
		return "-"
	case row.Old < 0:
		return "+"
	}
	return " "
}

// screenRuns returns the runs of the screen lines from..to of a side's line, counted from the line's first
// screen line. A screen line the line does not reach is nil. The line's text is highlighted from its tokens,
// its changed words are the ones paired with the other side's line, and the selection is drawn on the
// active side only.
func (l *editLayout) screenRuns(s filediff.Side, idx int, from, to int, caret filediff.Caret) [][]run {
	runs := make([][]run, to-from)
	if idx < 0 {
		return runs
	}
	src := l.sourceOf(s, idx)
	shown := showControlCharacters(src.text)
	tokens := l.sides[s].highlight.tokensOf(idx, shown, l.endingOf(s, idx))
	emphasis := l.emphasisOf(s, idx, shown)
	cursor := tokenCursor{tokens: tokens}
	start, end, selected := caret.Range()
	selected = selected && s == l.active
	if l.showBlock && s != l.active && idx < len(l.rowOf[s]) {
		r := l.rowOf[s][idx]
		if r >= l.blockFirst && r <= l.blockLast && lineOfSide(l.rows[r], l.active) < 0 {
			start = filediff.Position{Line: idx}
			end = filediff.Position{Line: idx + 1}
			selected = true
		}
	}
	src.eachScreenCell(l.geometry[s].textWidth, func(k, _ int, c editCell) bool {
		if k >= to {
			return false
		}
		if k >= from {
			// A screen line with no run of its own, such as an empty line's, is still a line: it is
			// not nil, so that its number is drawn.
			if runs[k-from] == nil {
				runs[k-from] = []run{}
			}
			if r, drawn := l.runOf(idx, c, &cursor, emphasis, selected, start, end); drawn {
				runs[k-from] = appendRun(runs[k-from], r)
			}
		}
		return true
	})
	return runs
}

// runOf returns the run that draws a cell, and whether it draws anything. A text cell takes its token's colour
// and its emphasis from its shown offset; the note is drawn subdued. The break is drawn only when it is
// selected: otherwise the line's padding stands for it, as in the read views, which have no break. A selected
// cell is one whose position lies in the selection, which the note never does.
func (l *editLayout) runOf(idx int, c editCell, cursor *tokenCursor, emphasis []bool, selected bool, start, end filediff.Position) (run, bool) {
	r := run{token: chroma.Token{Type: chroma.Text, Value: c.text}}
	switch c.kind {
	case cellText:
		r.token.Type = cursor.typeAt(c.shown)
		r.emph = c.shown < len(emphasis) && emphasis[c.shown]
	case cellNote:
		r.token.Type = chroma.LineNumbers
		r.subdued = true
	case cellBreak:
	}
	if selected && c.kind != cellNote {
		p := filediff.Position{Line: idx, Offset: c.offset}
		r.selected = !lessPosition(p, start) && lessPosition(p, end)
	}
	if c.kind == cellBreak && !r.selected {
		return r, false
	}
	return r, true
}

// endingOf returns the line ending of a line, which is "" for the virtual line.
func (l *editLayout) endingOf(s filediff.Side, idx int) string {
	if idx >= len(l.sides[s].lines) {
		return ""
	}
	return l.sides[s].lines[idx].Ending
}

// emphasisOf returns a flag for each byte of a line's shown text that lies in a changed word, which is the
// word-level change of the line paired with the other side's line. A line with no pair has none.
func (l *editLayout) emphasisOf(s filediff.Side, idx int, shown string) []bool {
	if idx >= len(l.pairs[s]) || l.pairs[s][idx] < 0 {
		return nil
	}
	other := filediff.SideNew
	if s == filediff.SideNew {
		other = filediff.SideOld
	}
	ownShown := shown
	otherShown := showControlCharacters(l.sourceOf(other, l.pairs[s][idx]).text)
	var spans []filediff.Span
	if s == filediff.SideOld {
		spans, _ = filediff.ChangedSpans(ownShown, otherShown)
	} else {
		_, spans = filediff.ChangedSpans(otherShown, ownShown)
	}
	return emphasised(spans, len(shown))
}

// tokenCursor reads the token type at the shown offsets of a line in ascending order, so that each token is
// passed once.
type tokenCursor struct {
	tokens []chroma.Token
	index  int
	// start is the shown offset of the token at index.
	start int
}

// typeAt returns the type of the token that holds the shown offset. Offsets are asked for in ascending order.
// An offset past the tokens is plain text.
func (c *tokenCursor) typeAt(offset int) chroma.TokenType {
	for c.index < len(c.tokens) && offset >= c.start+len(c.tokens[c.index].Value) {
		c.start += len(c.tokens[c.index].Value)
		c.index++
	}
	if c.index < len(c.tokens) {
		return c.tokens[c.index].Type
	}
	return chroma.Text
}

// lessPosition reports whether a comes before b in the document.
func lessPosition(a, b filediff.Position) bool {
	return a.Line < b.Line || (a.Line == b.Line && a.Offset < b.Offset)
}

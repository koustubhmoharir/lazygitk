package filediff

import (
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// Position is a place in a document's text: a line, and a byte offset into the line's Text. The
// offset is always on the boundary of a grapheme cluster, so that the cursor never lands inside a
// character. The offset after the last byte of a line is len(Text).
type Position struct {
	Line   int
	Offset int
}

// precedes reports whether p comes before q in the document.
func (p Position) precedes(q Position) bool {
	return p.Line < q.Line || (p.Line == q.Line && p.Offset < q.Offset)
}

// Caret is where the cursor is, and the other end of the selection when there is one. The text
// between the cursor and the anchor is selected, in either direction.
type Caret struct {
	Cursor    Position
	Anchor    Position
	HasAnchor bool
}

// Range returns the selected text's start and end, in document order, and whether anything is
// selected. An anchor at the cursor selects nothing.
func (c Caret) Range() (start Position, end Position, selected bool) {
	if !c.HasAnchor || c.Anchor == c.Cursor {
		return c.Cursor, c.Cursor, false
	}
	if c.Anchor.precedes(c.Cursor) {
		return c.Anchor, c.Cursor, true
	}
	return c.Cursor, c.Anchor, true
}

// LineCount returns the number of lines the cursor can be on. A document whose last line ends in a
// line break has one more line after it, empty, which is where the cursor goes after that break.
// A document with no lines has one empty line.
func LineCount(lines []Line) int {
	if len(lines) == 0 || lines[len(lines)-1].Ending != "" {
		return len(lines) + 1
	}
	return len(lines)
}

// lineAt returns the line at index i, where the index LineCount-1 may be the empty line after the
// last line break, which is not stored.
func lineAt(lines []Line, i int) Line {
	if i < len(lines) {
		return lines[i]
	}
	return Line{}
}

// ClampPosition returns the nearest valid position to p in the lines: the line is brought into the
// document, and the offset is brought into its line and back onto the start of the character that
// it falls in.
func ClampPosition(lines []Line, p Position) Position {
	p.Line = min(max(p.Line, 0), LineCount(lines)-1)
	p.Offset = snapBack(lineAt(lines, p.Line).Text, max(p.Offset, 0))
	return p
}

// ClusterEnd returns the offset just after the grapheme cluster that starts at off, which must be
// inside the text. Each byte that is not valid UTF-8 is a cluster of its own, even where uniseg
// would join it to the character before or after it.
//
// An ASCII byte followed by another is a cluster of its own, except in "\r\n". It is the common case, so
// uniseg is not asked. An ASCII byte followed by anything else may have a combining mark after it.
func ClusterEnd(text string, off int) int {
	if text[off] < utf8.RuneSelf && text[off] != '\r' && (off+1 == len(text) || text[off+1] < utf8.RuneSelf) {
		return off + 1
	}
	rest := text[off:]
	r, size := utf8.DecodeRuneInString(rest)
	if r == utf8.RuneError && size == 1 {
		return off + 1
	}
	cluster, _, _, _ := uniseg.FirstGraphemeClusterInString(rest, -1)
	end := off + len(cluster)
	for i := off + size; i < end; {
		r, n := utf8.DecodeRuneInString(text[i:end])
		if r == utf8.RuneError && n == 1 {
			return i
		}
		i += n
	}
	return end
}

// clusterAround returns the bounds of the grapheme cluster that holds the byte at off, which must
// be inside the text.
func clusterAround(text string, off int) (start int, end int) {
	for {
		end = ClusterEnd(text, start)
		if end > off {
			return start, end
		}
		start = end
	}
}

// snapBack returns the boundary at or before off: off itself when it is on one, and otherwise the
// start of the character it falls in.
func snapBack(text string, off int) int {
	if off >= len(text) {
		return len(text)
	}
	start, _ := clusterAround(text, off)
	return start
}

// snapForward returns the boundary at or after off: off itself when it is on one, and otherwise
// the end of the character it falls in. It is used where an edit may have joined the text around
// the cursor into one character, so that the cursor goes past it.
func snapForward(text string, off int) int {
	if off >= len(text) {
		return len(text)
	}
	start, end := clusterAround(text, off)
	if start == off {
		return off
	}
	return end
}

// columnAt returns the display column where the byte at off starts, when the text is drawn with
// tabs expanded to the tab width. Wide characters take two columns.
func columnAt(text string, off int, tabWidth int) int {
	column := 0
	for start := 0; start < off; {
		end := ClusterEnd(text, start)
		column += clusterColumns(text[start:end], column, tabWidth)
		start = end
	}
	return column
}

// offsetAtColumn returns the boundary that a cursor at the display column goes to: the furthest
// boundary whose column is not after it. A column past the end of the text gives its end.
func offsetAtColumn(text string, column int, tabWidth int) int {
	start, at := 0, 0
	best := 0
	for start < len(text) && at <= column {
		best = start
		end := ClusterEnd(text, start)
		at += clusterColumns(text[start:end], at, tabWidth)
		start = end
	}
	if at <= column {
		return len(text)
	}
	return best
}

// clusterColumns returns how many columns a cluster takes when it starts at the given column. A tab
// goes to the next tab stop, and other clusters take their width, which is zero for a combining
// mark and two for a wide character.
func clusterColumns(cluster string, column int, tabWidth int) int {
	if cluster == "\t" {
		return tabWidth - column%tabWidth
	}
	return uniseg.StringWidth(cluster)
}

// cellBefore returns the cell before p, and the position before it. A cell is a grapheme cluster
// of the line, or "\n" for the line break that ends the previous line. ok is false at the start of
// the document.
func cellBefore(lines []Line, p Position) (before Position, cell string, ok bool) {
	if p.Offset > 0 {
		text := lineAt(lines, p.Line).Text
		start, _ := clusterAround(text, p.Offset-1)
		return Position{Line: p.Line, Offset: start}, text[start:p.Offset], true
	}
	if p.Line == 0 {
		return p, "", false
	}
	return Position{Line: p.Line - 1, Offset: len(lines[p.Line-1].Text)}, "\n", true
}

// cellAfter returns the cell after p, and the position after it. ok is false at the end of the
// document.
func cellAfter(lines []Line, p Position) (after Position, cell string, ok bool) {
	line := lineAt(lines, p.Line)
	if p.Offset < len(line.Text) {
		end := ClusterEnd(line.Text, p.Offset)
		return Position{Line: p.Line, Offset: end}, line.Text[p.Offset:end], true
	}
	if line.Ending == "" {
		return p, "", false
	}
	return Position{Line: p.Line + 1}, "\n", true
}

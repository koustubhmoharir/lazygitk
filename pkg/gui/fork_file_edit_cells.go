package gui

import (
	"unicode"
	"unicode/utf8"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/rivo/uniseg"
)

// Fork: the editor draws a line as cells. A cell is a character of the line, or one column of a tab's
// spaces, or one character of the note that a line shows after its text, or the line break that ends
// the line. Every cell has a width in columns, and a cursor position is the byte offset that a cell
// starts at, so that a screen place and a position are found from the same cells. The read views draw
// lines as runs of text, which do not need those positions (fork_file_diff_wrap.go).

// cellKind says what a cell is.
type cellKind int

const (
	// cellText is a character of the line's text, or a column of a tab.
	cellText cellKind = iota
	// cellNote is a character of the note shown after the text. It has no place for the cursor of
	// its own, since the cursor at the end of the text goes before it.
	cellNote
	// cellBreak is the line break that ends the line, or the end of the text in a last line with no
	// line break. A selection that goes past the line selects it as one cell.
	cellBreak
)

// editCell is one cell of a line, as the editor draws it.
type editCell struct {
	kind cellKind
	// text is what is drawn: the character in caret notation (see showControlCharacters), or a space
	// for a column of a tab, or the ellipsis for a character wider than its column.
	text string
	// width is the columns the cell takes: at least one, and no more than the column it is drawn in.
	width int
	// offset is the byte offset in the line's text that the cell starts at. The cursor is at this
	// offset when it is on the cell. The note and the break are at the end of the text.
	offset int
	// shown is the byte offset in the line's shown text (see showControlCharacters) that the cell's text starts at,
	// which is where its token is. It is -1 for a cell with no text of its own, such as the break.
	shown int
}

// lineSource is a line as the editor draws it: its text, the note shown after the text, and the width
// of a tab. A note is "" for none.
type lineSource struct {
	text     string
	note     string
	tabWidth int
}

// ellipsisCell is drawn for a character too wide for its column (see the read views' wrapRuns).
const ellipsisCell = "…"

// walkCells calls fn with each cell of the line in order: the text, then the note, then the break.
// It stops when fn returns false.
func (src lineSource) walkCells(fn func(editCell) bool) {
	src.walkCellsFrom(cellPlace{}, fn)
}

// cellPlace is a place in a line's text where a character starts: its byte offset, and the shown bytes and
// the columns before it. k is the screen line that it is the start of.
type cellPlace struct{ k, off, shown, col int }

// walkCellsFrom is walkCells for the part of the line from the place on.
func (src lineSource) walkCellsFrom(from cellPlace, fn func(editCell) bool) bool {
	shown, col := from.shown, from.col
	for off := from.off; off < len(src.text); {
		if src.isPlainAt(off) {
			if !fn(editCell{kind: cellText, text: src.text[off : off+1], width: 1, offset: off, shown: shown}) {
				return false
			}
			off, shown, col = off+1, shown+1, col+1
			continue
		}
		end := filediff.ClusterEnd(src.text, off)
		cluster := src.text[off:end]
		if cluster == "\t" {
			// A tab is one column of spaces for each column up to the next tab stop, counted from
			// the start of the text, as the read views expand it. The tab is one character of the
			// shown text, so all its spaces share its shown offset.
			for range src.tabWidth - col%src.tabWidth {
				if !fn(editCell{kind: cellText, text: " ", width: 1, offset: off, shown: shown}) {
					return false
				}
				col++
			}
			shown++
		} else {
			drawn := shownCluster(cluster)
			width := max(uniseg.StringWidth(drawn), 1)
			if !fn(editCell{kind: cellText, text: drawn, width: width, offset: off, shown: shown}) {
				return false
			}
			col += width
			shown += len(drawn)
		}
		off = end
	}
	end := len(src.text)
	if src.note != "" {
		if !walkNoteCells(" "+src.note, end, fn) {
			return false
		}
	}
	return fn(editCell{kind: cellBreak, text: " ", width: 1, offset: end, shown: -1})
}

// isPlainAt reports whether the byte at the offset is a character by itself, drawn as it is in one column.
func (src lineSource) isPlainAt(off int) bool {
	c := src.text[off]
	return c >= ' ' && c <= '~' && (off+1 == len(src.text) || src.text[off+1] < utf8.RuneSelf)
}

// screenLineBefore returns the last place where a screen line starts, in a column width columns wide, that is
// not past what is looked for. It lets a walk of a line that takes many screen lines begin near what it is
// for. A screen line that starts inside a tab is passed over.
func (src lineSource) screenLineBefore(width int, past func(cellPlace) bool) cellPlace {
	best, at := cellPlace{}, cellPlace{}
	x := 0
	for at.off < len(src.text) {
		plain := src.isPlainAt(at.off)
		end, w, shown := at.off+1, 1, 1
		isTab := !plain && src.text[at.off] == '\t'
		if !plain && !isTab {
			end = filediff.ClusterEnd(src.text, at.off)
			drawn := shownCluster(src.text[at.off:end])
			w, shown = max(uniseg.StringWidth(drawn), 1), len(drawn)
		}
		fitted := w
		if w > width {
			fitted = 1
		}
		if x+fitted > width {
			at.k, x = at.k+1, 0
			if past(at) {
				return best
			}
			best = at
		}
		if isTab {
			// Each column of a tab is a cell, and may be on the next screen line.
			w = src.tabWidth - at.col%src.tabWidth
			x += w
			at.k, x = at.k+(x-1)/width, (x-1)%width+1
		} else {
			x += fitted
		}
		at.off, at.shown, at.col = end, at.shown+shown, at.col+w
	}
	return best
}

// walkNoteCells calls fn with a cell for each character of the note text, all at the offset of the
// end of the line's text.
func walkNoteCells(note string, offset int, fn func(editCell) bool) bool {
	for off := 0; off < len(note); {
		end := filediff.ClusterEnd(note, off)
		drawn := shownCluster(note[off:end])
		width := max(uniseg.StringWidth(drawn), 1)
		if !fn(editCell{kind: cellNote, text: drawn, width: width, offset: offset, shown: -1}) {
			return false
		}
		off = end
	}
	return true
}

// eachScreenCell calls fn with each cell of the line as it lies on the screen lines of a column width
// columns wide. k is the screen line, counted from 0, and x is the column the cell starts at on it.
// Cells are wrapped greedily: a cell that does not fit on a screen line starts the next one, so a
// line is never split inside a cell. A cell wider than the column is shown as an ellipsis. The walk
// stops when fn returns false.
func (src lineSource) eachScreenCell(width int, fn func(k, x int, c editCell) bool) {
	src.eachScreenCellFrom(cellPlace{}, width, fn)
}

// eachScreenCellFrom is eachScreenCell for the screen lines from the one that starts at the place on.
func (src lineSource) eachScreenCellFrom(from cellPlace, width int, fn func(k, x int, c editCell) bool) bool {
	k, x := from.k, 0
	return src.walkCellsFrom(from, func(c editCell) bool {
		if c.width > width {
			c.text, c.width = ellipsisCell, 1
		}
		if x+c.width > width {
			k, x = k+1, 0
		}
		if !fn(k, x, c) {
			return false
		}
		x += c.width
		return true
	})
}

// screenLineCount returns how many screen lines the line takes in a column width columns wide. Every
// line takes at least one, and a line whose cells fill its last screen line exactly has the break
// cell on a screen line of its own, so that the cursor at the end of the line is still visible.
func (src lineSource) screenLineCount(width int) int {
	if src.note == "" {
		if cells, plain := src.plainCellCount(); plain {
			return ceilDiv(cells+1, width)
		}
	}
	last := 0
	src.eachScreenCell(width, func(k, _ int, _ editCell) bool {
		last = k
		return true
	})
	return last + 1
}

// plainCellCount returns how many cells the text takes, and whether it is plain. A plain text is one whose
// characters are all printable ASCII or tabs: each character is then one cell of one column, a tab takes the
// columns up to its next stop, and the screen lines can be counted without walking the cells. This is the
// common case, and it keeps the layout of a long file to a scan of its bytes.
func (src lineSource) plainCellCount() (cells int, plain bool) {
	col := 0
	for i := range len(src.text) {
		switch c := src.text[i]; {
		case c == '\t':
			col += src.tabWidth - col%src.tabWidth
		case c >= ' ' && c <= '~':
			col++
		default:
			return 0, false
		}
	}
	return col, true
}

// shownCluster returns a grapheme cluster as it is drawn, with its control characters in caret notation.
// A cluster without any is returned as it is, which is the usual case and needs no copy.
func shownCluster(cluster string) string {
	for _, r := range cluster {
		if unicode.IsControl(r) {
			return showControlCharacters(cluster)
		}
	}
	return cluster
}

// ceilDiv returns n divided by d, rounded up.
func ceilDiv(n, d int) int {
	return (n + d - 1) / d
}

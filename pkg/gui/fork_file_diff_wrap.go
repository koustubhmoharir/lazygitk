package gui

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/rivo/uniseg"
)

// Fork: the read views draw a line as runs of text (see run). The side-by-side layout cuts them into the
// screen lines that its columns show, which are narrower than the line. The runs hold the same characters as
// the cells that place the caret (fork_file_edit_cells.go), whatever the colours are: a character that isn't
// plain is a run by itself, in the style that it starts with, and is never cut. So the screen lines of a row
// can be counted before its colours have come.

// ellipsis marks text that is cut from a line, or a character too wide for its column.
const ellipsis = "…"

// runs returns the line as it is drawn, with the types of its tokens and the emphasis of its shown text (see
// emphasised), its tabs as spaces, and its note at the end. Of a line that is wider than the columns, what is
// past them may be left out; columns is -1 for all of it.
func (src lineSource) runs(tokens []highlight.Token, emph []bool, columns int) []run {
	var runs []run
	cursor := newTokenCursor(tokens)
	emphAt := func(shown int) bool { return shown < len(emph) && emph[shown] }
	at := cellPlace{}
	for at.off < len(src.text) {
		if columns >= 0 && at.col > columns {
			return runs
		}
		r := run{token: chroma.Token{Type: cursor.typeAt(at.shown)}, emph: emphAt(at.shown)}
		switch {
		case src.isPlainAt(at.off):
			most := len(src.text) - at.off
			if len(cursor.tokens) > 0 {
				most = min(most, cursor.end-at.shown)
			}
			if columns >= 0 {
				most = min(most, columns+1-at.col)
			}
			n := 1
			for n < most && src.isPlainAt(at.off+n) && emphAt(at.shown+n) == r.emph {
				n++
			}
			r.token.Value = src.text[at.off : at.off+n]
			at.off, at.shown, at.col = at.off+n, at.shown+n, at.col+n
		case src.text[at.off] == '\t':
			n := src.tabWidth - at.col%src.tabWidth
			r.token.Value = strings.Repeat(" ", n)
			at.off, at.shown, at.col = at.off+1, at.shown+1, at.col+n
		default:
			end := filediff.ClusterEnd(src.text, at.off)
			r = r.withCharacter(showControlCharacters(src.text[at.off:end]))
			at.off, at.shown, at.col = end, at.shown+len(r.token.Value), at.col+runWidth(r)
		}
		runs = append(runs, r)
	}
	if src.note != "" {
		walkNoteCells(" "+src.note, at.off, func(c editCell) bool {
			runs = append(runs, run{token: chroma.Token{Type: chroma.LineNumbers}, subdued: true}.withCharacter(c.text))
			return true
		})
	}
	return runs
}

// joinRuns joins the runs that are drawn alike, so that a line is written in as few pieces as its styles allow.
func joinRuns(runs []run) []run {
	var joined []run
	for i := 0; i < len(runs); {
		end, size := i+1, len(runs[i].token.Value)
		for end < len(runs) && sameStyle(runs[i], runs[end]) {
			size += len(runs[end].token.Value)
			end++
		}
		r := runs[i]
		if end > i+1 {
			var text strings.Builder
			text.Grow(size)
			for _, piece := range runs[i:end] {
				text.WriteString(piece.token.Value)
			}
			r = r.withText(text.String())
		}
		joined = append(joined, r)
		i = end
	}
	return joined
}

// wrapRuns cuts a line's runs into screen lines of at most width columns, each of which is one
// returned slice. A character that doesn't fit on a line moves to the next one, and one wider than the whole
// column is shown as an ellipsis, as eachScreenCell does. There is always at least one line, even an empty
// one. width must be at least 1.
func wrapRuns(runs []run, width int) [][]run {
	var lines [][]run
	var line []run
	used := 0
	add := func(piece run, w int) {
		if used+w > width {
			lines = append(lines, line)
			line, used = nil, 0
		}
		line = append(line, piece)
		used += w
	}
	for _, r := range runs {
		if r.character {
			w := runWidth(r)
			if w > width {
				r, w = r.withCharacter(ellipsis), 1
			}
			add(r, w)
			continue
		}
		for rest := r.token.Value; rest != ""; {
			n := width - used
			if n <= 0 {
				n = width
			}
			n = min(n, len(rest))
			add(r.withText(rest[:n]), n)
			rest = rest[n:]
		}
	}
	return append(lines, line)
}

// wrappedHeight returns the number of lines that wrapRuns cuts the line into.
func (src lineSource) wrappedHeight(width int) int {
	if src.note == "" {
		if cells, plain := src.plainCellCount(); plain {
			return max(ceilDiv(cells, width), 1)
		}
	}
	return len(wrapRuns(src.runs(nil, nil, -1), width))
}

// width returns the width of the line in columns.
func (src lineSource) width() int {
	if src.note == "" {
		if cells, plain := src.plainCellCount(); plain {
			return cells
		}
	}
	return runsWidth(src.runs(nil, nil, -1))
}

// cutRuns returns a line's runs cut to width columns, ending in an ellipsis when some of the line
// is left out. A line that fits is returned whole, so a line exactly as wide as the column is not
// cut. width must be at least 1.
func cutRuns(runs []run, width int) []run {
	if runsWidth(runs) <= width {
		return runs
	}
	var line []run
	room := width - 1
	for _, r := range runs {
		w := runWidth(r)
		if w > room {
			if !r.character {
				line = append(line, r.withText(r.token.Value[:room]))
			}
			return append(line, r.withCharacter(ellipsis))
		}
		line = append(line, r)
		room -= w
	}
	return line
}

// runsWidth returns the width of the runs' text in columns.
func runsWidth(runs []run) int {
	width := 0
	for _, r := range runs {
		width += runWidth(r)
	}
	return width
}

// runWidth returns the width of a run's text in columns.
func runWidth(r run) int {
	if !r.character {
		return len(r.token.Value)
	}
	return uniseg.StringWidth(r.token.Value)
}

// withText returns the run with the same style and the given text in place of its own.
func (r run) withText(text string) run {
	r.token = chroma.Token{Type: r.token.Type, Value: text}
	return r
}

// withCharacter is withText for a text that is one character.
func (r run) withCharacter(text string) run {
	r = r.withText(text)
	r.character = true
	return r
}

// sameStyle reports whether two runs are drawn alike.
func sameStyle(a, b run) bool {
	return a.token.Type == b.token.Type && a.emph == b.emph && a.subdued == b.subdued && a.selected == b.selected
}

// scrolledRuns clips only the text, leaving both number gutters stationary.
// Pad the visible half of a wide character at the left edge.
func scrolledRuns(runs []run, offset int) []run {
	for i, r := range runs {
		if offset <= 0 {
			return runs[i:]
		}
		w := runWidth(r)
		if w > offset {
			rest := strings.Repeat(" ", w-offset)
			if !r.character {
				rest = r.token.Value[offset:]
			}
			r = r.withText(rest)
			r.character = false
			return append([]run{r}, runs[i+1:]...)
		}
		offset -= w
	}
	return nil
}

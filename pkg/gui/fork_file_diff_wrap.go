package gui

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/rivo/uniseg"
)

// Fork: the side-by-side layout draws each side's text in its column, which is narrower than the
// line. These functions cut a line's runs (see run) into the screen lines its column shows. They
// count the width of text as the view does (uniseg), never split a grapheme cluster, and expand
// tabs to the tab stops of the text, counted from its start, so that the columns line up.

// ellipsis marks text that is cut from a line, or a character too wide for its column.
const ellipsis = "…"

// eachGrapheme calls fn with a run for each grapheme cluster of a run, so that a line can be cut between
// clusters and never inside one, until fn returns false.
func (r run) eachGrapheme(fn func(piece run, width int) bool) bool {
	for rest := r.token.Value; rest != ""; {
		var cluster string
		cluster, rest, _, _ = uniseg.FirstGraphemeClusterInString(rest, -1)
		if piece := r.withText(cluster); !fn(piece, runWidth(piece)) {
			return false
		}
	}
	return true
}

// isPlain reports whether each byte of the run's text is a character one column wide. Such a run, as most are,
// can be cut anywhere, and needs no splitting into its clusters.
func (r run) isPlain() bool {
	for i := range len(r.token.Value) {
		if c := r.token.Value[i]; c < ' ' || c > '~' {
			return false
		}
	}
	return true
}

// runLine joins the pieces of a line that are in the same style, so that its text is drawn in as few runs as
// its styles allow.
type runLine struct {
	runs []run
	// last is the run that takes more text, which is in text, when there is one.
	last    run
	text    []byte
	hasLast bool
}

func (l *runLine) add(piece run) {
	if piece.token.Value == "" {
		return
	}
	if !l.hasLast || !sameStyle(l.last, piece) {
		l.finish()
		l.last, l.hasLast = piece, true
	}
	l.text = append(l.text, piece.token.Value...)
}

// finish returns the line's runs, and empties it.
func (l *runLine) finish() []run {
	if l.hasLast {
		l.runs = append(l.runs, l.last.withText(string(l.text)))
	}
	l.text, l.hasLast = l.text[:0], false
	return l.runs
}

// next returns the line's runs, and starts another line.
func (l *runLine) next() []run {
	runs := l.finish()
	l.runs = nil
	return runs
}

// expandTabs returns runs with each tab replaced by the spaces that reach its next tab stop, the
// stops being tabWidth columns apart from the start of the text.
func expandTabs(runs []run, tabWidth int) []run {
	if tabWidth < 1 {
		tabWidth = 4
	}
	var expanded runLine
	column := 0
	for _, r := range runs {
		if r.isPlain() {
			column += len(r.token.Value)
			expanded.add(r)
			continue
		}
		r.eachGrapheme(func(piece run, width int) bool {
			if piece.token.Value == "\t" {
				width = tabWidth - column%tabWidth
				piece = piece.withText(strings.Repeat(" ", width))
			}
			column += width
			expanded.add(piece)
			return true
		})
	}
	return expanded.finish()
}

// wrapRuns cuts a line's runs into screen lines of at most width columns, each of which is one
// returned slice. A grapheme that doesn't fit on a line moves to the next one, so a line is never
// split inside a cluster. A character wider than the whole column is shown as an ellipsis. There
// is always at least one line, even an empty one. width must be at least 1.
func wrapRuns(runs []run, width int) [][]run {
	var lines [][]run
	var line runLine
	used := 0
	add := func(piece run, w int) {
		if used+w > width {
			lines = append(lines, line.next())
			used = 0
		}
		line.add(piece)
		used += w
	}
	for _, r := range runs {
		if r.isPlain() {
			for rest := r.token.Value; rest != ""; {
				n := width - used
				if n <= 0 {
					n = width
				}
				n = min(n, len(rest))
				add(r.withText(rest[:n]), n)
				rest = rest[n:]
			}
			continue
		}
		r.eachGrapheme(func(piece run, w int) bool {
			if w > width {
				piece, w = piece.withText(ellipsis), 1
			}
			add(piece, w)
			return true
		})
	}
	return append(lines, line.next())
}

// wrappedHeight returns the number of lines that wrapRuns cuts a line's text into.
func wrappedHeight(text string, tabWidth, width int) int {
	if cells, plain := (lineSource{text: text, tabWidth: max(tabWidth, 1)}).plainCellCount(); plain {
		return max(ceilDiv(cells, width), 1)
	}
	return len(wrapRuns(expandTabs(textRuns(text), tabWidth), width))
}

// textWidthOf returns the width of a line's text in columns.
func textWidthOf(text string, tabWidth int) int {
	if cells, plain := (lineSource{text: text, tabWidth: max(tabWidth, 1)}).plainCellCount(); plain {
		return cells
	}
	return runsWidth(expandTabs(textRuns(text), tabWidth))
}

// textRuns returns the text of a line as one run.
func textRuns(text string) []run {
	return []run{{token: chroma.Token{Type: chroma.Text, Value: showControlCharacters(text)}}}
}

// cutRuns returns a line's runs cut to width columns, ending in an ellipsis when some of the line
// is left out. A line that fits is returned whole, so a line exactly as wide as the column is not
// cut. width must be at least 1.
func cutRuns(runs []run, width int) []run {
	if runsWidth(runs) <= width {
		return runs
	}
	var line runLine
	room := width - 1
	for _, r := range runs {
		if r.isPlain() {
			n := min(room, len(r.token.Value))
			line.add(r.withText(r.token.Value[:n]))
			room -= n
			if n < len(r.token.Value) {
				line.add(r.withText(ellipsis))
				break
			}
			continue
		}
		whole := r.eachGrapheme(func(piece run, w int) bool {
			if w > room {
				line.add(piece.withText(ellipsis))
				return false
			}
			line.add(piece)
			room -= w
			return true
		})
		if !whole {
			break
		}
	}
	return line.finish()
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
	if r.isPlain() {
		return len(r.token.Value)
	}
	return uniseg.StringWidth(r.token.Value)
}

// withText returns the run with the same style and the given text in place of its own.
func (r run) withText(text string) run {
	r.token = chroma.Token{Type: r.token.Type, Value: text}
	return r
}

// appendRun adds a run to a line. A run in the same style as the line's last one extends it, so
// that a line's text is drawn in as few pieces as its styles allow.
func appendRun(line []run, piece run) []run {
	if n := len(line); n > 0 && sameStyle(line[n-1], piece) {
		line[n-1].token.Value += piece.token.Value
		return line
	}
	return append(line, piece)
}

// sameStyle reports whether two runs are drawn alike.
func sameStyle(a, b run) bool {
	return a.token.Type == b.token.Type && a.emph == b.emph && a.subdued == b.subdued && a.selected == b.selected
}

// scrolledRuns clips only the text, leaving both number gutters stationary.
// Pad the visible half of a wide character at the left edge.
func scrolledRuns(runs []run, offset int) []run {
	if offset <= 0 {
		return runs
	}
	var result runLine
	for _, r := range runs {
		if r.isPlain() {
			n := min(offset, len(r.token.Value))
			offset -= n
			if n < len(r.token.Value) {
				result.add(r.withText(r.token.Value[n:]))
			}
			continue
		}
		r.eachGrapheme(func(piece run, w int) bool {
			switch {
			case offset <= 0:
				result.add(piece)
			case w > offset:
				result.add(piece.withText(" "))
				offset = 0
			default:
				offset -= w
			}
			return true
		})
	}
	return result.finish()
}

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

// graphemeRuns splits runs into one run per grapheme cluster, so that a line can be cut between
// clusters and never inside one. Runs in the same style are not joined again.
func graphemeRuns(runs []run) []run {
	var pieces []run
	for _, r := range runs {
		for rest := r.token.Value; rest != ""; {
			var cluster string
			cluster, rest, _, _ = uniseg.FirstGraphemeClusterInString(rest, -1)
			pieces = append(pieces, r.withText(cluster))
		}
	}
	return pieces
}

// expandTabs returns runs with each tab replaced by the spaces that reach its next tab stop, the
// stops being tabWidth columns apart from the start of the text.
func expandTabs(runs []run, tabWidth int) []run {
	if tabWidth < 1 {
		tabWidth = 4
	}
	var expanded []run
	column := 0
	for _, piece := range graphemeRuns(runs) {
		if piece.token.Value == "\t" {
			spaces := tabWidth - column%tabWidth
			piece = piece.withText(strings.Repeat(" ", spaces))
		}
		column += runWidth(piece)
		expanded = appendRun(expanded, piece)
	}
	return expanded
}

// wrapRuns cuts a line's runs into screen lines of at most width columns, each of which is one
// returned slice. A grapheme that doesn't fit on a line moves to the next one, so a line is never
// split inside a cluster. A character wider than the whole column is shown as an ellipsis. There
// is always at least one line, even an empty one. width must be at least 1.
func wrapRuns(runs []run, width int) [][]run {
	var lines [][]run
	var line []run
	used := 0
	for _, piece := range graphemeRuns(runs) {
		if runWidth(piece) > width {
			piece = piece.withText(ellipsis)
		}
		if used+runWidth(piece) > width {
			lines = append(lines, line)
			line, used = nil, 0
		}
		line = appendRun(line, piece)
		used += runWidth(piece)
	}
	return append(lines, line)
}

// cutRuns returns a line's runs cut to width columns, ending in an ellipsis when some of the line
// is left out. A line that fits is returned whole, so a line exactly as wide as the column is not
// cut. width must be at least 1.
func cutRuns(runs []run, width int) []run {
	if runsWidth(runs) <= width {
		return runs
	}
	var line []run
	used := 0
	for _, piece := range graphemeRuns(runs) {
		if used+runWidth(piece) > width-1 {
			return appendRun(line, piece.withText(ellipsis))
		}
		line = appendRun(line, piece)
		used += runWidth(piece)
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
	var result []run
	for _, piece := range graphemeRuns(runs) {
		if offset > 0 {
			offset -= runWidth(piece)
			if offset < 0 {
				result = appendRun(result, piece.withText(" "))
			}
			continue
		}
		result = appendRun(result, piece)
	}
	return result
}

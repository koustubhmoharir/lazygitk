package gui

import (
	"fmt"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

// Fork: draws the rows of the built-in view side by side. The rows are laid out by filediff, as they
// are inline, and their colours, notes and records come from the same code (fork_file_diff_render.go).
// What differs is that a row is cut into two columns, and each column's text is wrapped inside its
// own column, so that a row takes as many screen lines as its longer side needs. Every screen line
// carries the records of its row, so that acting on any one of them acts on the row.

// columnBar is the bar drawn between the two columns, and hatchMark fills a column whose side has
// no line on the row.
const (
	columnBar = "│"
	hatchMark = "╱"
)

// column is one side's part of a row.
type column struct {
	side *fileSide
	// index is the side's line on the row, or -1 when the side has no line there.
	index int
	// numWidth is the width of the side's line numbers: the digits of its largest number.
	numWidth int
	// bg and wordBg are the backgrounds of the line and of its changed words. A context line has
	// none, and a line of a changed row has the backgrounds of its change.
	bg, wordBg string
	// activeNumbers draws the line numbers in the text colour rather than the subdued one, for the
	// side the editing keys act on.
	activeNumbers bool
	// selectedBg is the background of selected text (see run.selected). Only the editor selects.
	selectedBg string
}

// drawSideBySideRow returns the screen lines of one row. A fold spans the full width on one line.
func (d *inlineDiff) drawSideBySideRow(row filediff.Row) []string {
	if row.Kind == filediff.RowFold {
		return []string{d.drawFold(row)}
	}
	left := d.oldColumn(row)
	right := d.newColumn(row)
	leftText := d.columnText(left)
	rightText := d.columnText(right)
	n := max(len(leftText), len(rightText), 1)
	leftLines := d.fillColumn(left, leftText, n)
	rightLines := d.fillColumn(right, rightText, n)

	records := d.rowRecords(row)
	lines := make([]string, n)
	for i := range lines {
		lines[i] = records + leftLines[i] + d.subdued(columnBar) + rightLines[i] + resetStyle
	}
	return lines
}

// oldColumn describes the old side's part of a row: a removed line is tinted as a removal.
func (d *inlineDiff) oldColumn(row filediff.Row) column {
	c := column{side: &d.old, index: row.Old, numWidth: d.oldWidth, activeNumbers: d.isActive(filediff.SideOld)}
	if row.Kind == filediff.RowChange && row.Old >= 0 {
		c.bg, c.wordBg = d.bgs.removed, d.bgs.removedWord
	}
	return c
}

// newColumn describes the new side's part of a row: an added line is tinted as an addition.
func (d *inlineDiff) newColumn(row filediff.Row) column {
	c := column{side: &d.new, index: row.New, numWidth: d.newWidth, activeNumbers: d.isActive(filediff.SideNew)}
	if row.Kind == filediff.RowChange && row.New >= 0 {
		c.bg, c.wordBg = d.bgs.added, d.bgs.addedWord
	}
	return c
}

// isActive reports whether the side is the one the editing keys act on.
func (d *inlineDiff) isActive(side filediff.Side) bool {
	return d.activeSide != nil && *d.activeSide == side
}

// measureRow returns the number of screen lines that drawSideBySideRow draws the row on, and how far the text
// of its wider side goes past its column.
func (d *inlineDiff) measureRow(row filediff.Row) (height, overflow int) {
	height = 1
	if row.Kind == filediff.RowFold {
		return height, 0
	}
	for s, c := range [2]column{d.oldColumn(row), d.newColumn(row)} {
		if c.index < 0 {
			continue
		}
		text := c.side.lines[c.index].Text
		if note := d.noteOf(filediff.Side(s), c.index); note != "" {
			text += " " + note
		}
		_, textWidth := d.columnWidths(c)
		if d.wrapLines {
			height = max(height, wrappedHeight(text, d.tabWidth, textWidth))
		} else {
			overflow = max(overflow, textWidthOf(text, d.tabWidth)-textWidth)
		}
	}
	return height, overflow
}

// columnWidths returns the width of the line number of a column, or 0 when there is no room for it, and that of
// the text.
func (d *inlineDiff) columnWidths(c column) (prefixWidth, textWidth int) {
	if numbersFit(d.columnWidth, c.numWidth) {
		prefixWidth = c.numWidth + 1
	}
	return prefixWidth, d.columnWidth - prefixWidth
}

// columnText returns the screen lines of a side's text in its column, each one columnWidth columns
// wide. The first line of a line of the file carries its number, and the lines it wraps onto
// carry none. A side with no line on the row has no text.
func (d *inlineDiff) columnText(c column) []string {
	if c.index < 0 {
		return nil
	}
	prefixWidth, textWidth := d.columnWidths(c)
	var cut [][]run
	if d.wrapLines {
		cut = wrapRuns(expandTabs(d.runsOf(c.side, c.index, -1), d.tabWidth), textWidth)
	} else {
		runs := expandTabs(d.runsOf(c.side, c.index, d.scroll+textWidth), d.tabWidth)
		cut = [][]run{cutRuns(scrolledRuns(runs, d.scroll), textWidth)}
	}
	lines := make([]string, len(cut))
	for i, line := range cut {
		lines[i] = d.columnLine(c, i == 0, prefixWidth, line, textWidth)
	}
	return lines
}

// runsOf returns a line as it is drawn: its tokens, with the emphasis of its changed words, and its
// note at the end. Of a line that is wider than the columns it is cut to, what is left out may be missing,
// but for its first characters. No columns, -1, means all of it.
func (d *inlineDiff) runsOf(side *fileSide, index int, columns int) []run {
	text := showControlCharacters(side.lines[index].Text)
	mark := d.marksOf(side, index, text)
	if n := bytesOfColumns(text, columns); columns >= 0 && n < len(text) {
		text, mark.note = text[:n], ""
		for i := range mark.spans {
			mark.spans[i] = filediff.Span{Start: min(mark.spans[i].Start, n), End: min(mark.spans[i].End, n)}
		}
	}
	runs := splitRuns(d.tokensOf(side, index, text), emphasised(mark.spans, len(text)))
	if mark.note != "" {
		runs = append(runs, run{token: chroma.Token{Type: chroma.LineNumbers, Value: " " + mark.note}, subdued: true})
	}
	return runs
}

// bytesOfColumns returns how much of a text is sure to be wider than the columns, which is all of it for a
// short one. It cuts after a character that has nothing joined to it.
func bytesOfColumns(text string, columns int) int {
	src := lineSource{text: text}
	for off, width := 0, 0; off < len(text); off++ {
		if src.isPlainAt(off) {
			if width++; width > columns+1 {
				return off + 1
			}
		}
	}
	return len(text)
}

// columnLine returns one screen line of a column: its line number, when it is the first of the
// line's, then the runs of its text, padded to the width of the text with the background.
func (d *inlineDiff) columnLine(c column, first bool, prefixWidth int, line []run, textWidth int) string {
	var b strings.Builder
	if prefixWidth > 0 {
		paint(&b, c.bg, d.numberText(c, first, prefixWidth))
	}
	d.paintRuns(&b, c, line, textWidth)
	b.WriteString(resetStyle)
	return b.String()
}

// paintRuns writes the runs of a column's text, then the padding that fills the column to textWidth
// in the column's background. The editor draws its screen lines with it as well.
func (d *inlineDiff) paintRuns(b *strings.Builder, c column, line []run, textWidth int) {
	for _, r := range line {
		bg := c.bg
		switch {
		case r.selected:
			bg = c.selectedBg
		case r.emph:
			bg = c.wordBg
		}
		style := c.side.style
		if r.subdued {
			style = d.subduedStyle
		}
		paint(b, bg, d.formatText(style, r.token))
	}
	if pad := textWidth - runsWidth(line); pad > 0 {
		paint(b, c.bg, strings.Repeat(" ", pad))
	}
}

// numberText returns the line-number part of a column's screen line, width columns wide with the
// space after it. The first screen line of a line shows the number, right-aligned, and the lines
// it wraps onto are blank.
func (d *inlineDiff) numberText(c column, first bool, width int) string {
	if !first {
		return strings.Repeat(" ", width)
	}
	text := fmt.Sprintf("%*d ", width-1, c.index+1)
	if c.activeNumbers {
		return d.formatText(c.side.style, chroma.Token{Type: chroma.Text, Value: text})
	}
	return d.subdued(text)
}

// fillColumn returns a column's n screen lines for the row: its text, then blank lines in its
// background to the row's height. A side with no line on the row is hatched on every line, which
// is not the same as a line that is empty.
func (d *inlineDiff) fillColumn(c column, text []string, n int) []string {
	lines := make([]string, n)
	for i := range lines {
		switch {
		case c.index < 0:
			lines[i] = d.hatchedColumn()
		case i < len(text):
			lines[i] = text[i]
		default:
			lines[i] = d.blankColumn(c.bg)
		}
	}
	return lines
}

// hatchedColumn returns a column's width of faint hatching, which stands for no line at all. It is
// fainter than the line numbers, since a long insertion or deletion fills much of a column with it.
func (d *inlineDiff) hatchedColumn() string {
	return d.formatText(d.faintStyle, chroma.Token{Type: chroma.LineNumbers, Value: strings.Repeat(hatchMark, d.columnWidth)})
}

// blankColumn returns a column's width of background, with nothing drawn in it.
func (d *inlineDiff) blankColumn(bg string) string {
	var b strings.Builder
	paint(&b, bg, strings.Repeat(" ", d.columnWidth))
	b.WriteString(resetStyle)
	return b.String()
}

// formatText returns a token formatted in style. A drawing that sets escapes formats it from the escapes
// its style writes for the token's type.
func (d *inlineDiff) formatText(style *chroma.Style, token chroma.Token) string {
	if d.escapes == nil {
		return formatToken(d.formatter, style, token)
	}
	return d.escapes.format(d.formatter, style, token)
}

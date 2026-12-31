package gui

import (
	"slices"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

// Fork: the number of screen lines that each line of an edited side takes. Counting takes a pass over the
// file's text, so the counts are kept from one layout of the editor to the next, and only the lines that
// changed in between are counted again.
type lineCounts struct {
	lines               []filediff.Line
	textWidth, tabWidth int
	counts              []int32
	// withNote are the lines whose count is that of the line with a note, which depends on the other side.
	withNote []int
}

// update makes the counts those of the lines, without their notes, in a column textWidth columns wide.
func (c *lineCounts) update(lines []filediff.Line, textWidth, tabWidth int) {
	if c.textWidth != textWidth || c.tabWidth != tabWidth {
		*c = lineCounts{textWidth: textWidth, tabWidth: tabWidth}
	}
	for _, i := range c.withNote {
		c.counts[i] = c.count(c.lines[i])
	}
	c.withNote = nil
	prefix, suffix := filediff.CommonEnds(c.lines, lines)
	changed := make([]int32, len(lines)-suffix-prefix)
	for i := range changed {
		changed[i] = c.count(lines[prefix+i])
	}
	c.counts = slices.Replace(c.counts, prefix, len(c.counts)-suffix, changed...)
	c.lines = lines
}

func (c *lineCounts) count(line filediff.Line) int32 {
	return int32(lineSource{text: line.Text, tabWidth: c.tabWidth}.screenLineCount(c.textWidth))
}

// noted sets the count of a line that has a note, until the next update.
func (c *lineCounts) noted(i int, count int) {
	c.counts[i] = int32(count)
	c.withNote = append(c.withNote, i)
}

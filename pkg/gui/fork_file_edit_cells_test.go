package gui

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// textOf returns the drawn text of cells, joined.
func textOf(cells []editCell) string {
	var b strings.Builder
	for _, c := range cells {
		b.WriteString(c.text)
	}
	return b.String()
}

// cellsOf returns the cells of a line, in order.
func cellsOf(src lineSource) []editCell {
	var cells []editCell
	src.walkCells(func(c editCell) bool {
		cells = append(cells, c)
		return true
	})
	return cells
}

func TestEditCellsDrawTabsAsSpacesToTheNextStop(t *testing.T) {
	cells := cellsOf(lineSource{text: "a\tb", tabWidth: 4})
	assert.Equal(t, "a   b ", textOf(cells), "the tab fills three columns, then the break")
	assert.Equal(t, []int{0, 1, 1, 1, 2, 3}, offsetsOf(cells), "the spaces of a tab start at the tab")
	assert.Equal(t, []int{0, 1, 1, 1, 2, -1}, shownOf(cells), "a tab is one byte of the shown text")
}

func TestEditCellsDrawNoteCharactersAfterTheTextAtTheEnd(t *testing.T) {
	cells := cellsOf(lineSource{text: "x", note: "n", tabWidth: 4})
	assert.Equal(t, "x n ", textOf(cells))
	assert.Equal(t, cellNote, cells[1].kind)
	assert.Equal(t, []int{0, 1, 1, 1}, offsetsOf(cells), "the note and the break are at the end of the text")
	assert.Equal(t, cellBreak, cells[len(cells)-1].kind)
}

func TestEditCellsShowControlCharactersInCaretNotation(t *testing.T) {
	cells := cellsOf(lineSource{text: "\x01\u0085", tabWidth: 4})
	assert.Equal(t, "^A<U+0085> ", textOf(cells))
	assert.Equal(t, []int{2, 8, 1}, widthsOf(cells), "^A is two columns, and <U+0085> is eight")
}

func TestEditCellsWrapAGreedyLineAndNeverSplitACell(t *testing.T) {
	// "中" is two columns wide, so in a column of three it does not fit after "ab" and starts the next line.
	src := lineSource{text: "ab中c", tabWidth: 4}
	var lines []string
	src.eachScreenCell(3, func(k, _ int, c editCell) bool {
		for len(lines) <= k {
			lines = append(lines, "")
		}
		lines[k] += c.text
		return true
	})
	assert.Equal(t, []string{"ab", "中c", " "}, lines)
}

func TestEditCellsShowACharacterWiderThanTheColumnAsAnEllipsis(t *testing.T) {
	src := lineSource{text: "中", tabWidth: 4}
	var texts []string
	src.eachScreenCell(1, func(_, _ int, c editCell) bool {
		texts = append(texts, c.text)
		return true
	})
	assert.Equal(t, []string{ellipsisCell, " "}, texts)
}

func TestEditScreenLineCountCountsTheBreakAndExactFits(t *testing.T) {
	// A line of width columns of text takes its break onto a screen line of its own, so the cursor at its end
	// is on the screen. Lines of width-1 columns of text fit exactly, with the break at the last column.
	cases := []struct {
		text string
		want int
	}{
		{"", 1},
		{strings.Repeat("a", 3), 1},
		{strings.Repeat("a", 4), 2},
		{strings.Repeat("a", 7), 2},
		{strings.Repeat("a", 8), 3},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, lineSource{text: c.text, tabWidth: 4}.screenLineCount(4), "text of %d", len(c.text))
	}
}

// TestEditPlainLineCountMatchesTheCellWalk checks the scan that counts plain ASCII lines against the walk of
// their cells, for random lines and widths: the scan is only a shortcut.
func TestEditPlainLineCountMatchesTheCellWalk(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for range 2000 {
		var text strings.Builder
		for range rng.IntN(40) {
			if rng.IntN(6) == 0 {
				text.WriteByte('\t')
			} else {
				text.WriteByte(byte(' ' + rng.IntN(95)))
			}
		}
		src := lineSource{text: text.String(), tabWidth: 1 + rng.IntN(8)}
		width := 1 + rng.IntN(12)
		walked := 0
		src.eachScreenCell(width, func(k, _ int, _ editCell) bool {
			walked = k + 1
			return true
		})
		assert.Equal(t, walked, src.screenLineCount(width), "text %q width %d", text.String(), width)
	}
}

func TestEditCellsTakeTheShownOffsetOfEachCharacter(t *testing.T) {
	cells := cellsOf(lineSource{text: "a\x01b", tabWidth: 4})
	assert.Equal(t, []int{0, 1, 3, -1}, shownOf(cells), "^A is two bytes of the shown text")
}

// offsetsOf returns the offsets of cells.
func offsetsOf(cells []editCell) []int {
	offsets := make([]int, len(cells))
	for i, c := range cells {
		offsets[i] = c.offset
	}
	return offsets
}

// shownOf returns the shown offsets of cells.
func shownOf(cells []editCell) []int {
	shown := make([]int, len(cells))
	for i, c := range cells {
		shown[i] = c.shown
	}
	return shown
}

// widthsOf returns the widths of cells.
func widthsOf(cells []editCell) []int {
	widths := make([]int, len(cells))
	for i, c := range cells {
		widths[i] = c.width
	}
	return widths
}

// A walk from a screen line on gives the cells that a walk of the whole line gives from there.
func TestScreenLineBeforeIsAPlaceInTheWalk(t *testing.T) {
	type placed struct {
		k, x int
		cell editCell
	}
	random := rand.New(rand.NewPCG(1, 2))
	pieces := []string{"a", "bc", "def ghi", "\t", "中", "e\u0301", "\x1b", "👩‍💻", "\xff", "é", "\u200b", "\u0301"}
	for range 3000 {
		src := lineSource{tabWidth: 1 + random.IntN(8)}
		for range random.IntN(20) {
			src.text += pieces[random.IntN(len(pieces))]
		}
		if random.IntN(2) == 0 {
			src.note = "note"
		}
		width := 1 + random.IntN(12)
		var all []placed
		src.eachScreenCell(width, func(k, x int, c editCell) bool {
			all = append(all, placed{k, x, c})
			return true
		})
		wanted := random.IntN(all[len(all)-1].k + 1)
		first := src.screenLineBefore(width, func(p cellPlace) bool { return p.k > wanted })
		assert.LessOrEqual(t, first.k, wanted)
		var tail []placed
		src.eachScreenCellFrom(first, width, func(k, x int, c editCell) bool {
			tail = append(tail, placed{k, x, c})
			return true
		})
		assert.Equal(t, all[len(all)-len(tail):], tail)
		assert.Equal(t, 0, tail[0].x)
		assert.Equal(t, all[len(all)-1].k+1, src.screenLineCount(width))
	}
}

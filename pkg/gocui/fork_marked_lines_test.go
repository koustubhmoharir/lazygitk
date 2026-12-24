package gocui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/stretchr/testify/assert"
)

// lineBlocksView is a list view, highlighting the cursor's line alone on its second line, with
// a block on columns 2 to 4 of its first two lines.
func lineBlocksView(t *testing.T) *View {
	t.Helper()
	WithSimulationScreen(t, 14, 6)

	v := NewView("name", 0, 0, 11, 5, OutputNormal) // InnerWidth 10
	v.Highlight = true
	v.HighlightCursorOnly = true
	v.SelBgColor = ColorGreen
	v.InactiveViewSelBgColor = ColorBlue
	v.writeString("\x1b[35m0123456789abc\x1b[0m\n\x1b[35m0123456789abc\x1b[0m\n\x1b[35m0123456789abc\x1b[0m\n")
	v.FocusPoint(0, 1, false)
	v.SetLineBlocks([]bool{true, true, false}, ColumnRange{Start: 2, End: 5})
	return v
}

// blockColumns shows which columns of a row of the view are drawn as a block of the
// magenta text's color.
func blockColumns(y int) string {
	magenta := getTcellColor(ColorMagenta, OutputNormal)
	var result strings.Builder
	for x := range 10 {
		_, style := viewCell(x, y)
		if style.GetBackground() == magenta && !style.HasReverse() {
			result.WriteString("#")
		} else {
			result.WriteString(".")
		}
	}
	return result.String()
}

func rowText(y int) string {
	var result strings.Builder
	for x := range 10 {
		chr, _ := viewCell(x, y)
		result.WriteString(chr)
	}
	return result.String()
}

func TestLineBlocksCoverOnlyTheirColumnsOfMarkedLines(t *testing.T) {
	v := lineBlocksView(t)

	for _, focused := range []bool{true, false} {
		v.draw(focused)
		selBg := getTcellColor(ColorGreen, OutputNormal)
		if !focused {
			selBg = getTcellColor(ColorBlue, OutputNormal)
		}

		assert.Equal(t, "..###.....", blockColumns(0))
		assert.Equal(t, "..###.....", blockColumns(1), "the cursor's line")
		assert.Equal(t, "..........", blockColumns(2))
		assert.Equal(t, selBg, viewCellBg(0, 1))
		assert.Equal(t, selBg, viewCellBg(5, 1))
	}
}

func TestLineBlocksOnAnUnmarkedCursorLine(t *testing.T) {
	v := lineBlocksView(t)
	v.SetLineBlocks([]bool{true, false, false}, ColumnRange{Start: 2, End: 5})
	v.draw(true)

	assert.Equal(t, "..###.....", blockColumns(0))
	assert.Equal(t, "..........", blockColumns(1))
	assert.Equal(t, getTcellColor(ColorGreen, OutputNormal), viewCellBg(2, 1))
}

// hexBlockView is a true color list view whose lines have their text in the given color,
// all blocked on columns 0 to 3, with the cursor on the second.
func hexBlockView(t *testing.T, textColor string) *View {
	t.Helper()
	WithSimulationScreen(t, 14, 6)

	v := NewView("name", 0, 0, 11, 5, OutputTrue)
	v.Highlight = true
	v.HighlightCursorOnly = true
	v.SelBgColor = GetColor("#313244")
	v.InactiveViewSelBgColor = GetColor("#4d4d4d")
	v.SelTextColor = GetColor("#ff00ff") | AttrUnderline
	line := textColor + "abcd\x1b[0m\n"
	v.writeString(line + line)
	v.FocusPoint(0, 1, false)
	v.SetLineBlocks([]bool{true, true}, ColumnRange{Start: 0, End: 4})
	return v
}

func TestLineBlockColorsDoNotDependOnTheHighlight(t *testing.T) {
	black, white := tcell.NewRGBColor(0, 0, 0), tcell.NewRGBColor(255, 255, 255)
	for _, tc := range []struct {
		name       string
		textColor  string
		background tcell.Color
		text       tcell.Color
	}{
		{"Mocha red", "\x1b[38;2;243;139;168m", tcell.NewRGBColor(243, 139, 168), black},
		{"Latte red", "\x1b[38;2;210;15;57m", tcell.NewRGBColor(210, 15, 57), white},
		{"bold and dim", "\x1b[1;2;38;2;210;15;57m", tcell.NewRGBColor(210, 15, 57), white},
		{"palette yellow", "\x1b[33m", tcell.PaletteColor(3), black},
		{"palette blue", "\x1b[34m", tcell.PaletteColor(4), white},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := hexBlockView(t, tc.textColor)
			for _, focused := range []bool{true, false} {
				v.draw(focused)

				_, other := viewCell(0, 0)
				_, cursor := viewCell(0, 1)
				assert.Equal(t, other, cursor, "focused: %v", focused)
				assert.Equal(t, tc.background, cursor.GetBackground())
				assert.Equal(t, tc.text, cursor.GetForeground())
				assert.False(t, cursor.HasReverse())
				assert.False(t, cursor.HasDim())
				assert.False(t, cursor.HasUnderline(), "SelTextColor's attributes")
				assert.Equal(t, strings.Contains(tc.name, "bold"), cursor.HasBold())
			}
		})
	}
}

func TestLineBlockOfTextInTheDefaultColorIsReverseVideo(t *testing.T) {
	v := hexBlockView(t, "\x1b[1;2m")

	for _, focused := range []bool{true, false} {
		v.draw(focused)

		_, other := viewCell(0, 0)
		_, cursor := viewCell(0, 1)
		assert.Equal(t, other, cursor)
		assert.True(t, cursor.HasReverse())
		assert.True(t, cursor.HasBold())
		assert.False(t, cursor.HasDim())
		assert.Equal(t, tcell.ColorDefault, cursor.GetForeground())
		assert.Equal(t, tcell.ColorDefault, cursor.GetBackground())
	}
}

func TestLineBlockHasNoHoles(t *testing.T) {
	v := lineBlocksView(t)
	v.Clear()
	// Only the first two characters have a color of their own, and the line ends before
	// the block does.
	v.writeString("\x1b[33mab\x1b[0mc\n")
	v.SetLineBlocks([]bool{true}, ColumnRange{Start: 0, End: 5})

	v.FgColor = ColorCyan
	v.draw(true)
	for x := 2; x < 5; x++ {
		_, style := viewCell(x, 0)
		assert.Equal(t, getTcellColor(ColorCyan, OutputNormal), style.GetBackground(), "column %d", x)
	}

	v.FgColor = ColorDefault
	v.draw(true)
	for x := 2; x < 5; x++ {
		_, style := viewCell(x, 0)
		assert.True(t, style.HasReverse(), "column %d", x)
	}
}

func TestBlackOrWhiteOn(t *testing.T) {
	black, white := NewRGBColor(0, 0, 0), NewRGBColor(255, 255, 255)
	assert.Equal(t, black, blackOrWhiteOn(0xffffff))
	assert.Equal(t, white, blackOrWhiteOn(0x000000))
	assert.Equal(t, black, blackOrWhiteOn(0xf38ba8))
	assert.Equal(t, white, blackOrWhiteOn(0xd20f39))
	// The grays on either side of the point where the two contrasts meet.
	assert.Equal(t, white, blackOrWhiteOn(0x757575))
	assert.Equal(t, black, blackOrWhiteOn(0x767676))
}

func TestLineBlocksDoNotMoveTheContent(t *testing.T) {
	v := lineBlocksView(t)
	v.draw(true)
	marked := []string{rowText(0), rowText(1), rowText(2)}

	v.SetLineBlocks(nil, ColumnRange{})
	v.draw(true)

	assert.Equal(t, marked, []string{rowText(0), rowText(1), rowText(2)})
	assert.Equal(t, "0123456789", rowText(0))
	assert.Equal(t, "..........", blockColumns(0))
	assert.Equal(t, "..........", blockColumns(1))
}

func TestLineBlocksFollowTheContentWhenScrolledSideways(t *testing.T) {
	v := lineBlocksView(t)
	v.SetOriginX(3)
	v.draw(true)

	assert.Equal(t, "3456789abc", rowText(0))
	assert.Equal(t, "##........", blockColumns(0))

	// A frozen column is the content's own column wherever the rest is scrolled to.
	v.FixedColumns = 3
	v.draw(true)
	assert.Equal(t, "0126789abc", rowText(0))
	assert.Equal(t, "..#.......", blockColumns(0))
}

func TestLineBlocksWithWideCharacters(t *testing.T) {
	WithSimulationScreen(t, 14, 6)
	v := NewView("name", 0, 0, 11, 5, OutputNormal)
	v.writeString("a世界b\n")
	// The second wide character starts at column 3, and the block ends inside it.
	v.SetLineBlocks([]bool{true}, ColumnRange{Start: 3, End: 4})
	v.draw(true)

	// The text has the default color, so the block is reverse video.
	_, style := viewCell(3, 0)
	assert.True(t, style.HasReverse())
	_, style = viewCell(1, 0)
	assert.False(t, style.HasReverse())
	_, style = viewCell(5, 0)
	assert.False(t, style.HasReverse())
}

func TestSearchMatchWinsOverALineBlock(t *testing.T) {
	v := lineBlocksView(t)
	v.UpdateSearchResults("23", nil)
	v.draw(true)

	assert.Equal(t, "....#.....", blockColumns(0))
	_, style := viewCell(2, 0)
	assert.Equal(t, getTcellColor(ColorBlack, OutputNormal), style.GetForeground())
	assert.Equal(t, getTcellColor(ColorYellow, OutputNormal), style.GetBackground(), "the search highlight")
}

func TestLineBlockAccessors(t *testing.T) {
	v := lineBlocksView(t)

	assert.True(t, v.HasLineBlock(0))
	assert.False(t, v.HasLineBlock(2))
	assert.False(t, v.HasLineBlock(3))
	assert.False(t, v.HasLineBlock(-1))
	assert.Equal(t, []string{"0123456789abc", "0123456789abc"}, v.LineBlockTexts())

	v.SetLineBlocks(nil, ColumnRange{})
	assert.False(t, v.HasLineBlock(0))
	assert.Empty(t, v.LineBlockTexts())
}

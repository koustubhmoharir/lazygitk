package gocui

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/stretchr/testify/assert"
)

// highlightCursorOnlyView is a view with a range select from its first line to the cursor on
// its second, highlighting the cursor's line alone.
func highlightCursorOnlyView(t *testing.T) *View {
	t.Helper()
	WithSimulationScreen(t, 14, 6)

	v := NewView("name", 0, 0, 11, 5, OutputNormal) // InnerWidth 10
	v.Highlight = true
	v.SelBgColor = ColorGreen
	v.InactiveViewSelBgColor = ColorBlue
	v.SelTextColor = ColorRed
	v.InclusionGutterMarker = "●"
	v.InclusionGutterMarkerColor = ColorYellow
	v.writeString("aaa\nbbb\nccc\n")
	v.FocusPoint(0, 1, false)
	v.SetRangeSelectStart(0)
	v.HighlightCursorOnly = true
	return v
}

// The frame puts view cells one column and row in from the screen's.
func viewCell(x, y int) (string, tcell.Style) {
	chr, style, _ := Screen.Get(x+1, y+1)
	return chr, style
}

func viewCellBg(x, y int) tcell.Color {
	_, style := viewCell(x, y)
	return style.GetBackground()
}

func TestHighlightCursorOnlyIgnoresTheRangeSelect(t *testing.T) {
	v := highlightCursorOnlyView(t)

	v.draw(true)
	assert.Equal(t, tcell.ColorDefault, viewCellBg(0, 0))
	assert.Equal(t, getTcellColor(ColorGreen, OutputNormal), viewCellBg(0, 1))
	assert.Equal(t, getTcellColor(ColorGreen, OutputNormal), viewCellBg(9, 1), "the whole line")
	assert.Equal(t, tcell.ColorDefault, viewCellBg(0, 2))
	_, style := viewCell(0, 0)
	assert.Equal(t, tcell.ColorDefault, style.GetForeground())
	_, style = viewCell(0, 1)
	assert.Equal(t, getTcellColor(ColorRed, OutputNormal), style.GetForeground())

	v.draw(false)
	assert.Equal(t, tcell.ColorDefault, viewCellBg(0, 0))
	assert.Equal(t, getTcellColor(ColorBlue, OutputNormal), viewCellBg(0, 1), "unfocused")

	v.HighlightCursorOnly = false
	v.draw(true)
	assert.Equal(t, getTcellColor(ColorGreen, OutputNormal), viewCellBg(0, 0), "the range select is back")
	assert.Equal(t, getTcellColor(ColorGreen, OutputNormal), viewCellBg(0, 1))
}

func TestHighlightCursorOnlyWithGutterMarks(t *testing.T) {
	v := highlightCursorOnlyView(t)
	v.SetInclusionGutter(true, []bool{true, true, false})
	v.draw(true)

	chr, style := viewCell(0, 0)
	assert.Equal(t, "●", chr)
	assert.Equal(t, getTcellColor(ColorYellow, OutputNormal), style.GetForeground())
	assert.Equal(t, tcell.ColorDefault, style.GetBackground(), "a marked line without the cursor")

	chr, style = viewCell(0, 1)
	assert.Equal(t, "●", chr)
	assert.Equal(t, getTcellColor(ColorGreen, OutputNormal), style.GetBackground(), "a marked cursor line")

	chr, _ = viewCell(0, 2)
	assert.Equal(t, " ", chr)

	assert.True(t, v.LineMarked(0))
	assert.False(t, v.LineMarked(2))
	assert.False(t, v.LineMarked(3))
}

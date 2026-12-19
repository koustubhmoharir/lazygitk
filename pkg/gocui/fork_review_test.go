package gocui

import "testing"

func TestReviewPaintRanges(t *testing.T) {
	line := ReviewLine{Numbers: [2]ColumnRange{{0, 3}, {5, 8}}, Selection: ColumnRange{9, 11}, Marker: 2}
	for _, tc := range []struct {
		x                 int
		ch                string
		current, selected bool
		wantCh            string
		fg, bg            Attribute
	}{
		{0, "1", true, true, "1", ColorBlack | AttrBold, ColorCyan},
		{2, " ", true, true, "▶", ColorBlack | AttrBold, ColorCyan},
		{5, "2", true, true, "2", ColorWhite | AttrBold, ColorBlue},
		{8, "x", true, true, "x", ColorRed, ColorGreen},
		{9, "x", false, false, "x", ColorBlack, ColorCyan},
		{11, "x", false, false, "x", ColorRed, ColorGreen},
		{2, " ", false, false, " ", ColorRed, ColorGreen},
	} {
		ch, fg, bg := line.paint(tc.x, tc.ch, ColorRed, ColorGreen, tc.current, tc.selected)
		if ch != tc.wantCh || fg != tc.fg || bg != tc.bg {
			t.Errorf("x=%d: got %q %v %v; want %q %v %v", tc.x, ch, fg, bg, tc.wantCh, tc.fg, tc.bg)
		}
	}
}

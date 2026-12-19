package filediff

import "testing"

func TestDisplayTabWidth(t *testing.T) {
	for _, tc := range []struct {
		old, new         string
		configured, want int
	}{
		{"", "\tx\n\t\ty\n", 4, 2},
		{"\tx", "  y", 4, 4},
		{"\tx", "\t y", 4, 4},
		{"\tx", "   \nfoo\tbar", 4, 2},
		{"foo\tbar", "", 4, 4},
		{"\tx", "", 8, 8},
	} {
		if got := DisplayTabWidth(tc.configured, SplitLines(tc.old), SplitLines(tc.new)); got != tc.want {
			t.Errorf("%+v: got %d", tc, got)
		}
	}
}

package gui

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/assert"
)

// wrappedInlineReview shows an added line in the inline layout, in a view that wraps it.
func wrappedInlineReview(t *testing.T, text string, width int) *diffReview {
	t.Helper()
	opts := testDiffOptions(filediff.WholeFile)
	opts.Layout = config.DiffLayoutInline
	opts.WrapLines = true
	opts.TabWidth = 4
	rendered, r := renderReview("file.txt", newFilePair("", text+"\n"), opts, indexedAppearance, width, 0, testWork)
	view := gocui.NewView("main", 0, 0, width+1, 40, gocui.OutputNormal)
	view.Wrap, view.Highlight = true, true
	view.SetContentWidth(width)
	_, err := view.Write([]byte(finalText(rendered)))
	assert.NoError(t, err)
	r.view, r.gui, r.Text = view, &Gui{helpers: &helpers.Helpers{}}, true
	return r
}

// clusterAt returns what is drawn in the column of a line of the view.
func clusterAt(line string, column int) string {
	state := -1
	for x := 0; line != ""; {
		var cluster string
		var width int
		cluster, line, width, state = uniseg.FirstGraphemeClusterInString(line, state)
		if x == column {
			return cluster
		}
		x += width
	}
	return " "
}

func TestReviewCaretOnWrappedInlineRows(t *testing.T) {
	const width = 14
	for _, tc := range []struct{ name, text string }{
		{"a break at a space", "alpha beta gamma"},
		{"a break at a hyphen", "abcd-efgh-ijkl-mn"},
		{"a long word after the prefix", "abcdefghijk"},
		{"a long word broken mid-word", "ab cdefghijklmnopqrstuvwxyz"},
		{"a tab", "a\tbcd efgh\tij"},
		{"a wide character", "界界 界界界界界界 x界"},
	} {
		r := wrappedInlineReview(t, tc.text, width)
		lines := r.view.ViewBufferLines()
		for offset := 0; offset < len(tc.text); offset = filediff.ClusterEnd(tc.text, offset) {
			at := filediff.Position{Offset: offset}
			char := tc.text[offset:filediff.ClusterEnd(tc.text, offset)]
			y, x, ok := r.coords(at)
			if !assert.True(t, ok, "%s: offset %d", tc.name, offset) {
				continue
			}
			assert.Less(t, x, width, "%s: offset %d", tc.name, offset)
			drawn := clusterAt(lines[y], x)
			switch char {
			case "\t":
				char = " "
			case " ":
				// The view drops a space that it breaks at, which leaves it no cell of its own when
				// the segment fills the view.
				if drawn != " " && x == width-1 {
					continue
				}
			}
			assert.Equal(t, char, drawn, "%s: offset %d at %d,%d of %q", tc.name, offset, y, x, lines)
			r.editor().MoveTo(filediff.Position{}, false)
			assert.True(t, r.place(y, x, false), "%s: offset %d", tc.name, offset)
			assert.Equal(t, at, r.editor().Caret().Cursor, "%s: cell %d,%d of %q", tc.name, y, x, lines)
		}
	}
}

// From an empty half of a pair, a sideways key goes to the next row that has a line and follows the
// cursor there; Up and Down keep the column.
func TestReviewSidewaysKeyFromAnEmptyHalfRevealsTheCaret(t *testing.T) {
	opts := testDiffOptions(filediff.WholeFile)
	opts.Layout = config.DiffLayoutInline
	for _, tc := range []struct {
		key    gocui.KeyName
		column int
		scroll bool
	}{
		{gocui.KeyEnd, 30, true},
		{gocui.KeyArrowDown, 30, false},
	} {
		rendered, r := renderReview("file.txt", newFilePair("removed\n", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz\n"), opts, indexedAppearance, 20, 0, testWork)
		view := gocui.NewView("main", 0, 0, 21, 10, gocui.OutputNormal)
		view.Highlight = true
		_, err := view.Write([]byte(finalText(rendered)))
		assert.NoError(t, err)
		r.view, r.gui, r.Text = view, &Gui{helpers: &helpers.Helpers{}}, true
		r.Column = tc.column
		view.FocusPoint(0, 0, false)

		assert.True(t, r.key(gocui.NewKey(tc.key, "", gocui.ModNone)))

		assert.Equal(t, 1, view.SelectedLineIdx())
		assert.Equal(t, tc.scroll, view.OriginX() > 0, tc.key)
	}
}

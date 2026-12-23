package gui

import (
	"slices"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/stretchr/testify/assert"
)

func TestReviewNumberRanges(t *testing.T) {
	span := func(start, end int) gocui.ColumnRange { return gocui.ColumnRange{Start: start, End: end} }
	for _, tc := range []struct {
		layout   config.DiffLayout
		old, new string
		want     [][2]gocui.ColumnRange
	}{
		{config.DiffLayoutInline, "same\nold\nremoved\n", "same\nnew\nadded\nextra\n", [][2]gocui.ColumnRange{{span(0, 2), span(2, 4)}, {span(0, 2), {}}, {span(0, 2), {}}, {{}, span(2, 4)}, {{}, span(2, 4)}, {{}, span(2, 4)}}},
		{config.DiffLayoutSideBySide, "same\nold\nremoved\n", "same\nnew\nadded\nextra\n", [][2]gocui.ColumnRange{{span(0, 2), span(40, 42)}, {span(0, 2), span(40, 42)}, {span(0, 2), span(40, 42)}, {{}, span(40, 42)}}},
		{config.DiffLayoutInline, strings.Repeat("x\n", 10), strings.Repeat("x\n", 10), slices.Repeat([][2]gocui.ColumnRange{{span(0, 3), span(3, 6)}}, 10)},
	} {
		opts := testDiffOptions(filediff.WholeFile)
		opts.Layout = tc.layout
		opts.WrapLines = true
		_, r := renderReview("file.txt", tc.old, tc.new, opts, indexedAppearance, 80, 0)
		if len(r.rows) != len(tc.want) {
			t.Fatalf("layout %v: got %d rows want %d", tc.layout, len(r.rows), len(tc.want))
		}
		for i, want := range tc.want {
			if got := r.decoration(i, 0).Numbers; got != want {
				t.Errorf("layout %v row %d: got %v want %v", tc.layout, i, got, want)
			}
		}
	}
}

func TestReviewWalkTabsWideAndWrap(t *testing.T) {
	for _, tc := range []struct {
		layout config.DiffLayout
		width  int
		want   [][2]int
	}{
		{config.DiffLayoutInline, 10, [][2]int{{0, 6}, {0, 7}, {0, 8}, {0, 9}, {1, 0}, {1, 2}}},
		{config.DiffLayoutSideBySide, 15, [][2]int{{0, 10}, {0, 11}, {0, 12}, {0, 13}, {1, 10}, {1, 12}}},
	} {
		opts := testDiffOptions(filediff.WholeFile)
		opts.Layout = tc.layout
		opts.WrapLines = true
		opts.TabWidth = 4
		_, r := renderReview("file.txt", "a\t界b\n", "a\t界b\n", opts, indexedAppearance, tc.width, 0)
		var got [][2]int
		r.walk(filediff.SideNew, 0, func(segment, x int, c editCell) bool {
			if len(got) < 6 {
				got = append(got, [2]int{segment, x})
			}
			return true
		})
		if len(got) != len(tc.want) {
			t.Fatalf("layout %v: got %v", tc.layout, got)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("layout %v cell %d: got %v want %v", tc.layout, i, got[i], tc.want[i])
			}
		}
	}
}

func TestScrolledRunsWideRune(t *testing.T) {
	input := []run{{token: chroma.Token{Value: "a界b"}}}
	for _, tc := range []struct {
		offset int
		want   string
	}{{0, "a界b"}, {1, "界b"}, {2, " b"}, {3, "b"}, {4, ""}} {
		var got string
		for _, piece := range scrolledRuns(input, tc.offset) {
			got += piece.token.Value
		}
		if got != tc.want {
			t.Errorf("offset %d: got %q want %q", tc.offset, got, tc.want)
		}
	}
}

func TestReviewClickTextPosition(t *testing.T) {
	opts := testDiffOptions(filediff.WholeFile)
	opts.Layout = config.DiffLayoutSideBySide
	opts.WrapLines = true
	opts.TabWidth = 4
	rendered, r := renderReview("file.txt", "a\t界b\n", "a\t界b\n", opts, indexedAppearance, 80, 0)
	r.view = renderedView(t, rendered)
	r.click(46, 0, false, false)
	if r.Side != filediff.SideNew || r.editor().Caret().Cursor != (filediff.Position{Line: 0, Offset: 2}) {
		t.Errorf("click on wide character: side %v position %+v", r.Side, r.editor().Caret().Cursor)
	}
}

func TestReviewSwitchSidePairing(t *testing.T) {
	opts := testDiffOptions(filediff.WholeFile)
	opts.Layout = config.DiffLayoutInline
	_, r := renderReview("file.txt", "before\na\nb\nc\nafter\n", "before\nx\ny\nafter\n", opts, indexedAppearance, 80, 0)
	r.Side = filediff.SideOld
	for _, tc := range []struct{ row, want int }{{1, 4}, {2, 5}, {3, 3}, {0, 0}} {
		if got := r.pairedRow(tc.row, filediff.SideNew); got != tc.want {
			t.Errorf("row %d: got %d want %d", tc.row, got, tc.want)
		}
	}
	r.Side = filediff.SideNew
	if got := r.pairedRow(5, filediff.SideOld); got != 2 {
		t.Errorf("reverse pair: got %d", got)
	}
}

func TestReviewSwitchSideSplit(t *testing.T) {
	opts := testDiffOptions(filediff.WholeFile)
	opts.Layout = config.DiffLayoutSideBySide
	rendered, r := renderReview("file.txt", "old\n", "new\n", opts, indexedAppearance, 80, 0)
	r.view = renderedView(t, rendered)
	r.Text = true
	r.wantX, r.Column = 3, 3
	r.pending = &filediff.Caret{}
	r.lastY = 0
	r.switchSide()
	if r.Side != filediff.SideOld || r.wantX != 3 || r.Column != 3 || r.pending != nil || r.lastY != -1 || r.view.SelectedLineIdx() != 0 {
		t.Errorf("unexpected state after switch: %+v", r)
	}
}

func TestReviewKeyCtrlPageKeysHaveNoOperation(t *testing.T) {
	// Ctrl+PageUp and Ctrl+PageDown are the tab keys, so the review does nothing with them.
	assert.Equal(t, editNone, reviewKey(gocui.NewKey(gocui.KeyPgup, "", gocui.ModCtrl)).op)
	assert.Equal(t, editNone, reviewKey(gocui.NewKey(gocui.KeyPgdn, "", gocui.ModCtrl)).op)
	assert.Equal(t, editKey{op: editPageUp}, reviewKey(gocui.NewKey(gocui.KeyPgup, "", gocui.ModNone)))
	assert.Equal(t, editKey{op: editPageDown, extend: true}, reviewKey(gocui.NewKey(gocui.KeyPgdn, "", gocui.ModShift)))
	// A key with no operation is not handled, so it reaches the global command.
	moved, handled := (&Gui{}).moveReadOnly(nil, editKey{})
	assert.False(t, moved)
	assert.False(t, handled)
}

package gui

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/stretchr/testify/assert"
)

func TestBlameReviewSourceColumns(t *testing.T) {
	result := blameTestResult()
	result.Lines[0].Text = "\t界e\u0301\x1b!"
	rows, r := renderBlame(result, "f.txt", 80, indexedAppearance, blameTestFormats, blameTestNow, "not committed", func() {})
	row := blameVisible(strings.Split(finalText(rows), "\n")[0])
	assert.True(t, strings.HasSuffix(row, "  界e\u0301^[!"), row)
	assert.Equal(t, blameBarIndex(row)+3, r.numbers.End)
	// The tab, wide glyph, combining sequence and control notation each
	// represent a single source character.
	for x, off := range []int{0, 0, 1, 1, 4, 7, 7, 8, 9, 9} {
		assert.Equal(t, off, r.at(0, x).Offset, "column %d", x)
	}
	r.view = gocui.NewView("blame", 0, 0, 81, 12, gocui.OutputNormal)
	r.editor.MoveTo(r.at(0, 2), false)
	r.editor.MoveTo(r.at(0, 7), true)
	assert.Equal(t, "界e\u0301\x1b", r.editor.SelectedText())
	d := r.decoration(0, 0, gocui.LineWrapping{})
	assert.Empty(t, d.Numbers)
	assert.Equal(t, gocui.ColumnRange{Start: r.numbers.End + 2, End: r.numbers.End + 7}, d.Selection)

	r.view.SetOriginX(4)
	r.scroll()
	d = r.decoration(0, 0, gocui.LineWrapping{})
	assert.Empty(t, d.Numbers)
	assert.Equal(t, gocui.ColumnRange{Start: r.numbers.End, End: r.numbers.End + 3}, d.Selection)
	x, visible := r.cursor()
	assert.True(t, visible)
	assert.Equal(t, r.numbers.End+3, x)

	r.editor.SelectAll()
	assert.Equal(t, "\t界e\u0301\x1b!\ntwo\nthree\nfour\nfive\nsix", r.editor.SelectedText())
	assert.Equal(t, filediff.Position{Line: 5, Offset: 3}, r.editor.Caret().Cursor)
	r.Clear()
	assert.False(t, r.Selected())
}

func TestBlameReviewScrollAndRestore(t *testing.T) {
	result := blameTestResult()
	result.Lines[0].Text = strings.Repeat("a", 80)
	_, r := renderBlame(result, "f.txt", 40, indexedAppearance, blameTestFormats, blameTestNow, "not committed", func() {})
	r.view = gocui.NewView("blame", 0, 0, 41, 12, gocui.OutputNormal)
	r.wantX = 60
	r.FollowLine()
	assert.Positive(t, r.view.OriginX())
	x, visible := r.cursor()
	assert.True(t, visible)
	assert.Equal(t, r.view.InnerWidth()-1, x)
	r.view.SetCursorY(1)
	r.FollowLine()
	assert.Equal(t, 3, r.editor.Caret().Cursor.Offset)
	r.view.SetCursorY(0)
	r.FollowLine()
	assert.Equal(t, 60, r.editor.Caret().Cursor.Offset)
}

func TestBlameReviewCtrlPageKeysAreNotHandled(t *testing.T) {
	// Blame shares the review's keys, so Ctrl+PageUp and Ctrl+PageDown reach the global tab command.
	r := &blameReview{gui: &Gui{}}
	assert.False(t, r.key(gocui.NewKey(gocui.KeyPgup, "", gocui.ModCtrl)))
	assert.False(t, r.key(gocui.NewKey(gocui.KeyPgdn, "", gocui.ModCtrl)))
}

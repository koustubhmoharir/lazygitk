package gui

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/stretchr/testify/assert"
)

// missingDoc is a file that does not exist on its side.
var missingDoc = filediff.Document{}

// caretCase is a table case: the screen place of a cursor on the active side.
type caretCase struct {
	name       string
	old, new   filediff.Document
	editable   [2]bool
	layout     config.DiffLayout
	width      int
	tabWidth   int
	active     filediff.Side
	cursor     filediff.Position
	wantLine   int
	wantColumn int
}

var inlineEditable = [2]bool{false, true}

func TestEditCaretIsOnTheScreenAtTheRightPlace(t *testing.T) {
	cases := []caretCase{
		{
			name: "a tab takes the columns to its next stop", old: testDoc("x\n"), new: testDoc("a\tb\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, tabWidth: 4, active: filediff.SideNew,
			cursor: at(0, 1), wantLine: 1, wantColumn: 7,
		},
		{
			name: "a position after a tab is past its spaces", old: testDoc("x\n"), new: testDoc("a\tb\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, tabWidth: 4, active: filediff.SideNew,
			cursor: at(0, 2), wantLine: 1, wantColumn: 10,
		},
		{
			name: "the end of the text is after the last character", old: testDoc("x\n"), new: testDoc("a\tb\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, tabWidth: 4, active: filediff.SideNew,
			cursor: at(0, 3), wantLine: 1, wantColumn: 11,
		},
		{
			name: "a control character is drawn in caret notation", old: testDoc("x\n"), new: testDoc("a\x01b\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, tabWidth: 4, active: filediff.SideNew,
			cursor: at(0, 2), wantLine: 1, wantColumn: 9,
		},
		{
			name: "a wide character takes two columns", old: testDoc("x\n"), new: testDoc("a中b\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, tabWidth: 4, active: filediff.SideNew,
			cursor: at(0, 4), wantLine: 1, wantColumn: 9,
		},
		{
			name: "a combining mark stays with its character", old: testDoc("x\n"), new: testDoc("e\u0301b\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, tabWidth: 4, active: filediff.SideNew,
			cursor: at(0, 3), wantLine: 1, wantColumn: 7,
		},
		{
			name: "a wrap point is at the start of the next screen line", old: missingDoc, new: testDoc("abcdefgh\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 10, tabWidth: 4, active: filediff.SideNew,
			cursor: at(0, 4), wantLine: 1, wantColumn: 6,
		},
		{
			name: "a position inside a wrapped line is on its screen line", old: missingDoc, new: testDoc("abcdefgh\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 10, tabWidth: 4, active: filediff.SideNew,
			cursor: at(0, 7), wantLine: 1, wantColumn: 9,
		},
		{
			name: "the end of a wrapped line is on the screen line after it", old: missingDoc, new: testDoc("abcdefgh\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 10, tabWidth: 4, active: filediff.SideNew,
			cursor: at(0, 8), wantLine: 2, wantColumn: 6,
		},
		{
			name: "a line that exactly fills the width has its end on the next screen line", old: missingDoc, new: testDoc("abcd\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 10, tabWidth: 4, active: filediff.SideNew,
			cursor: at(0, 4), wantLine: 1, wantColumn: 6,
		},
		{
			name: "CRLF is a line break, not a character", old: missingDoc, new: testDoc("a\r\nb\r\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, tabWidth: 4, active: filediff.SideNew,
			cursor: at(1, 0), wantLine: 1, wantColumn: 6,
		},
		{
			name: "the empty line after the last line break has a row", old: missingDoc, new: testDoc("a\nb\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, tabWidth: 4, active: filediff.SideNew,
			cursor: at(2, 0), wantLine: 2, wantColumn: 6,
		},
		{
			name: "a missing file has a line the cursor can be on", old: missingDoc, new: missingDoc,
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, tabWidth: 4, active: filediff.SideNew,
			cursor: at(0, 0), wantLine: 0, wantColumn: 6,
		},
		{
			name: "an empty file has a line the cursor can be on", old: missingDoc, new: testDoc(""),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, tabWidth: 4, active: filediff.SideNew,
			cursor: at(0, 0), wantLine: 0, wantColumn: 6,
		},
		{
			name: "side by side, a line without the other side's line is in its own column", old: testDoc("a\n"), new: testDoc("a\nb\n"),
			editable: inlineEditable, layout: config.DiffLayoutSideBySide, width: 20, tabWidth: 4, active: filediff.SideNew,
			cursor: at(1, 0), wantLine: 1, wantColumn: 12,
		},
		{
			name: "side by side, the empty line after the last break is in the new column", old: testDoc("a\n"), new: testDoc("a\nb\n"),
			editable: inlineEditable, layout: config.DiffLayoutSideBySide, width: 20, tabWidth: 4, active: filediff.SideNew,
			cursor: at(2, 0), wantLine: 2, wantColumn: 12,
		},
		{
			name: "side by side, the old side is the left column when it is active", old: testDoc("a\nb\n"), new: testDoc("a\nc\n"),
			editable: [2]bool{true, true}, layout: config.DiffLayoutSideBySide, width: 30, tabWidth: 4, active: filediff.SideOld,
			cursor: at(1, 0), wantLine: 1, wantColumn: 2,
		},
		{
			name: "side by side, the new side's column starts after the bar", old: testDoc("a\nb\n"), new: testDoc("a\nc\n"),
			editable: [2]bool{true, true}, layout: config.DiffLayoutSideBySide, width: 30, tabWidth: 4, active: filediff.SideNew,
			cursor: at(2, 0), wantLine: 2, wantColumn: 17,
		},
		{
			name: "inline, a cursor on the line after a removed one is below the removed row", old: testDoc("a\nb\nc\n"), new: testDoc("a\nc\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, tabWidth: 4, active: filediff.SideNew,
			cursor: at(1, 0), wantLine: 2, wantColumn: 6,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := newTestEditLayout(c.old, c.new, c.editable, c.layout, c.width, c.tabWidth, c.active)
			line, column, ok := l.caretAt(c.cursor)
			assert.True(t, ok)
			assert.Equal(t, c.wantLine, line, "screen line")
			assert.Equal(t, c.wantColumn, column, "column")
		})
	}
}

// clickCase is a table case: the position that a click on the screen lands on.
type clickCase struct {
	name     string
	old, new filediff.Document
	editable [2]bool
	layout   config.DiffLayout
	width    int
	active   filediff.Side
	line, x  int
	side     filediff.Side
	position filediff.Position
	ok       bool
}

func TestEditClickLandsOnTheRightPosition(t *testing.T) {
	cases := []clickCase{
		{
			name: "past the end of a line gives its end", old: missingDoc, new: testDoc("ab\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, active: filediff.SideNew,
			line: 0, x: 25, side: filediff.SideNew, position: at(0, 2), ok: true,
		},
		{
			name: "a click on the numbers is the start of the text", old: missingDoc, new: testDoc("ab\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, active: filediff.SideNew,
			line: 0, x: 1, side: filediff.SideNew, position: at(0, 0), ok: true,
		},
		{
			name: "a click on a wide character lands on it", old: missingDoc, new: testDoc("a中b\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, active: filediff.SideNew,
			line: 0, x: 8, side: filediff.SideNew, position: at(0, 1), ok: true,
		},
		{
			name: "a click on a tab's space lands on the tab", old: missingDoc, new: testDoc("a\tb\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, active: filediff.SideNew,
			line: 0, x: 9, side: filediff.SideNew, position: at(0, 1), ok: true,
		},
		{
			name: "past the end of a wrapped screen line gives the wrap point", old: missingDoc, new: testDoc("abcdefgh\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 10, active: filediff.SideNew,
			line: 0, x: 15, side: filediff.SideNew, position: at(0, 4), ok: true,
		},
		{
			name: "past the end of the last screen line gives the end of the line", old: missingDoc, new: testDoc("abcdefgh\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 10, active: filediff.SideNew,
			line: 2, x: 15, side: filediff.SideNew, position: at(0, 8), ok: true,
		},
		{
			name: "a click on the empty line after the last break", old: missingDoc, new: testDoc("a\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, active: filediff.SideNew,
			line: 1, x: 6, side: filediff.SideNew, position: at(1, 0), ok: true,
		},
		{
			name: "side by side, a click on the old column of a line without one goes to the nearest old line", old: testDoc("a\n"), new: testDoc("a\nb\n"),
			editable: inlineEditable, layout: config.DiffLayoutSideBySide, width: 20, active: filediff.SideNew,
			line: 1, x: 3, side: filediff.SideOld, position: at(0, 1), ok: true,
		},
		{
			name: "side by side, a click on the bar is nothing", old: testDoc("a\n"), new: testDoc("a\nb\n"),
			editable: inlineEditable, layout: config.DiffLayoutSideBySide, width: 20, active: filediff.SideNew,
			line: 2, x: 9, ok: false,
		},
		{
			name: "inline, a removed line gives the nearest line of the side being edited", old: testDoc("a\nb\nc\nd\n"), new: testDoc("a\nd\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, active: filediff.SideNew,
			line: 1, x: 6, side: filediff.SideNew, position: at(0, 0), ok: true,
		},
		{
			name: "inline, a removed line with a line of the side below it takes the line below", old: testDoc("a\nb\nc\nd\n"), new: testDoc("a\nd\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, active: filediff.SideNew,
			line: 2, x: 6, side: filediff.SideNew, position: at(1, 0), ok: true,
		},
		{
			name: "inline, a click on the other side's removed line is the editable side", old: testDoc("a\nb\n"), new: testDoc("a\nc\n"),
			editable: inlineEditable, layout: config.DiffLayoutInline, width: 30, active: filediff.SideNew,
			line: 1, x: 6, side: filediff.SideNew, position: at(1, 0), ok: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := newTestEditLayout(c.old, c.new, c.editable, c.layout, c.width, 4, c.active)
			side, position, ok := l.positionAt(c.line, c.x)
			assert.Equal(t, c.ok, ok)
			if !c.ok {
				return
			}
			assert.Equal(t, c.side, side)
			assert.Equal(t, c.position, position)
		})
	}
}

func TestEditMoveScreenLinesSkipsTheOtherSidesRows(t *testing.T) {
	l := newTestEditLayout(testDoc("a\nb\nc\n"), testDoc("a\nX\nc\n"), inlineEditable, config.DiffLayoutInline, 30, 4, filediff.SideNew)
	// Screen lines: a, the removed b, the added X, c, then the empty line after the last break.
	x := 6
	p, ok := l.moveScreen(at(1, 0), x, -1)
	assert.True(t, ok)
	assert.Equal(t, at(0, 0), p, "up skips the removed line")
	p, ok = l.moveScreen(at(0, 0), x, 1)
	assert.True(t, ok)
	assert.Equal(t, at(1, 0), p, "down skips the removed line")
	p, ok = l.moveScreen(at(1, 0), x, 2)
	assert.True(t, ok)
	assert.Equal(t, at(3, 0), p, "two lines down from the added line is the empty line after the last break")
	_, ok = l.moveScreen(at(3, 0), x, 1)
	assert.False(t, ok, "the caret cannot move past the last line")
}

func TestEditMoveScreenLinesWalksWrappedLinesKeepingTheColumn(t *testing.T) {
	// The text is four columns wide after the six columns of numbers. Its first line wraps onto three
	// screen lines, and its second line is one.
	l := newTestEditLayout(missingDoc, testDoc("abcdefgh\nz\n"), inlineEditable, config.DiffLayoutInline, 10, 4, filediff.SideNew)
	x := 7
	p, ok := l.moveScreen(at(0, 1), x, 1)
	assert.True(t, ok)
	assert.Equal(t, at(0, 5), p, "the column is kept on the wrapped line")
	p, ok = l.moveScreen(at(0, 5), x, 1)
	assert.True(t, ok)
	assert.Equal(t, at(0, 8), p, "the next screen line holds only the end of the line")
	p, ok = l.moveScreen(at(0, 8), x, 1)
	assert.True(t, ok)
	assert.Equal(t, at(1, 1), p, "a line shorter than the column takes the cursor to its end")
}

func TestEditMoveScreenLinesByAPageMovesThatManyLines(t *testing.T) {
	l := newTestEditLayout(missingDoc, testDoc("a\nb\nc\nd\ne\n"), inlineEditable, config.DiffLayoutInline, 30, 4, filediff.SideNew)
	p, ok := l.moveScreen(at(0, 0), 6, 3)
	assert.True(t, ok)
	assert.Equal(t, at(3, 0), p)
	p, ok = l.moveScreen(at(3, 0), 6, -10)
	assert.True(t, ok)
	assert.Equal(t, at(0, 0), p, "a page past the top stops at the first line")
}

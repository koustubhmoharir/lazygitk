package gui

import (
	"slices"
	"sync/atomic"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
)

// Blame has one screen row per source line. Only the source goes into the
// editor, so moving or copying across rows never picks up attribution.
type blameReview struct {
	gui  *Gui
	view *gocui.View
	// path and language are the file of the blame and the language its text is coloured as (see
	// context.BlameReview.SyntaxFile).
	path       string
	language   highlight.FileLanguage
	editor     *filediff.TextEditor
	lines      []filediff.Line
	numbers    gocui.ColumnRange
	tab, wantX int
	caretX     int // Source column, independent of gocui’s search origin.
	// closed ends the tokenising of the blame's lines.
	closed *atomic.Bool
}

// SyntaxFile returns the file of the blame and the language its text is coloured as.
func (r *blameReview) SyntaxFile() (string, highlight.FileLanguage) {
	return r.path, r.language
}

func (gui *Gui) installBlameReview(view *gocui.View, r *blameReview) {
	pane := gui.State.Contexts.Blame
	old, _ := pane.Review.(*blameReview)
	if r == nil || pane.Result() == nil {
		if r != nil {
			// The blame was left while it loaded.
			r.Close()
		}
		pane.ClearReview()
		return
	}
	if old != nil {
		old.Close()
	}
	r.gui, r.view = gui, view
	view.FixedColumns = r.numbers.End
	view.ReviewLine, view.ReviewKey, view.ReviewCaret = r.decoration, r.key, r.cursor
	pane.Review = r
	frame, _ := pane.Stack().Top()
	r.wantX = frame.Column
	// A resize repaints the same source. Keep both ends of a selection
	// when the displayed text hasn't changed.
	if old != nil && old.Selected() && old.editor.Caret().Cursor.Line == view.SelectedLineIdx() && slices.Equal(old.lines, r.lines) {
		r.editor = old.editor
		r.scroll()
	} else {
		r.FollowLine()
	}
}

func (r *blameReview) Close() { r.closed.Store(true) }

func (r *blameReview) Selected() bool { return r.editor.Selected() }

func (r *blameReview) Clear() {
	r.editor.MoveTo(r.editor.Caret().Cursor, false)
}

func (r *blameReview) source(line int) lineSource {
	return lineSource{text: r.lines[line].Text, tabWidth: r.tab}
}

func (r *blameReview) at(line, col int) filediff.Position {
	p := filediff.Position{Line: line}
	r.source(line).walkCells(func(c editCell) bool {
		p.Offset = c.offset
		col -= c.width
		return col >= 0
	})
	return p
}

func (r *blameReview) column(p filediff.Position) int {
	x := 0
	r.source(p.Line).walkCells(func(c editCell) bool {
		if c.offset >= p.Offset {
			return false
		}
		x += c.width
		return true
	})
	return x
}

func (r *blameReview) cursor() (int, bool) {
	x := r.caretX - r.view.OriginX()
	return r.numbers.End + x, x >= 0
}

func (r *blameReview) scroll() {
	x := r.column(r.editor.Caret().Cursor)
	width := max(1, r.view.InnerWidth()-r.numbers.End)
	r.view.SetOriginX(max(x-width+1, min(x, r.view.OriginX())))
	// The review caret is independent of the row cursor. Using it as
	// gocui's search origin would skip the current match on confirmation.
	r.caretX = x
}

func (r *blameReview) FollowLine() {
	line := min(max(0, r.view.SelectedLineIdx()), len(r.lines)-1)
	r.editor.MoveTo(r.at(line, r.wantX), false)
	r.scroll()
}

func (r *blameReview) reveal(vertical bool) {
	p := r.editor.Caret().Cursor
	r.view.FocusPoint(0, p.Line, true)
	r.scroll()
	if !vertical {
		r.wantX = r.caretX
		r.gui.State.Contexts.Blame.Stack().SetColumn(r.wantX)
	}
	r.gui.helpers.Blame.UpdateSubtitle()
}

func (r *blameReview) key(key gocui.Key) bool {
	op := reviewKey(key)
	switch op.op {
	case editDown, editUp, editPageDown, editPageUp:
		delta := 1
		if op.op == editPageDown || op.op == editPageUp {
			delta = max(1, r.view.InnerHeight()-1)
		}
		if op.op == editUp || op.op == editPageUp {
			delta = -delta
		}
		line := min(max(0, r.view.SelectedLineIdx()+delta), len(r.lines)-1)
		r.editor.MoveTo(r.at(line, r.wantX), op.extend)
		r.reveal(true)
	default:
		if moved, handled := r.gui.moveReadOnly(r.editor, op); !moved {
			return handled
		}
		r.reveal(false)
	}
	return true
}

func (r *blameReview) Click(x, y int, extend, double bool) {
	// gocui has already moved the row cursor, even for a click in the
	// empty space below the source. Keep both cursors on a real row.
	y = min(max(0, y), len(r.lines)-1)
	col := x - r.numbers.End
	if col < 0 {
		col = r.wantX
	}
	p := r.at(y, col)
	if double && x >= r.numbers.End {
		r.editor.SelectWordAt(p)
	} else {
		r.editor.MoveTo(p, extend)
	}
	r.reveal(x < r.numbers.End)
}

func (r *blameReview) decoration(line, _ int, _ gocui.LineWrapping) gocui.ReviewLine {
	d := gocui.ReviewLine{}
	start, end, ok := r.editor.Caret().Range()
	if !ok || line < start.Line || line > end.Line {
		return d
	}
	base := r.numbers.End - r.view.OriginX()
	left := r.numbers.End
	var right int
	if line == start.Line {
		left = max(left, base+r.column(start))
	}
	if line == end.Line {
		right = base + r.column(end)
	} else {
		// Include the newline when the selection continues on another row.
		right = base + r.column(filediff.Position{Line: line, Offset: len(r.lines[line].Text)}) + 1
	}
	d.Selection = gocui.ColumnRange{Start: left, End: right}
	return d
}

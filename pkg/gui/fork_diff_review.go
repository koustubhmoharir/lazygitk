package gui

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Each buffer line retains the actual source indices. In particular a removal's
// OSC new-line number is a patch location, not a line present on the right.
type reviewRow struct {
	filediff.Row
	segment int
}

type diffReview struct {
	context.DiffReview
	gui                *Gui
	pane               *context.MainContext
	view               *gocui.View
	rows               []reviewRow
	lines              [2][]filediff.Line
	buffers            [2][]int // first displayed buffer line of each source line, -1 if folded
	editors            [2]*filediff.TextEditor
	width, tab, gutter int
	wrap               bool
	digits             [2]int
	wantX              int
	lastY              int
	lastSide           filediff.Side
	pending            *filediff.Caret
	offset, limit      int
}

func renderReview(path, old, newText string, opts types.FileDiffOptions, appearance fileHighlightAppearance, width, offset int) (string, *diffReview) {
	d, blocks := newFileDiff(path, old, newText, opts, appearance)
	r := &diffReview{
		width: width, tab: max(1, d.tabWidth), wrap: opts.WrapLines,

		digits: [2]int{d.oldWidth, d.newWidth},
		lines:  [2][]filediff.Line{d.old.lines, d.new.lines},
		lastY:  -1,
	}
	r.Split = types.SplitDiff(opts.Layout, width, opts.WrapLines)
	r.Path = path
	r.Side = filediff.SideNew
	if opts.ActiveSide != nil {
		r.Side = *opts.ActiveSide
	}
	for i, lines := range r.lines {
		r.buffers[i] = filledInts(len(lines), -1)
		r.editors[i] = filediff.NewTextEditor(filediff.NewBuffer(filediff.Document{Lines: lines, Exists: true}), r.tab)
	}
	if r.Split {
		d.columnWidth = types.ColumnWidthOf(width)
		if !r.wrap {
			d.scroll = offset
			r.offset = offset
		}
	}
	rows := filediff.BuildRows(blocks, len(d.old.lines), len(d.new.lines), filediff.RowOptions{SideBySide: r.Split, Context: opts.Context})
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.Old >= 0 {
			r.buffers[0][row.Old] = len(out)
		}
		if row.New >= 0 {
			r.buffers[1][row.New] = len(out)
		}
		if r.Split {
			for i, s := range d.drawSideBySideRow(row) {
				out = append(out, s)
				r.rows = append(r.rows, reviewRow{row, i})
			}
		} else {
			out = append(out, d.drawRow(row))
			r.rows = append(r.rows, reviewRow{row, 0})
		}
	}
	r.limit = d.maxScroll
	return strings.Join(out, "\n"), r
}

func (gui *Gui) installReview(view *gocui.View, r *diffReview) {
	pane := gui.mainContextForView(view)
	if pane == nil {
		return
	}
	old := pane.Review
	pane.Review = nil
	view.ReviewLine, view.ReviewKey, view.ReviewCaret = nil, nil, nil
	if r == nil {
		return
	}
	r.gui, r.pane, r.view = gui, pane, view
	r.gutter = view.InnerWidth() - r.width
	r.Text = pane.PreferText
	r.Toggle, r.Clear, r.Block, r.Click, r.Position, r.Restore = r.toggle, r.clear, r.block, r.click, r.position, r.restore

	r.Resize = func(width int) {
		if !r.Split {
			if c, ok := r.caret(); r.Text && ok {
				r.pending = &c
			}
			r.width = width
			r.gutter = view.InnerWidth() - width
		}
	}
	r.SwitchSide = r.switchSide
	r.Caret = r.caret
	r.Scroll = r.offset
	if old != nil && old.Path == r.Path && old.Comparison == r.Comparison {
		r.Side = old.Side
		r.wantX, r.Column = old.Column, old.Column
		r.BlockAnchor = old.BlockAnchor
		// Screen rows may move when switching layouts or wrapping. Preserve the
		// source positions and map them only once the new view lines exist.
		if r.Text && view.Highlight && old.Caret != nil {
			if caret, ok := old.Caret(); ok {
				r.pending = &caret
			}
		}
	}
	pane.Review = &r.DiffReview
	view.ReviewLine, view.ReviewKey, view.ReviewCaret = r.decoration, r.key, r.cursor
}

func (r *diffReview) number(s filediff.Side) gocui.ColumnRange {
	start := 0
	if s == filediff.SideNew {
		start = r.digits[0] + 1
		if r.Split {
			start = types.ColumnWidthOf(r.width) + 1
		}
	}
	return gocui.ColumnRange{Start: start, End: start + r.digits[s] + 1}
}

func (r *diffReview) textBounds(s filediff.Side) (int, int) {
	if !r.Split {
		return r.digits[0] + r.digits[1] + 4, r.width
	}
	n := r.number(s)
	w := types.ColumnWidthOf(r.width)
	if !numbersFit(w, r.digits[s]) {
		return n.Start, n.Start + w
	}
	return n.End, n.Start + w
}

// walk lays out the source graphemes just as the editor does. The inline view
// wraps the entire row, whereas each split column repeats its own gutter.
func (r *diffReview) walk(s filediff.Side, line int, fn func(segment, x int, c editCell) bool) {
	if line < 0 || line >= len(r.lines[s]) {
		return
	}
	src := lineSource{text: r.lines[s][line].Text, tabWidth: r.tab}
	start, end := r.textBounds(s)
	x, segment := start, 0
	src.walkCells(func(c editCell) bool {
		if r.wrap && x+c.width > end && c.kind != cellBreak {
			segment++
			x = 0
			if r.Split {
				x = start
			}
		}
		pos := x - r.offset
		if !r.Split && !r.wrap {
			pos -= r.view.OriginX()
		}
		if c.kind == cellBreak && (r.wrap || r.Split && r.offset >= r.limit) {
			pos = min(pos, end-1)
		}
		if !fn(segment, pos, c) {
			return false
		}
		x += c.width
		return true
	})
}

func (r *diffReview) decoration(buffer, segment int) gocui.ReviewLine {
	d := gocui.ReviewLine{Marker: -1}
	if buffer < 0 || buffer >= len(r.rows) {
		return d
	}
	row := r.rows[buffer]
	if row.Kind == filediff.RowFold {
		return d
	}
	if segment == 0 {
		for _, s := range []filediff.Side{filediff.SideOld, filediff.SideNew} {
			if lineOfSide(row.Row, s) < 0 || r.Split && !numbersFit(types.ColumnWidthOf(r.width), r.digits[s]) {
				continue
			}
			n := r.number(s)
			if !r.Split && !r.wrap {
				n.Start -= r.view.OriginX()
				n.End -= r.view.OriginX()
			}
			d.Numbers[s] = n
			if r.Side == s || lineOfSide(row.Row, r.Side) < 0 {
				d.Marker = n.End - 1
			}
		}
	}
	if !r.Text {
		return d
	}
	start, end, ok := r.editor().Caret().Range()
	line := lineOfSide(row.Row, r.Side)
	if !ok || line < start.Line || line > end.Line {
		return d
	}
	left, right := r.textBounds(r.Side)
	if !r.Split && !r.wrap {
		left -= r.view.OriginX()
	}
	if !r.Split && segment > 0 {
		left = 0
	}
	r.walk(r.Side, line, func(k, x int, c editCell) bool {
		if k > segment+row.segment {
			return false
		}
		if k == segment+row.segment && (line > start.Line || c.offset >= start.Offset) && (line < end.Line || c.offset < end.Offset) && x >= left && x < right {
			if d.Selection.End == 0 {
				d.Selection.Start = x
			}
			d.Selection.End = x + c.width
		}
		return true
	})
	return d
}

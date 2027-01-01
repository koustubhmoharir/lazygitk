package gui

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Each buffer line retains the actual source indices. In particular a removal's
// OSC new-line number is a patch location, not a line present on the right.
type reviewRow struct {
	filediff.Row
	segment int
}

// diffReview is the review of one file's diff, or of a block of plain text. Its DiffReview is what
// the controllers see; in a commit's page every block shares the page's (see pageReview).
type diffReview struct {
	*context.DiffReview
	// language is the language of the file whose rows these are (see context.DiffReview.Language).
	language highlight.FileLanguage
	// first is the buffer line of the view that rows[0] is on.
	first int
	// plain says that the rows are text without line numbers and sides.
	plain bool
	// owner returns the review whose rows the view line y is among, for a move to it, and nil when
	// the cursor can't go there. It is nil for a review that has the whole view.
	owner func(y int, extend bool) *diffReview
	// scrollLimit is how far the columns can be scrolled sideways, when that is more than limit.
	scrollLimit        *int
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
	lastY              int
	lastSide           filediff.Side
	pending            *filediff.Caret
	offset, limit      int
	// occurrenceText is the text whose occurrences the review shows, and stops are those of its rows
	// (see occurrenceStops).
	occurrenceText string
	stops          []reviewStop
}

// drawnRows is one file's diff laid out as lines of text, with what each line shows, so that a review
// can be attached to it: the single-file view attaches one to the whole buffer, and a commit's page
// draws a file's rows among others.
type drawnRows struct {
	// lines are the screen lines, each starting with its records. They are drawn as they are read.
	lines *lazyRows
	// rows is what each of lines shows.
	rows []reviewRow
	// buffers is the first of lines that shows each source line of each side, -1 if folded.
	buffers [2][]int
	diff    *inlineDiff
	split   bool
	// offset and limit are the horizontal scroll of the columns, and its largest value.
	offset, limit int
}

// syntaxWork is how the tokenising of a render's files belongs to the render: it goes on until stopped, and
// arrived is called each time that it has more tokens. Both are called on its own goroutines.
type syntaxWork struct {
	stopped func() bool
	arrived func()
}

// drawFileRows lays out the rows of the diff of two files to width. The escapes are the
// caller's, so that the files of one page share them, and belong to the goroutine that reads the lines.
func drawFileRows(path string, pair filePair, opts types.FileDiffOptions, appearance fileHighlightAppearance, width, offset int, escapes *escapeMemo, work syntaxWork) drawnRows {
	d, blocks := newFileDiff(path, pair, opts, appearance)
	d.escapes = escapes
	drawn := drawnRows{diff: d, split: types.SplitDiff(opts.Layout, width, opts.WrapLines)}
	for i, lines := range [2][]filediff.Line{d.old.lines, d.new.lines} {
		drawn.buffers[i] = filledInts(len(lines), -1)
	}
	if drawn.split {
		d.columnWidth = types.ColumnWidthOf(width)
		if !opts.WrapLines {
			d.scroll = offset
			drawn.offset = offset
		}
	}
	rows := filediff.BuildRows(blocks, len(d.old.lines), len(d.new.lines), filediff.RowOptions{SideBySide: drawn.split, Context: opts.Context})
	drawn.rows = make([]reviewRow, 0, len(rows))
	for _, row := range rows {
		if row.Old >= 0 {
			drawn.buffers[0][row.Old] = len(drawn.rows)
		}
		if row.New >= 0 {
			drawn.buffers[1][row.New] = len(drawn.rows)
		}
		height := 1
		if drawn.split {
			var overflow int
			height, overflow = d.measureRow(row)
			drawn.limit = max(drawn.limit, overflow)
		}
		for i := range height {
			drawn.rows = append(drawn.rows, reviewRow{row, i})
		}
	}

	onUI := *d
	onUI.escapes = newEscapeMemo()
	drawn.lines = newLazyRows(rowSource{
		count:    len(drawn.rows),
		draw:     drawn.drawer(d),
		drawOnUI: drawn.drawer(&onUI),
		final:    func(i int) bool { return d.hasSyntax(drawn.rows[i].Row, drawn.split) },
		wait:     d.startSyntax(drawn.rows, drawn.split, work.stopped, work.arrived),
	})
	return drawn
}

// drawer returns the drawing of the lines with d. The lines of a row are drawn at once, and read one after the
// other, so the last row drawn is kept until its colours change.
func (drawn drawnRows) drawer(d *inlineDiff) func(i int, alone bool) string {
	first, last, lastFinal := -1, []string(nil), false
	return func(i int, alone bool) string {
		d.alone = alone
		row := drawn.rows[i]
		if !drawn.split {
			return d.drawRow(row.Row)
		}
		final := d.hasSyntax(row.Row, true)
		if first != i-row.segment || row.segment == 0 || final != lastFinal {
			first, last, lastFinal = i-row.segment, d.drawSideBySideRow(row.Row), final
		}
		return last[row.segment]
	}
}

// renderReview returns the lines of a file's diff, for the view to read, and the review of them.
func renderReview(path string, pair filePair, opts types.FileDiffOptions, appearance fileHighlightAppearance, width, offset int, work syntaxWork) (*lazyRows, *diffReview) {
	drawn := drawFileRows(path, pair, opts, appearance, width, offset, newEscapeMemo(), work)
	state := &context.DiffReview{Split: drawn.split, Path: path, Side: filediff.SideNew}
	if opts.ActiveSide != nil {
		state.Side = *opts.ActiveSide
	}
	return drawn.lines, newDiffReview(state, drawn, opts, width)
}

// newDiffReview returns the review of the drawn rows.
func newDiffReview(state *context.DiffReview, drawn drawnRows, opts types.FileDiffOptions, width int) *diffReview {
	d := drawn.diff
	r := &diffReview{
		DiffReview: state,
		width:      width, tab: d.tabWidth, wrap: opts.WrapLines,

		digits:  [2]int{d.oldWidth, d.newWidth},
		lines:   [2][]filediff.Line{d.old.lines, d.new.lines},
		rows:    drawn.rows,
		buffers: drawn.buffers,
		offset:  drawn.offset,
		limit:   drawn.limit,
		lastY:   -1,
	}
	r.makeEditors()
	// Fork: the file's language is what the rows were drawn with (see highlight.FileLanguage).
	r.language = d.language
	state.Language = func(path string) (highlight.FileLanguage, bool) { return r.language, path == d.path }
	return r
}

func (r *diffReview) makeEditors() {
	for i, lines := range r.lines {
		r.editors[i] = filediff.NewTextEditor(filediff.NewBuffer(filediff.Document{Lines: lines, Exists: true}), r.tab)
	}
}

// split reports whether the rows are in two columns.
func (r *diffReview) split() bool { return r.Split && !r.plain }

func (gui *Gui) installReview(view *gocui.View, r *diffReview) {
	// Fork: the occurrences of the text filter belong to the review that is shown (see
	// fork_commit_view_occurrences.go).
	view.ClearOccurrences()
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
	if len(r.stops) > 0 {
		view.SetOccurrences(r.occurrenceText, occurrenceView(r.first, r.stops))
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
		r.Column = old.Column
		r.BlockAnchor = old.BlockAnchor
		// Screen rows may move when switching layouts or wrapping. Preserve the
		// source positions and map them only once the new view lines exist.
		if r.Text && view.Highlight && old.Caret != nil {
			if caret, ok := old.Caret(); ok {
				r.pending = &caret
			}
		}
	}
	pane.Review = r.DiffReview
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
	if r.plain {
		return 0, r.width
	}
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
func (r *diffReview) walk(s filediff.Side, line int, wrapping gocui.LineWrapping, fn func(segment, x int, c editCell) bool) {
	if line < 0 || line >= len(r.lines[s]) {
		return
	}
	src := lineSource{text: r.lines[s][line].Text, tabWidth: r.tab}
	if r.wrap && !r.split() {
		start, _ := r.textBounds(s)
		walkViewWrapped(src, start, wrapping, fn)
		return
	}
	start, end := r.textBounds(s)
	x, segment := start, 0
	src.walkCells(func(c editCell) bool {
		if r.wrap && c.width > end-start {
			c.text, c.width = ellipsisCell, 1
		}
		if r.wrap && x+c.width > end && c.kind != cellBreak {
			segment++
			x = 0
			if r.split() {
				x = start
			}
		}
		pos := x - r.offset
		if !r.split() && !r.wrap {
			pos -= r.view.OriginX()
		}
		if c.kind == cellBreak && (r.wrap || r.split() && r.offset >= r.limit) {
			pos = min(pos, end-1)
		}
		if !fn(segment, pos, c) {
			return false
		}
		x += c.width
		return true
	})
}

func (r *diffReview) decoration(buffer, segment int, wrapping gocui.LineWrapping) gocui.ReviewLine {
	d := gocui.ReviewLine{Marker: -1}
	buffer -= r.first
	if buffer < 0 || buffer >= len(r.rows) {
		return d
	}
	row := r.rows[buffer]
	if row.Kind == filediff.RowFold {
		return d
	}
	// Text without numbers has the view's own highlight for its row.
	d.Plain = r.plain && !r.Text
	if segment == 0 && !r.plain {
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
	if !r.split() && !r.wrap {
		left -= r.view.OriginX()
	}
	if !r.split() && segment > 0 {
		left = 0
	}
	r.walk(r.Side, line, wrapping, func(k, x int, c editCell) bool {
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

// walkViewWrapped is walk for a row that the view wraps: src is what follows the column start of
// the row. A cell of a space that the view dropped is at the end of the segment before it, within
// the view's width.
func walkViewWrapped(src lineSource, start int, wrapping gocui.LineWrapping, fn func(segment, x int, c editCell) bool) {
	column, segment := start, 0
	src.walkCells(func(c editCell) bool {
		for segment+1 < len(wrapping.Starts) && column >= wrapping.Starts[segment+1] {
			segment++
		}
		x := column
		if segment < len(wrapping.Starts) {
			x -= wrapping.Starts[segment]
		}
		if wrapping.Width > 0 {
			x = min(x, wrapping.Width-1)
		}
		column += c.width
		return fn(segment, x, c)
	})
}

// wrapping returns how the view wraps the row of the side's source line, when walk goes by it.
func (r *diffReview) wrapping(s filediff.Side, line int) gocui.LineWrapping {
	if !r.wrap || r.split() || line < 0 || line >= len(r.buffers[s]) || r.buffers[s][line] < 0 {
		return gocui.LineWrapping{}
	}
	return r.view.LineWrapping(r.first + r.buffers[s][line])
}

// textRow returns the view line to put the text cursor on for the view line y. The view may break a
// row within its numbers and sign, which leaves a line with none of the row's text on it.
func (r *diffReview) textRow(y int) int {
	if !r.wrap || r.split() {
		return y
	}
	buffer, ok := r.view.BufferLineForViewLine(y)
	if !ok || buffer < r.first || buffer >= r.first+len(r.rows) {
		return y
	}
	first, _ := r.view.ViewLineForBufferLine(buffer)
	starts := r.view.LineWrapping(buffer).Starts
	start, _ := r.textBounds(r.Side)
	for segment := y - first; segment+1 < len(starts) && starts[segment+1] <= start; segment++ {
		y++
	}
	return y
}

package gui

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

func (r *diffReview) editor() *filediff.TextEditor { return r.editors[r.Side] }

// at maps a screen line to the displayed source row and its wrapped segment.
func (r *diffReview) at(y int) (reviewRow, bool) {
	i, ok := r.view.BufferLineForViewLine(y)
	i -= r.first
	if !ok || i < 0 || i >= len(r.rows) {
		return reviewRow{}, false
	}
	row := r.rows[i]
	if !r.split() {
		first, _ := r.view.ViewLineForBufferLine(r.first + i)
		row.segment = y - first
	}
	return row, row.Kind != filediff.RowFold
}

func (r *diffReview) place(y, x int, extend bool) bool {
	if textY := r.textRow(y); textY != y {
		y = textY
		r.gui.helpers.DiffLine.ShowSelectionAtLine(r.view, y, false)
	}
	row, ok := r.at(y)
	if !ok {
		return false
	}
	line := lineOfSide(row.Row, r.Side)
	if line < 0 {
		return false
	}
	p := filediff.Position{Line: line}
	r.walk(r.Side, line, r.wrapping(r.Side, line), func(k, col int, c editCell) bool {
		if k > row.segment {
			return false
		}
		p.Offset = c.offset
		return k < row.segment || x >= col+c.width
	})
	r.editor().MoveTo(p, extend)
	r.lastY, r.lastSide = y, r.Side
	return true
}

func (r *diffReview) position() (filediff.Position, bool) {
	y := r.view.SelectedLineIdx()
	if y != r.lastY || r.Side != r.lastSide {
		if !r.place(y, r.targetColumn(y), false) {
			return filediff.Position{}, false
		}
	}
	return r.editor().Caret().Cursor, true
}

func (r *diffReview) targetColumn(y int) int {
	if row, ok := r.at(y); ok && !r.split() && row.segment > 0 {
		return r.Column
	}
	start, _ := r.textBounds(r.Side)
	return start + r.Column
}

func (r *diffReview) caret() (filediff.Caret, bool) {
	if r.pending != nil {
		return *r.pending, true
	}
	return r.editor().Caret(), r.lastY >= 0 && r.Side == r.lastSide
}

func (r *diffReview) coords(p filediff.Position) (y, x int, ok bool) {
	// A final newline has a virtual position after the last displayed line.
	lines := r.lines[r.Side]
	if len(lines) == 0 || p.Line < 0 || p.Line > len(lines) {
		return 0, 0, false
	}
	if p.Line == len(lines) {
		p.Line--
		p.Offset = len(lines[p.Line].Text)
	}
	buffer := r.buffers[r.Side][p.Line]
	if buffer < 0 {
		return 0, 0, false
	}
	first, found := r.view.ViewLineForBufferLine(r.first + buffer)
	if !found {
		return 0, 0, false
	}
	r.walk(r.Side, p.Line, r.wrapping(r.Side, p.Line), func(k, col int, c editCell) bool {
		if c.offset != p.Offset {
			return true
		}
		y, x, ok = first+k, col, true
		return false
	})
	return y, x, ok
}

func (r *diffReview) cursor() (int, bool) {
	if !r.Text {
		return 0, false
	}
	if c := r.pending; c != nil {
		r.pending = nil
		e := r.editor()
		if c.HasAnchor {
			e.MoveTo(c.Anchor, false)
		}
		e.MoveTo(c.Cursor, c.HasAnchor)
		r.reveal()
	}
	p, ok := r.position()
	if !ok {
		start, _ := r.textBounds(r.Side)
		return start + r.gutter, true
	}
	_, x, found := r.coords(p)
	return x + r.gutter, found
}

func (r *diffReview) reveal() {
	y, x, ok := r.coords(r.editor().Caret().Cursor)
	if !ok {
		return
	}
	start, end := r.textBounds(r.Side)
	if row, ok := r.at(y); ok && !r.split() && row.segment > 0 {
		start = 0
	}
	r.Column = max(0, x-start)
	r.lastY, r.lastSide = y, r.Side
	r.gui.helpers.DiffLine.ShowSelectionAtLine(r.view, y, true)
	if !r.wrap && (x < start || x >= end-1 && (!r.split() || r.offset < r.limit)) {
		if x < start {
			r.scroll(x - start)
		} else {
			r.scroll(x - end + 2)
		}
	}
}

// moveTo puts the text cursor on the view line y, in the review whose rows are there, which it
// returns, or nil when the cursor can't go there. A line with none of its row's text is passed over.
func (r *diffReview) moveTo(y int, extend bool) *diffReview {
	target := r
	if r.owner != nil {
		target = r.owner(y, extend)
	}
	if target == nil || target.textRow(y) != y || !target.place(y, target.targetColumn(y), extend) {
		return nil
	}
	r.gui.helpers.DiffLine.ShowSelectionAtLine(r.view, y, true)
	return target
}

func (r *diffReview) restore(side filediff.Side, p filediff.Position) {
	r.Side = side
	// The edit session can contain new lines absent from the previous render.
	r.pending = &filediff.Caret{Cursor: p}
}

// pairedRow finds the corresponding inline row within the same change block.
func (r *diffReview) pairedRow(i int, side filediff.Side) int {
	if i < 0 || i >= len(r.rows) || r.rows[i].Kind != filediff.RowChange || lineOfSide(r.rows[i].Row, side) >= 0 {
		return i
	}
	start, end := i, i+1
	for start > 0 && r.rows[start-1].Kind == filediff.RowChange {
		start--
	}
	for end < len(r.rows) && r.rows[end].Kind == filediff.RowChange {
		end++
	}
	ordinal := 0
	for j := start; j < i; j++ {
		if lineOfSide(r.rows[j].Row, r.Side) >= 0 {
			ordinal++
		}
	}
	for j := start; j < end; j++ {
		if lineOfSide(r.rows[j].Row, side) >= 0 {
			if ordinal == 0 {
				return j
			}
			ordinal--
		}
	}
	return i
}

func (r *diffReview) switchSide() {
	r.clear()
	r.pending = nil
	y := r.view.SelectedLineIdx()
	side := 1 - r.Side
	first, last := r.view.SelectedLineRange()
	if !r.split() && (r.Text || first == last) {
		if i, ok := r.view.BufferLineForViewLine(y); ok {
			i -= r.first
			paired := r.pairedRow(i, side)
			if target, found := r.view.ViewLineForBufferLine(r.first + paired); paired != i && found {
				r.gui.helpers.DiffLine.ShowSelectionAtLine(r.view, target, true)
			}
		}
	}
	r.Side = side
	r.lastY = -1
}

func (r *diffReview) toggle() {
	r.clear()
	r.pane.ResetDiffSelectMode()
	r.Text = !r.Text
	r.pane.PreferText = r.Text
	if r.Text {
		r.position()
	}
}

func (r *diffReview) clear() bool {
	e := r.editor()
	if !r.Text || !e.Selected() {
		return false
	}
	e.MoveTo(e.Caret().Cursor, false)
	return true
}

func (r *diffReview) block() {
	if r.clear() {
		return
	}
	y := r.view.SelectedLineIdx()
	start, end, ok := r.gui.helpers.DiffLine.ChangeBlockBounds(r.view, y)
	if !ok {
		return
	}
	first, last := -1, -1
	for i := start; i <= end; i++ {
		row, exists := r.at(i)
		if !exists {
			continue
		}
		n := lineOfSide(row.Row, r.Side)
		if n < 0 {
			continue
		}
		if first < 0 {
			first = n
		}
		last = n
	}
	if first < 0 {
		return
	}
	e := r.editor()
	e.MoveTo(filediff.Position{Line: last, Offset: len(r.lines[r.Side][last].Text)}, false)
	e.MoveTo(filediff.Position{Line: first}, true)
	r.reveal()
}

func (r *diffReview) click(x, y int, extend, double bool) bool {
	row, ok := r.at(y)
	if !ok {
		return false
	}
	x -= r.gutter
	// Mouse positions include the origin. walk returns viewport columns.
	if !r.split() && !r.wrap {
		x -= r.view.OriginX()
	}
	side := r.Side
	if r.split() {
		var ok bool
		side, ok = types.SideAtColumn(x, r.width)
		if !ok {
			return false
		}
	} else if row.New < 0 {
		side = filediff.SideOld
	} else if row.Old < 0 {
		side = filediff.SideNew
	}
	if extend && r.Text && side != r.Side {
		return false
	}
	r.Side = side
	start, _ := r.textBounds(side)
	if !r.split() && !r.wrap {
		start -= r.view.OriginX()
	}
	gutter := x >= 0 && x < start && (r.split() || row.segment == 0)
	if !extend && gutter && row.Kind == filediff.RowChange {
		r.clear()
		r.Text = false
		r.pane.PreferText = false
		return true
	}
	if double && !r.Text {
		r.toggle()
	}
	if !r.split() && row.segment > 0 {
		start = 0
	}
	r.Column = max(0, x-start)
	r.lastY = -1
	if r.place(y, x, extend) && double {
		r.editor().SelectWordAt(r.editor().Caret().Cursor)
		r.reveal()
	}
	return false
}

func (r *diffReview) scroll(delta int) {
	if r.wrap {
		return
	}
	if !r.Split {
		r.view.SetOriginX(max(0, r.view.OriginX()+delta))
		return
	}
	limit := r.limit
	if r.scrollLimit != nil {
		limit = *r.scrollLimit
	}
	next := min(max(0, r.Scroll+delta), limit)
	if next == r.Scroll {
		return
	}
	r.Scroll = next
	r.gui.helpers.DiffLine.PreserveDiffPositionOnRerender(r.view)
	r.gui.c.Context().CurrentSide().HandleRenderToMain()
}

func (r *diffReview) key(key gocui.Key) bool {
	if !r.view.Highlight {
		return false
	}
	op := reviewKey(key)
	if !r.Text {
		if op.op == editLeft || op.op == editRight {
			if op.op == editLeft {
				r.scroll(-1)
			} else {
				r.scroll(1)
			}
			return true
		}
		return false
	}
	// The view is read as far as it is looked at, so a move down reads on, as the cursor's does in Row.
	switch op.op {
	case editDown, editPageDown, editRight, editWordRight:
		r.gui.readLinesToFillView(r.view)
	case editSelectAll, editDocumentEnd:
		if r.readThenKey(key) {
			return true
		}
	default:
	}
	_, placed := r.position()
	e := r.editor()
	if op.op == editUp || op.op == editDown || op.op == editPageUp || op.op == editPageDown {
		delta := 1
		if op.op == editPageUp || op.op == editPageDown {
			delta = max(1, r.view.InnerHeight()-1)
		}
		if op.op == editPageUp || op.op == editUp {
			delta = -delta
		}
		y := min(max(0, r.view.SelectedLineIdx()+delta), r.view.ViewLinesHeight()-1)
		step := 1
		if delta < 0 {
			step = -1
		}
		start, moved := y, false
		for ; !moved && y >= 0 && y < r.view.ViewLinesHeight(); y += step {
			moved = r.moveTo(y, op.extend && placed) != nil
		}
		// A selection stays in its file on a commit's page, so a page of it stops at the file's edge.
		for y = start - step; !moved && (y-r.view.SelectedLineIdx())*step > 0; y -= step {
			moved = r.moveTo(y, op.extend && placed) != nil
		}
		return true
	}
	// On an empty half of a pair, never move or copy from a stale cursor.
	if !placed {
		switch op.op {
		case editLeft, editWordLeft, editRight, editWordRight, editLineStart, editLineEnd:
			step := 1
			if op.op == editLeft || op.op == editWordLeft {
				step = -1
			}
			for y := r.view.SelectedLineIdx() + step; y >= 0 && y < r.view.ViewLinesHeight(); y += step {
				if target := r.moveTo(y, false); target != nil {
					// The column follows the cursor, and the view scrolls to it.
					target.reveal()
					break
				}
			}
			return true
		case editCopy:
			return true
		default: // Whole-document commands still apply.
		}
	}
	if moved, handled := r.gui.moveReadOnly(e, op); !moved {
		return handled
	}
	// A folded stretch has no cursor cells. Walk to its visible boundary.
	pos := e.Caret().Cursor
	if op.op != editSelectAll && pos.Line < len(r.buffers[r.Side]) && r.buffers[r.Side][pos.Line] < 0 {
		step := 1
		if op.op == editLeft || op.op == editWordLeft || op.op == editDocumentEnd {
			step = -1
		}
		for i := pos.Line; i >= 0 && i < len(r.buffers[r.Side]); i += step {
			if r.buffers[r.Side][i] >= 0 {
				target := filediff.Position{Line: i}
				if step < 0 {
					target.Offset = len(r.lines[r.Side][i].Text)
				}
				e.MoveTo(target, op.extend)
				break
			}
		}
	}
	r.reveal()
	return true
}

// readThenKey reads the view on to the end of the review's rows and then handles the key, when not
// all of them are in the view yet: the text cursor can only go where they are.
func (r *diffReview) readThenKey(key gocui.Key) bool {
	end := r.first + len(r.rows)
	if r.view.LinesHeight() >= end || r.gui.c == nil {
		return false
	}
	manager := r.gui.getViewBufferManagerForView(r.view)
	if manager == nil || !manager.IsLoading() {
		return false
	}
	task := manager.GetTaskKey()
	manager.ReadLinesThen(end+1, func() {
		r.gui.c.OnUIThread(func() error {
			// The view may show other content by now.
			if manager.GetTaskKey() == task && r.pane.Review == r.DiffReview && r.view.LinesHeight() >= end {
				r.key(key)
			}
			return nil
		})
	})
	return true
}

func reviewKey(key gocui.Key) editKey {
	// Fork: Ctrl+PageUp and Ctrl+PageDown are the tab keys (fork_working_file_tabs.go), so they have no
	// operation here and reach the global tab command. The diff editor keeps paging with them.
	if key.Mod()&gocui.ModCtrl != 0 && (key.KeyName() == gocui.KeyPgup || key.KeyName() == gocui.KeyPgdn) {
		return editKey{}
	}
	op, _ := classifyEditKey(key)
	if key.Mod()&(gocui.ModAlt|gocui.ModCtrl) == 0 {
		switch strings.ToLower(key.Str()) {
		case "h":
			op.op = editLeft
		case "l":
			op.op = editRight
		case "j":
			op.op = editDown
			op.extend = key.Str() == "J" || key.Mod()&gocui.ModShift != 0
		case "k":
			op.op = editUp
			op.extend = key.Str() == "K" || key.Mod()&gocui.ModShift != 0
		}
	}
	return op
}

// moveReadOnly shares the editor's non-mutating operations. Vertical motion
// belongs to the caller because diffs can wrap, fold and have missing rows.
func (gui *Gui) moveReadOnly(e *filediff.TextEditor, op editKey) (moved, handled bool) {
	switch op.op {
	case editLeft:
		e.MoveLeft(op.extend)
	case editRight:
		e.MoveRight(op.extend)
	case editWordLeft:
		e.MoveWordLeft(op.extend)
	case editWordRight:
		e.MoveWordRight(op.extend)
	case editLineStart:
		e.MoveLineStart(op.extend)
	case editLineEnd:
		e.MoveLineEnd(op.extend)
	case editDocumentStart:
		e.MoveDocumentStart(op.extend)
	case editDocumentEnd:
		e.MoveDocumentEnd(op.extend)
	case editSelectAll:
		e.SelectAll()
	case editCopy:
		gui.copyEditorSelection(e)
		return false, true
	case editCut, editPaste, editUndo, editRedo:
		return false, true
	default:
		return false, false
	}
	return true, true
}

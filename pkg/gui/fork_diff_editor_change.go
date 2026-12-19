package gui

import "github.com/jesseduffield/lazygit/pkg/gui/filediff"

// editorChangeRows maps a block to the rows that show it, including rows where
// the active side has a gap.
func editorChangeRows(layout *editLayout, block filediff.Block) (int, int) {
	first, last := -1, -1
	for _, part := range []struct {
		side       filediff.Side
		start, end int
	}{
		{filediff.SideOld, block.OldStart, block.OldEnd},
		{filediff.SideNew, block.NewStart, block.NewEnd},
	} {
		if part.start >= part.end {
			continue
		}
		rows := layout.rowOf[part.side]
		for _, line := range []int{part.start, part.end - 1} {
			if line >= len(rows) || rows[line] < 0 {
				continue
			}
			r := rows[line]
			if first < 0 || r < first {
				first = r
			}
			if r > last {
				last = r
			}
		}
	}
	return first, last
}

// editorBlockStart is the insertion point on a side that has no row at a change.
func editorBlockStart(session *filediff.EditSession, block filediff.Block) filediff.Position {
	start := block.NewStart
	if session.Active() == filediff.SideOld {
		start = block.OldStart
	}
	lines := session.Document(session.Active()).Lines
	if start == len(lines) && start > 0 && lines[start-1].Ending == "" {
		return filediff.Position{Line: start - 1, Offset: len(lines[start-1].Text)}
	}
	return filediff.Position{Line: start}
}

func (d *diffEditorState) editorRow(layout *editLayout, editor *filediff.TextEditor) int {
	if d.hasChangeRow && d.changeRow >= 0 && d.changeRow < len(layout.rows) {
		return d.changeRow
	}
	line := editor.Caret().Cursor.Line
	if line < len(layout.rowOf[layout.active]) {
		return layout.rowOf[layout.active][line]
	}
	return -1
}

func (gui *Gui) runDiffEditorChange(session *filediff.EditSession, op editOp, screen diffEditorScreen) {
	d := &gui.diffEditor
	layout := d.layoutFor(session, screen)
	editor := session.ActiveEditor()
	row := d.editorRow(layout, editor)
	blocks := layout.blocks
	if op == editPreviousChange || op == editNextChange {
		chosen := -1
		var chosenBlock filediff.Block
		for _, block := range blocks {
			first, last := editorChangeRows(layout, block)
			if first < 0 {
				continue
			}
			if op == editNextChange && first > row {
				chosen = first
				chosenBlock = block
				break
			}
			if op == editPreviousChange && last < row {
				chosen = first
				chosenBlock = block
			}
		}
		if chosen >= 0 {
			d.changeRow, d.hasChangeRow, d.blockSelected = chosen, true, false
			d.changeContent, d.changeSide = session.Content(), session.Active()
			line := lineOfSide(layout.rows[chosen], session.Active())
			if line >= 0 {
				editor.MoveTo(filediff.Position{Line: line}, false)
			} else {
				editor.MoveTo(editorBlockStart(session, chosenBlock), false)
			}
			d.reveal = true
		}
		return
	}
	if op == editBlock {
		for _, block := range blocks {
			first, last := editorChangeRows(layout, block)
			if row < first || row > last || first < 0 {
				continue
			}
			if d.blockSelected {
				d.blockSelected = false
				editor.MoveTo(d.blockOrigin, false)
				d.reveal = true
				return
			}
			d.blockOrigin = editor.Caret().Cursor
			d.changeRow, d.hasChangeRow, d.blockSelected = row, true, true
			d.changeContent, d.changeSide = session.Content(), session.Active()
			start, end := block.NewStart, block.NewEnd
			if session.Active() == filediff.SideOld {
				start, end = block.OldStart, block.OldEnd
			}
			lines := session.Document(session.Active()).Lines
			if start < end {
				if end < filediff.LineCount(lines) {
					editor.MoveTo(filediff.Position{Line: end}, false)
				} else {
					editor.MoveTo(filediff.Position{Line: end - 1, Offset: len(lines[end-1].Text)}, false)
				}
				editor.MoveTo(filediff.Position{Line: start}, true)
				d.reveal = true
			}
			return
		}
		return
	}
	old, newLines := map[int]bool{}, map[int]bool{}
	add := func(r int) {
		if r >= 0 && r < len(layout.rows) {
			line := layout.rows[r]
			if line.Old >= 0 {
				old[line.Old] = true
			}
			if line.New >= 0 {
				newLines[line.New] = true
			}
		}
	}
	if d.blockSelected {
		for _, block := range blocks {
			first, last := editorChangeRows(layout, block)
			if row >= first && row <= last && first >= 0 {
				for r := first; r <= last; r++ {
					add(r)
				}
				break
			}
		}
	} else if start, end, selected := editor.Caret().Range(); selected {
		lines := session.Document(session.Active()).Lines
		wholeEnd := end.Offset == 0 || (end.Line == len(lines)-1 && end.Offset == len(lines[end.Line].Text) && lines[end.Line].Ending == "")
		if start.Offset != 0 || !wholeEnd {
			gui.c.ErrorToast("Select whole lines before taking changes")
			return
		}
		last := end.Line
		if end.Offset == 0 {
			last--
		}
		for i := start.Line; i <= last && i < len(layout.rowOf[session.Active()]); i++ {
			add(layout.rowOf[session.Active()][i])
		}
	} else {
		add(row)
	}
	if session.TakeEditing(old, newLines, layout.sideBySide) {
		d.hasChangeRow, d.blockSelected = false, false
		d.reveal = true
	}
}

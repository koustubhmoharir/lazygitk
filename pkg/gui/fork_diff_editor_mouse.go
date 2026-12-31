package gui

import (
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the mouse in the diff editor. The view's mouse bindings (controllers/fork_diff_editor_controller.go) say which
// gesture was made, and these say what it does to the editor. gocui has already moved the view's own cursor for the
// click, and the editor puts it back where its caret is when it draws, so the two do not disagree.

// diffEditorMouse is the editor's part in the mouse (types.DiffEditorPointer).
type diffEditorMouse struct {
	gui *Gui
}

var _ types.DiffEditorPointer = diffEditorMouse{}

// Press puts the caret at the position under the mouse, or extends the selection to it.
func (m diffEditorMouse) Press(line int, column int, extend bool) error {
	return m.gui.pressDiffEditor(line, column, extend, false)
}

// DoubleClick selects the word under the mouse.
func (m diffEditorMouse) DoubleClick(line int, column int) error {
	return m.gui.pressDiffEditor(line, column, false, true)
}

// Scroll moves the view by lines without moving the caret. The caret comes back into view at the next key.
func (m diffEditorMouse) Scroll(lines int) error {
	return m.gui.scrollDiffEditor(lines)
}

// pressDiffEditor makes a click or a drag place the caret, or select the word under it. A click in the
// column of the other side of Staged and Working makes that side the active one, as F6 does, when both
// sides can be edited; a click in the column of a side that can't be edited does nothing, and neither does
// extending the selection into the other column.
func (gui *Gui) pressDiffEditor(line int, column int, extend bool, word bool) error {
	session := gui.diffEditorSession()
	if session == nil {
		return nil
	}
	screen := gui.diffEditorScreen()
	layout := gui.diffEditor.layoutFor(session, screen)
	side, pos, ok := layout.positionAt(line, column)
	if !ok {
		return nil
	}
	if side != session.Active() {
		// A selection is of one side's text, so a drag into the other column leaves it as it is.
		if extend || !session.CanSwitchSides() {
			return nil
		}
		session.SwitchActive()
	}
	editor := session.ActiveEditor()
	gui.diffEditor.hasChangeRow, gui.diffEditor.blockSelected = false, false
	if !extend && !word && line >= 0 && line < layout.height() {
		row := layout.rowAt(line)
		if shown := layout.row(row); shown.Kind == filediff.RowChange && lineOfSide(shown, side) < 0 {
			gui.diffEditor.changeRow, gui.diffEditor.hasChangeRow = row, true
			gui.diffEditor.changeContent, gui.diffEditor.changeSide = session.Content(), session.Active()
			for _, block := range layout.blocks {
				first, last := editorChangeRows(layout, block)
				if first >= 0 && row >= first && row <= last {
					pos = editorBlockStart(session, block)
					break
				}
			}
		}
	}
	if word {
		editor.SelectWordAt(pos)
	} else if !extend && !gui.diffEditor.hasChangeRow && column < layout.geometry[side].x+layout.geometry[side].prefix {
		lines := session.Document(side).Lines
		if pos.Line < len(lines) {
			editor.MoveTo(filediff.Position{Line: pos.Line}, false)
			if pos.Line+1 < filediff.LineCount(lines) {
				editor.MoveTo(filediff.Position{Line: pos.Line + 1}, true)
			} else {
				editor.MoveTo(filediff.Position{Line: pos.Line, Offset: len(lines[pos.Line].Text)}, true)
			}
		}
	} else {
		editor.MoveTo(pos, extend)
	}
	gui.diffEditor.hasWantX = false
	gui.drawDiffEditor()
	return nil
}

// scrollDiffEditor moves the view's lines, keeping inside the layout, and draws it at the new place. The caret does
// not move, so a caret that is now out of view is hidden until a key brings it back.
func (gui *Gui) scrollDiffEditor(lines int) error {
	session := gui.diffEditorSession()
	view := gui.Views.DiffEditor
	if session == nil || view == nil {
		return nil
	}
	screen := gui.diffEditorScreen()
	layout := gui.diffEditor.layoutFor(session, screen)
	top := clampTop(view.OriginY()+lines, screen.height, layout.height())
	view.SetOrigin(view.OriginX(), top)
	gui.drawDiffEditor()
	return nil
}

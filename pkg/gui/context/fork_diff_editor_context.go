package context

import (
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the diff editor is a main-window view of its own, which a working file's built-in view opens
// with Enter (see fork_diff_editor.go). It shows the file's two versions with the edits in place, and
// its keys type into them. Its session is the Files context's, so that Escape back to the diff, and
// a second Enter, go on with the same edits and history.
type DiffEditorContext struct {
	types.Context
	diffSelect types.DiffSelectState
	// redraw draws the editor again from its session. The controllers call it after a save, an undo or
	// a side switch, which change the rows on screen, and the editor sets it when it is set up.
	redraw func()
	// openRow is the screen row that the caret is put on when the editor opens: the row that the diff had
	// selected. It is set by the open and used by the next drawing, once.
	openRow    int
	hasOpenRow bool
	// header gives the title, subtitle and tabs of the editor, for the session it shows. The controller
	// sets it, since the notes are its own.
	header func(session *filediff.EditSession) types.DiffEditorHeader
	// pointer is the mouse's part in the editor (see types.DiffEditorPointer), set by the gui.
	pointer types.DiffEditorPointer
	// onLeave is called when the editor loses the focus, so that what it keeps while it is open goes.
	onLeave func()
}

func NewDiffEditorContext(c *ContextCommon) *DiffEditorContext {
	return &DiffEditorContext{
		Context: NewSimpleContext(
			NewBaseContext(NewBaseContextOpts{
				Kind:                 types.MAIN_CONTEXT,
				View:                 c.Views().DiffEditor,
				WindowName:           "main",
				Key:                  DIFF_EDITOR_CONTEXT_KEY,
				Focusable:            true,
				HasSelectableContent: true,
			}),
		),
	}
}

var _ types.DiffPaneContext = (*DiffEditorContext)(nil)

// DiffSelectState returns the editor's selection state, which the diff controllers read. The editor
// selects text, not rows, so the state is never changed by them.
func (self *DiffEditorContext) DiffSelectState() *types.DiffSelectState {
	return &self.diffSelect
}

// SetRedraw sets how the editor draws itself again from its session.
func (self *DiffEditorContext) SetRedraw(redraw func()) {
	self.redraw = redraw
}

// SetOpenRow records the screen row that the caret should be on when the editor is drawn next.
func (self *DiffEditorContext) SetOpenRow(row int) {
	self.openRow, self.hasOpenRow = row, true
}

// TakeOpenRow returns the row that SetOpenRow recorded, and forgets it, so that it is used once.
func (self *DiffEditorContext) TakeOpenRow() (int, bool) {
	row, ok := self.openRow, self.hasOpenRow
	self.hasOpenRow = false
	return row, ok
}

// Redraw draws the editor again, when it has been set up.
func (self *DiffEditorContext) Redraw() {
	if self.redraw != nil {
		self.redraw()
	}
}

// SetHeader sets how the editor's title, subtitle and tabs are made for a session.
func (self *DiffEditorContext) SetHeader(header func(session *filediff.EditSession) types.DiffEditorHeader) {
	self.header = header
}

// Header returns the editor's title, subtitle and tabs for the session, or nothing when they are not set.
func (self *DiffEditorContext) Header(session *filediff.EditSession) types.DiffEditorHeader {
	if self.header == nil {
		return types.DiffEditorHeader{}
	}
	return self.header(session)
}

// SetPointer sets the mouse's part in the editor.
func (self *DiffEditorContext) SetPointer(pointer types.DiffEditorPointer) {
	self.pointer = pointer
}

// Pointer returns the mouse's part in the editor, which is nil until it is set.
func (self *DiffEditorContext) Pointer() types.DiffEditorPointer {
	return self.pointer
}

// SetOnLeave sets what is done when the editor loses the focus.
func (self *DiffEditorContext) SetOnLeave(onLeave func()) {
	self.onLeave = onLeave
}

// Left is called when the editor loses the focus.
func (self *DiffEditorContext) Left() {
	if self.onLeave != nil {
		self.onLeave()
	}
}

package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: Enter in the focused diff of a working file opens the diff editor on the active side, with the
// caret on the selected row's line of that side (see fork_diff_editor_controller.go). Where the view
// shows Git's diff, or a commit's, Enter keeps its meaning: it is not handled here.

// openDiffEditorBinding is Enter in the focused main view, which opens the diff editor where the view
// shows a working file's comparison.
func (self *MainViewController) openDiffEditorBinding() *types.Binding {
	return &types.Binding{
		Keys:              []gocui.Key{gocui.NewKeyName(gocui.KeyEnter)},
		CommandID:         "diff.working-file.edit",
		Verb:              "edit",
		Handler:           self.openDiffEditor,
		Description:       self.c.Tr.EditWorkingFile,
		DescriptionFunc:   self.openDiffEditorDescription,
		GetDisabledReason: self.openDiffEditorDisabledReason,
	}
}

// openDiffEditorDescription is what Enter does in the pane, which in a commit's page is another
// thing.
func (self *MainViewController) openDiffEditorDescription() string {
	if self.commitViewPageReview() != nil {
		return self.c.Tr.CommitViewEnter
	}
	return self.c.Tr.EditWorkingFile
}

// openDiffEditorDisabledReason says why Enter does not open the editor: the pane does not show a working
// file's comparison, or the file can't be typed into, or the rows are not the file's as they are now.
func (self *MainViewController) openDiffEditorDisabledReason() *types.DisabledReason {
	if self.commitViewPageReview() != nil {
		return nil
	}
	if !showsWorkingFileIn(self.c, self.context) {
		return &types.DisabledReason{Inapplicable: true}
	}
	editor := newWorkingFileEditor(self.c)
	if editor.unavailableIn(self.context) {
		return &types.DisabledReason{Text: self.c.Tr.WorkingEditUnavailable}
	}
	if session := editor.editableIn(self.context); session != nil && self.context.Review != nil && !session.Editable(self.context.Review.Side) {
		return &types.DisabledReason{Text: self.c.Tr.ThisSideNotEditable}
	}
	if editor.editableIn(self.context) == nil {
		return &types.DisabledReason{Inapplicable: true}
	}
	return nil
}

// openDiffEditor opens the diff editor on the active side, with its caret on the first character of the
// selected row's line. It declines where the file can't be typed into, so that the view keeps its keys.
func (self *MainViewController) openDiffEditor() error {
	if review := self.commitViewPageReview(); review != nil {
		return self.enterCommitView(review)
	}
	session := newWorkingFileEditor(self.c).editableIn(self.context)
	if session == nil {
		return gocui.ErrKeybindingNotHandled
	}
	if review := self.context.Review; review != nil && !session.Editable(review.Side) {
		return gocui.ErrKeybindingNotHandled
	}
	session.SetTabWidth(filediff.DisplayTabWidth(self.c.UserConfig().Gui.TabWidth, session.Document(filediff.SideOld).Lines, session.Document(filediff.SideNew).Lines))
	editor := session.ActiveEditor()
	// The caret stays where it was, with its column, when the selected row is still the line it is on, as it is
	// after an Escape and an Enter again. Otherwise the caret goes to the start of the row's line.
	if review := self.context.Review; review != nil && review.Text {
		if position, ok := review.Position(); ok {
			editor.MoveTo(position, false)
		} else {
			editor.MoveTo(filediff.Position{Line: self.selectedRowLine(session)}, false)
			editor.MoveLineStart(false)
		}
	} else if line := self.selectedRowLine(session); editor.Caret().Cursor.Line != line {
		editor.MoveTo(filediff.Position{Line: line}, false)
		editor.MoveLineStart(false)
	}
	// The caret starts on the row that the diff had selected, at the same place on the screen.
	view := self.context.GetView()
	self.c.Contexts().DiffEditor.SetOpenRow(view.SelectedLineIdx() - view.OriginY())
	self.c.Context().Push(self.c.Contexts().DiffEditor, types.OnFocusOpts{})
	self.c.Contexts().DiffEditor.Redraw()
	return nil
}

// selectedRowLine returns the line of the active side that the selected row shows (see editorLineOfRow).
func (self *MainViewController) selectedRowLine(session *filediff.EditSession) int {
	view := self.context.GetView()
	// A wrapped line takes several lines of the view, so the row is found by its line in the buffer.
	first, _, ok := view.SelectedBufferLineRange()
	if !ok {
		return 0
	}
	infos := self.c.Helpers().DiffLine.DiffLinesInBufferRange(view, first, first)
	if len(infos) == 0 {
		return 0
	}
	oldLen := filediff.LineCount(session.Document(filediff.SideOld).Lines)
	newLen := filediff.LineCount(session.Document(filediff.SideNew).Lines)
	return editorLineOfRow(infos[0], session.Active(), session.Blocks(), oldLen, newLen)
}

// editorLineOfRow returns the line of the side that the editor opens on, for a row of the diff. A row with
// a line on that side is its own line. A row without one, such as a context row's old side or an added
// row's old side, has the line that corresponds to it on that side (see filediff.OldLineFor and NewLineFor).
// A deleted row on the new side has its old line's counterpart. The line numbers are one-based in the
// row; the result is zero-based.
func editorLineOfRow(info types.DiffLineInfo, active filediff.Side, blocks []filediff.Block, oldLen int, newLen int) int {
	if active == filediff.SideNew {
		if info.Type == types.DiffLineDeleted {
			line, _ := filediff.NewLineFor(blocks, info.OldLine-1, newLen)
			return line
		}
		return max(info.NewLine-1, 0)
	}
	if info.Type == types.DiffLineDeleted {
		return max(info.OldLine-1, 0)
	}
	line, _ := filediff.OldLineFor(blocks, max(info.NewLine-1, 0), oldLen)
	return line
}

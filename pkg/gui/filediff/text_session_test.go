package filediff

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/stretchr/testify/assert"
)

func TestSessionEditsGoThroughTheActiveSideAndCountChanges(t *testing.T) {
	s := newSession(git_commands.ComparisonStagedWorking, sessionReading("a\nb\n", "x\ny\n"))
	assert.Equal(t, SideNew, s.Active())
	s.ActiveEditor().MoveTo(at(1, 1), false)

	version := s.Version()
	assert.True(t, s.Edit(func(e *TextEditor) bool { return e.Type("Z") }))
	assert.Equal(t, "x\nyZ\n", s.Document(SideNew).Content())
	assert.Equal(t, version+1, s.Version(), "a change of the text counts as a change of the edits")

	version = s.Version()
	s.ActiveEditor().MoveLines(-1, false)
	assert.Equal(t, version, s.Version(), "a move is not a change")

	s.ActiveEditor().MoveTo(at(0, 0), false)
	version = s.Version()
	assert.False(t, s.Edit(func(e *TextEditor) bool { return e.Backspace() }), "backspace at the start changes nothing")
	assert.Equal(t, version, s.Version(), "and is not counted as a change")
}

func TestSessionEachSideKeepsItsCursorAndHistory(t *testing.T) {
	s := newSession(git_commands.ComparisonStagedWorking, sessionReading("a\nb\n", "x\ny\n"))
	s.Edit(func(e *TextEditor) bool { return e.Type("Z") })
	assert.Equal(t, at(0, 1), s.ActiveEditor().Caret().Cursor)

	s.SwitchActive()
	assert.Equal(t, SideOld, s.Active())
	assert.Equal(t, at(0, 0), s.ActiveEditor().Caret().Cursor, "the index side has its own cursor")
	assert.False(t, s.CanUndo(), "and its own history, which is empty")

	s.Edit(func(e *TextEditor) bool { return e.Type("Q") })
	assert.Equal(t, "Qa\nb\n", s.Document(SideOld).Content())

	s.SwitchActive()
	assert.Equal(t, at(0, 1), s.ActiveEditor().Caret().Cursor, "the working side kept its cursor")
	assert.True(t, s.Edit(func(e *TextEditor) bool { return e.Undo() }))
	assert.Equal(t, "x\ny\n", s.Document(SideNew).Content())
	assert.Equal(t, "Qa\nb\n", s.Document(SideOld).Content(), "undo on one side leaves the other side's edits")
}

func TestSessionTypingIsNotRefusedWhenTheRowsAreNotCurrent(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("a\n", "b\n"))
	s.Edit(func(e *TextEditor) bool { return e.Type("x") })
	assert.False(t, s.RowsAreCurrent(), "the render of the change is not shown yet")

	assert.True(t, s.Edit(func(e *TextEditor) bool { return e.Type("y") }), "typing does not wait for the render")
	assert.Equal(t, "xyb\n", s.Document(SideNew).Content())
	assert.False(t, s.Take(map[int]bool{0: true}, map[int]bool{0: true}), "a take still waits for the rows")
}

func TestSessionRefreshClampsAnUneditedCursorAndDropsItsSelection(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("a\n", "one\ntwo\n"))
	editor := s.ActiveEditor()
	editor.MoveTo(at(1, 2), false)
	editor.MoveLineStart(true)
	assert.True(t, editor.Selected())

	s.Refresh(sessionReading("a\n", "x\n"), LineMatcher{})
	assert.Equal(t, Caret{Cursor: at(1, 0)}, s.ActiveEditor().Caret(), "the cursor is clamped, and the selection dropped")
	assert.Equal(t, "x\n", s.Document(SideNew).Content())
}

func TestSessionRefreshKeepsTheCursorWhenTheTextIsTheSame(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("a\n", "one\ntwo\n"))
	s.ActiveEditor().MoveTo(at(1, 1), false)
	s.Refresh(sessionReading("a\n", "one\ntwo\n"), LineMatcher{})
	assert.Equal(t, at(1, 1), s.ActiveEditor().Caret().Cursor)
}

func TestSessionRefreshKeepsAnEditedSideAsItIs(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("a\n", "one\ntwo\n"))
	s.Edit(func(e *TextEditor) bool { return e.Type("!") })
	s.ActiveEditor().MoveTo(at(0, 1), false)

	s.Refresh(sessionReading("a\n", "other\n"), LineMatcher{})
	assert.Equal(t, "!one\ntwo\n", s.Document(SideNew).Content())
	assert.Equal(t, at(0, 1), s.ActiveEditor().Caret().Cursor)
}

func TestSessionTakeMovesTheCursorWithTheText(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("one\n", "one\ntwo\nthree\n"))
	s.ActiveEditor().MoveTo(at(2, 3), false)

	assert.True(t, s.Take(nil, map[int]bool{1: true, 2: true}))
	assert.Equal(t, "one\n", s.Document(SideNew).Content())
	assert.Equal(t, at(1, 0), s.ActiveEditor().Caret().Cursor, "the cursor is in the text that is left")
	assert.False(t, s.ActiveEditor().Selected())
}

func TestSessionTakeUndoAndReloadResyncTheCursor(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("one\n", "one\ntwo\n"))
	s.ActiveEditor().MoveTo(at(0, 3), false)
	s.Edit(func(e *TextEditor) bool { return e.Type("x") })
	assert.Equal(t, "onex\ntwo\n", s.Document(SideNew).Content())
	s.ActiveEditor().MoveTo(at(1, 3), false)

	showRowsAgain(s)
	assert.True(t, s.Take(nil, map[int]bool{1: true}))
	assert.Equal(t, "onex\n", s.Document(SideNew).Content())
	assert.Equal(t, at(1, 0), s.ActiveEditor().Caret().Cursor, "the cursor that was on the removed line is clamped")

	showRowsAgain(s)
	_, ok := s.Undo()
	assert.True(t, ok)
	assert.Equal(t, "onex\ntwo\n", s.Document(SideNew).Content())
	assert.Equal(t, at(1, 0), s.ActiveEditor().Caret().Cursor, "undo of a take goes to the line it changed")

	s.Reload(SideNew)
	assert.Equal(t, "one\ntwo\n", s.Document(SideNew).Content())
	assert.Equal(t, at(1, 0), s.ActiveEditor().Caret().Cursor)
	assert.False(t, s.Modified(SideNew))
}

func TestSessionWithoutRowsHasNoEditor(t *testing.T) {
	s := NewEditSession("a.txt", git_commands.ComparisonCommittedWorking)
	assert.Nil(t, s.ActiveEditor(), "nothing is loaded")
	assert.False(t, s.Edit(func(e *TextEditor) bool { return e.Type("x") }))
}

func TestSessionTabWidthReachesTheEditors(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("a\n", "\tab\nabcdefgh\n"))
	s.SetTabWidth(8)
	editor := s.ActiveEditor()
	editor.MoveTo(at(0, 1), false)
	editor.MoveLines(1, false)
	assert.Equal(t, at(1, 8), editor.Caret().Cursor, "the column after a tab of eight is 8")
}

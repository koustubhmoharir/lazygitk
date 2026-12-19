package filediff

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/stretchr/testify/assert"
)

// sessionReading reads the sides of a session: old and new text, with the index's entry and the
// working file's content as they are read.
func sessionReading(oldText string, newText string) Reading {
	return Reading{
		Old:     NewDocument(oldText),
		New:     NewDocument(newText),
		Index:   git_commands.TreeEntry{Path: "a.txt", Mode: "100644", Object: "index-object"},
		Working: git_commands.SideContent{Exists: true, Text: newText},
	}
}

func newSession(comparison git_commands.WorkingFileComparison, reading Reading) *EditSession {
	s := NewEditSession("a.txt", comparison)
	s.Show(s.Version(), reading, LineMatcher{})
	return s
}

// showRowsAgain is what the render after a key does: the rows on screen are drawn from the session's
// own edits, so they are the version it holds, and the next key may act on them.
func showRowsAgain(s *EditSession) {
	s.Show(s.Version(), Reading{Old: s.Document(SideOld), New: s.Document(SideNew), Index: s.IndexState(), Working: s.WorkingState()}, LineMatcher{})
}

func TestEditSessionEditableSides(t *testing.T) {
	tests := []struct {
		comparison git_commands.WorkingFileComparison
		oldEdits   bool
		newEdits   bool
	}{
		{git_commands.ComparisonCommittedWorking, false, true},
		{git_commands.ComparisonCommittedStaged, false, true},
		{git_commands.ComparisonStagedWorking, true, true},
	}
	for _, tt := range tests {
		s := newSession(tt.comparison, sessionReading("a\n", "b\n"))
		assert.Equal(t, tt.oldEdits, s.Editable(SideOld), "old side of %v", tt.comparison)
		assert.Equal(t, tt.newEdits, s.Editable(SideNew), "new side of %v", tt.comparison)
	}
}

func TestEditSessionStartsOnTheNewSideAndSwitchesOnlyWhenBothAreEditable(t *testing.T) {
	s := newSession(git_commands.ComparisonStagedWorking, sessionReading("a\n", "b\n"))
	assert.Equal(t, SideNew, s.Active(), "Working is active at first")
	s.SwitchActive()
	assert.Equal(t, SideOld, s.Active(), "F6 makes the index the active side")
	s.SwitchActive()
	assert.Equal(t, SideNew, s.Active())

	s = newSession(git_commands.ComparisonCommittedWorking, sessionReading("a\n", "b\n"))
	s.SwitchActive()
	assert.Equal(t, SideNew, s.Active(), "a comparison with one editable side has nothing to switch to")
}

func TestEditSessionTakeChangesOnlyTheActiveSide(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("one\ntwo\n", "one\nTWO\n"))

	// Both rows of the changed line are selected, so the working file takes the committed line in
	// place of its own. Only the working file changes, and the edit is unsaved.
	assert.True(t, s.Take(map[int]bool{1: true}, map[int]bool{1: true}))
	assert.Equal(t, "one\ntwo\n", s.Document(SideNew).Content())
	assert.True(t, s.Modified(SideNew))
	assert.Equal(t, "one\ntwo\n", s.Document(SideOld).Content(), "the other side is not the target")
}

func TestEditSessionTakeOfUnchangedRowsDoesNothing(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("one\n", "one\n"))
	assert.False(t, s.Take(map[int]bool{0: true}, map[int]bool{0: true}))
	assert.False(t, s.AnyModified())
	assert.False(t, s.CanUndo())
}

func TestEditSessionUndoAndRedoOfTheActiveSide(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("one\n", "two\n"))
	assert.True(t, s.Take(map[int]bool{0: true}, map[int]bool{}))
	assert.Equal(t, "one\ntwo\n", s.Document(SideNew).Content())

	showRowsAgain(s)
	_, ok := s.Undo()
	assert.True(t, ok)
	assert.Equal(t, "two\n", s.Document(SideNew).Content())
	assert.False(t, s.AnyModified())

	showRowsAgain(s)
	_, ok = s.Redo()
	assert.True(t, ok)
	assert.Equal(t, "one\ntwo\n", s.Document(SideNew).Content())
	showRowsAgain(s)
	_, ok = s.Redo()
	assert.False(t, ok, "nothing is left to redo")
}

func TestEditSessionSavedKeepsTheUndoHistory(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("one\n", "two\n"))
	s.Take(map[int]bool{0: true}, map[int]bool{})

	saved := git_commands.SideContent{Exists: true, Text: "one\n"}
	s.Saved(SideNew, git_commands.TreeEntry{}, saved)
	showRowsAgain(s)
	assert.False(t, s.Modified(SideNew))
	assert.Equal(t, saved, s.WorkingState())

	showRowsAgain(s)
	_, ok := s.Undo()
	assert.True(t, ok, "a saved change can still be undone")
	assert.True(t, s.Modified(SideNew), "and undoing it makes the side unsaved again")
}

func TestEditSessionRefreshKeepsEditsAndTheStateTheyWereMadeOn(t *testing.T) {
	s := newSession(git_commands.ComparisonStagedWorking, sessionReading("a\n", "b\n"))
	s.Take(map[int]bool{0: true}, map[int]bool{}) // Working takes the index's "a"
	assert.True(t, s.Modified(SideNew))

	// The file and the index changed on disk. The edited working file keeps its text, and the
	// state it is compared with stays the one the edit was made on.
	changed := sessionReading("x\n", "y\n")
	changed.Index.Object = "newer-index-object"
	s.Show(s.Version(), changed, LineMatcher{})

	assert.Equal(t, "a\nb\n", s.Document(SideNew).Content())
	assert.Equal(t, "x\n", s.Document(SideOld).Content(), "the side without edits is read again")
	assert.Equal(t, "newer-index-object", s.IndexState().Object, "the index was not edited, so its state is read again")
	assert.Equal(t, "b\n", s.WorkingState().Text, "the edited working file keeps the state its edit was made on")
}

func TestEditSessionRefreshWithoutEditsReadsTheSidesAgain(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("one\n", "two\n"))
	s.Take(map[int]bool{0: true}, map[int]bool{})
	showRowsAgain(s)
	_, _ = s.Undo()

	// The same content keeps the history, so that the edit can be redone after a refresh.
	s.Show(s.Version(), sessionReading("one\n", "two\n"), LineMatcher{})
	assert.True(t, s.CanRedo(), "the same content keeps the undo history")

	// Other content drops it.
	s.Show(s.Version(), sessionReading("one\n", "three\n"), LineMatcher{})
	assert.False(t, s.CanRedo(), "changed content drops the undo history")
	assert.Equal(t, "three\n", s.Document(SideNew).Content())
}

func TestEditSessionReloadDropsTheEditsSoTheNextReadingTakesTheFile(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("one\n", "two\n"))
	s.Take(map[int]bool{0: true}, map[int]bool{})

	s.Reload(SideNew)
	assert.False(t, s.Modified(SideNew))
	s.Show(s.Version(), sessionReading("one\n", "changed elsewhere\n"), LineMatcher{})
	assert.Equal(t, "changed elsewhere\n", s.Document(SideNew).Content())
	assert.False(t, s.CanUndo())
}

func TestEditSessionReadingStates(t *testing.T) {
	s := NewEditSession("a.txt", git_commands.ComparisonCommittedWorking)
	assert.False(t, s.CanEdit(), "nothing can be edited before the first reading")
	assert.False(t, s.Unavailable(), "a file that was never read is loading, not unavailable")

	s.Show(s.Version(), Reading{Old: Document{Exists: true, Lines: []Line{{Text: "one"}}}, New: Document{Exists: true}}, LineMatcher{})
	assert.True(t, s.CanEdit())

	s.MarkUnavailable()
	assert.False(t, s.CanEdit(), "a file shown as Git's diff can't be edited")
	assert.True(t, s.Unavailable())
}

func TestEditSessionRefusesToActOnRowsDrawnFromAnOlderVersion(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("one\n", "two\n"))
	before := s.Version()
	assert.True(t, s.Take(map[int]bool{0: true}, map[int]bool{}))
	assert.False(t, s.RowsAreCurrent(), "the rows on screen predate the edit until a render shows it")
	assert.False(t, s.Take(map[int]bool{0: true}, map[int]bool{}), "a take of rows drawn before the edit takes the wrong lines")

	// A render that was started before the edit and only now shows its rows must not put its sides
	// into the session, which holds the edit.
	s.Show(before, sessionReading("x\n", "y\n"), LineMatcher{})
	assert.Equal(t, "one\ntwo\n", s.Document(SideNew).Content(), "a stale reading is not taken")
	assert.False(t, s.RowsAreCurrent())
}

func TestEditSessionCreatesAFileWithTheModeOfTheOtherSide(t *testing.T) {
	reading := sessionReading("one\n", "")
	reading.Modes = [2]string{"100755", ""}
	s := newSession(git_commands.ComparisonCommittedWorking, reading)
	assert.Equal(t, "100755", s.CreationMode(SideNew), "a deleted executable restored keeps its mode")

	reading.Modes = [2]string{"", ""}
	s = newSession(git_commands.ComparisonCommittedWorking, reading)
	assert.Equal(t, "100644", s.CreationMode(SideNew), "with no other file, a regular file is created")
}

func TestSwitchActiveToMatchPutsTheCursorOnTheMatchingLine(t *testing.T) {
	// The staged side has one line more above "b" than the working side: the cursor on the working "b"
	// moves to the staged "b" when the side switches, and back again.
	s := newSession(git_commands.ComparisonStagedWorking, sessionReading("x\na\nb\n", "a\nb\n"))
	s.ActiveEditor().MoveTo(Position{Line: 1}, false)
	s.SwitchActiveToMatch()
	assert.Equal(t, SideOld, s.Active())
	assert.Equal(t, Position{Line: 2}, s.ActiveEditor().Caret().Cursor, "the staged line that matches the working line b")
	s.SwitchActiveToMatch()
	assert.Equal(t, SideNew, s.Active())
	assert.Equal(t, Position{Line: 1}, s.ActiveEditor().Caret().Cursor)
}

func TestEditSessionTakeEditingKeepsCaretAndIsSeparateFromTyping(t *testing.T) {
	s := newSession(git_commands.ComparisonCommittedWorking, sessionReading("old\n", "new\n"))
	e := s.ActiveEditor()
	e.MoveTo(Position{Line: 0, Offset: 2}, false)
	before := e.Caret()
	assert.True(t, s.TakeEditing(map[int]bool{0: true}, map[int]bool{0: true}, true))
	assert.Equal(t, "old\n", s.Document(SideNew).Content())
	assert.True(t, s.Edit(func(e *TextEditor) bool { return e.Type("!") }))
	assert.True(t, s.Edit((*TextEditor).Undo))
	assert.Equal(t, "old\n", s.Document(SideNew).Content())
	assert.True(t, s.Edit((*TextEditor).Undo))
	assert.Equal(t, "new\n", s.Document(SideNew).Content())
	assert.Equal(t, before, e.Caret())
	assert.False(t, s.Modified(SideNew))
}

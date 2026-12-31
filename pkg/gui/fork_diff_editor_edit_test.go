package gui

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/stretchr/testify/assert"
)

// newEditorTestSession returns a session of the comparison whose rows are on screen, as the diff
// editor sees them: the first reading was drawn, so that the keys may act on it.
func newEditorTestSession(oldText string, newText string) *filediff.EditSession {
	s := filediff.NewEditSession("a.txt", git_commands.ComparisonStagedWorking)
	reading := filediff.Reading{
		Old:     filediff.NewDocument(oldText),
		New:     filediff.NewDocument(newText),
		Index:   git_commands.TreeEntry{Path: "a.txt", Mode: "100644", Object: "index-object"},
		Working: git_commands.SideContent{Exists: true, Text: newText},
	}
	s.Show(s.Version(), reading, filediff.LineMatcher{})
	return s
}

// TestEditorUndoRestoresTheSelectionOfTheStep is the editor's undo: after a selection is typed over, the
// undo must put the selection back where the step found it, not drop it as a resync of the rows does.
func TestEditorUndoRestoresTheSelectionOfTheStep(t *testing.T) {
	s := newEditorTestSession("a\nb\n", "x\ny\n")
	editor := s.ActiveEditor()
	editor.SelectAll()
	before := editor.Caret()
	assert.True(t, s.Edit(func(e *filediff.TextEditor) bool { return e.Type("Q") }))
	s.ShowEdited()

	g := &Gui{}
	g.runEditKey(s, editKey{op: editUndo}, diffEditorScreen{width: 40, height: 10})

	assert.Equal(t, "x\ny\n", s.Document(filediff.SideNew).Content())
	assert.Equal(t, before, editor.Caret(), "the undo puts back the selection the step was typed over")
}

// TestEditorRedoRestoresTheSelectionOfTheStep is the same for redo: the selection the step left is
// selected again.
func TestEditorRedoRestoresTheSelectionOfTheStep(t *testing.T) {
	s := newEditorTestSession("a\nb\n", "x\ny\n")
	editor := s.ActiveEditor()
	editor.SelectAll()
	assert.True(t, s.Edit(func(e *filediff.TextEditor) bool { return e.Type("Q") }))
	s.ShowEdited()
	afterStep := editor.Caret()
	g := &Gui{}
	g.runEditKey(s, editKey{op: editUndo}, diffEditorScreen{width: 40, height: 10})
	s.ShowEdited()

	g.runEditKey(s, editKey{op: editRedo}, diffEditorScreen{width: 40, height: 10})

	assert.Equal(t, "Q", s.Document(filediff.SideNew).Content())
	assert.Equal(t, afterStep, editor.Caret(), "the redo puts the cursor back where the step left it")
}

// newEditorTestGui returns a gui whose diff editor runs its colouring's pass on the fake clock, as the gui does
// once the editor is connected.
func newEditorTestGui(clock *fakeClock) *Gui {
	g := &Gui{}
	g.diffEditor.hooks = clock.hooks()
	g.diffEditor.pass = newHighlightPass(g.diffEditor.hooks)
	return g
}

// editorTestScreen is a screen that wraps a line of the test's long text: 40 columns, side by side.
var editorTestScreen = diffEditorScreen{width: 40, height: 10, opts: diffEditorOptions{
	layout:     config.DiffLayoutSideBySide,
	tabWidth:   4,
	appearance: fileHighlightAppearance{trueColor: true},
}}

// TestVerticalMovesWalkTheScreenLinesOfAWrappedLineAndKeepTheColumn: Down and Up move a screen line at a
// time through a wrapped line, keep the column they start from across moves, and any other key drops it.
func TestVerticalMovesWalkTheScreenLinesOfAWrappedLineAndKeepTheColumn(t *testing.T) {
	s := newEditorTestSession("x\n", "abcdefghijklmnopqrstuvwxyz0123\nzz\n")
	editor := s.ActiveEditor()
	g := newEditorTestGui(&fakeClock{})
	at := func(line, offset int) filediff.Position { return filediff.Position{Line: line, Offset: offset} }

	g.runEditKey(s, editKey{op: editDown}, editorTestScreen)
	assert.Equal(t, at(0, 17), editor.Caret().Cursor, "down goes to the next screen line of the wrapped line")

	// A Right is a move of its own, which drops the column the vertical moves keep, so the next Up keeps column five.
	for range 5 {
		g.runEditKey(s, editKey{op: editRight}, editorTestScreen)
	}
	assert.Equal(t, at(0, 22), editor.Caret().Cursor)
	g.runEditKey(s, editKey{op: editUp}, editorTestScreen)
	assert.Equal(t, at(0, 5), editor.Caret().Cursor, "up from the second screen line goes to the first, at column five")
	g.runEditKey(s, editKey{op: editDown}, editorTestScreen)
	assert.Equal(t, at(0, 22), editor.Caret().Cursor, "the next screen line is at the column the moves kept")
	g.runEditKey(s, editKey{op: editDown}, editorTestScreen)
	assert.Equal(t, at(1, 2), editor.Caret().Cursor, "a short line below ends at its end, which the column is past")
	g.runEditKey(s, editKey{op: editUp}, editorTestScreen)
	assert.Equal(t, at(0, 22), editor.Caret().Cursor, "and the column is still the one kept")
	g.runEditKey(s, editKey{op: editLeft}, editorTestScreen)
	assert.False(t, g.diffEditor.hasWantX, "a move to the left drops the column the vertical moves keep")
}

// TestPageMovesWalkTheScreenByTheHeightOfTheView: PageDown moves by the height of the view in screen lines.
func TestPageMovesWalkTheScreenByTheHeightOfTheView(t *testing.T) {
	s := newEditorTestSession("x\n", "abcdefghijklmnopqrstuvwxyz0123\nzz\n")
	g := newEditorTestGui(&fakeClock{})
	screen := editorTestScreen
	screen.height = 1
	g.runEditKey(s, editKey{op: editPageDown}, screen)
	assert.Equal(t, filediff.Position{Line: 0, Offset: 17}, s.ActiveEditor().Caret().Cursor)
	g.runEditKey(s, editKey{op: editPageDown}, screen)
	assert.Equal(t, filediff.Position{Line: 1, Offset: 0}, s.ActiveEditor().Caret().Cursor)
}

// TestTheLayoutIsKeptWhileTheContentDoesNotChange: a key that does not change the text keeps the layout, and the
// colouring of the sides is kept too, through a width change that makes a new layout of the same text.
func TestTheLayoutIsKeptWhileTheContentDoesNotChange(t *testing.T) {
	s := newEditorTestSession("x\n", "abcdefghijklmnopqrstuvwxyz0123\nzz\n")
	clock := &fakeClock{}
	d := &diffEditorState{hooks: clock.hooks()}
	d.pass = newHighlightPass(d.hooks)

	first := d.layoutFor(s, editorTestScreen)
	assert.Same(t, first, d.layoutFor(s, editorTestScreen), "the same screen gives the same layout")
	colouring := d.highlights[filediff.SideNew]

	wider := editorTestScreen
	wider.width = 60
	assert.NotSame(t, first, d.layoutFor(s, wider), "a new width lays the text out again")
	assert.Same(t, colouring, d.highlights[filediff.SideNew], "and keeps the colouring of the same content")
	assert.Len(t, clock.background, 2, "the first drawing starts the pass of the two sides at once, and the same content does not start another")
}

func TestEditorTakeBlockWithGapAndUndoRestoresCaret(t *testing.T) {
	s := newEditorTestSession("before\nremoved\nafter\n", "before\nafter\n")
	g := newEditorTestGui(&fakeClock{})
	e := s.ActiveEditor()
	e.MoveTo(filediff.Position{Line: 0, Offset: 2}, false)
	g.runEditKey(s, editKey{op: editNextChange}, editorTestScreen)
	assert.Equal(t, filediff.Position{Line: 1}, e.Caret().Cursor, "the gap's caret is at its insertion point")
	g.runEditKey(s, editKey{op: editBlock}, editorTestScreen)
	before := e.Caret()
	g.runEditKey(s, editKey{op: editTake}, editorTestScreen)
	assert.Equal(t, "before\nremoved\nafter\n", s.Document(filediff.SideNew).Content())
	assert.True(t, s.Modified(filediff.SideNew))
	s.ShowEdited()
	g.runEditKey(s, editKey{op: editUndo}, editorTestScreen)
	assert.Equal(t, "before\nafter\n", s.Document(filediff.SideNew).Content())
	assert.Equal(t, before, e.Caret())
	assert.False(t, s.Modified(filediff.SideNew))
}

func TestEditorTakeWholeSelectedLines(t *testing.T) {
	s := newEditorTestSession("a\nold\nz\n", "a\nnew\nz\n")
	g := newEditorTestGui(&fakeClock{})
	e := s.ActiveEditor()
	e.MoveTo(filediff.Position{Line: 1}, false)
	e.MoveTo(filediff.Position{Line: 2}, true)
	g.runEditKey(s, editKey{op: editTake}, editorTestScreen)
	assert.Equal(t, "a\nold\nz\n", s.Document(filediff.SideNew).Content())
}

func TestEditorBlockToggleRestoresOriginalRowAndColumn(t *testing.T) {
	s := newEditorTestSession("before\nold1\nold2\nafter\n", "before\nnew1\nnew2\nafter\n")
	g := newEditorTestGui(&fakeClock{})
	e := s.ActiveEditor()
	origin := filediff.Position{Line: 2, Offset: 2}
	e.MoveTo(origin, false)
	g.runEditKey(s, editKey{op: editBlock}, editorTestScreen)
	assert.Equal(t, "new1\nnew2\n", e.SelectedText())
	g.runEditKey(s, editKey{op: editBlock}, editorTestScreen)
	assert.False(t, e.Selected())
	assert.Equal(t, origin, e.Caret().Cursor)
	g.runEditKey(s, editKey{op: editTake}, editorTestScreen)
	assert.Equal(t, "before\nnew1\nold2\nafter\n", s.Document(filediff.SideNew).Content())
}

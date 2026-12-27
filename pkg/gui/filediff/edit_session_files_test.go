package filediff

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/stretchr/testify/assert"
)

func TestFilePairSession(t *testing.T) {
	left := git_commands.SideContent{Exists: true, Text: "one\n"}
	right := git_commands.SideContent{Exists: true, Text: "two\n"}
	reading := Reading{
		Old:   NewDocument(left.Text),
		New:   NewDocument(right.Text),
		Files: [2]git_commands.SideContent{left, right},
		Modes: [2]string{"100755", "100644"},
	}
	session := NewFilePairSession("/a/left", "/b/right")

	assert.True(t, session.OfFiles())
	assert.True(t, session.BothSidesEditable(), "before anything is read")
	assert.Equal(t, SideNew, session.Active())
	assert.Equal(t, "/b/right", session.Path())
	assert.Equal(t, "/a/left", session.FilePath(SideOld))

	session.Show(session.Version(), reading, LineMatcher{})
	for _, side := range []Side{SideOld, SideNew} {
		assert.True(t, session.Editable(side))
		assert.False(t, session.IsIndexSide(side))
		assert.False(t, session.IsWorkingSide(side))
	}
	assert.Equal(t, left, session.DiskState(SideOld))
	assert.Equal(t, right, session.DiskState(SideNew))
	// A side that was removed gets its own mode back, not the other file's.
	assert.Equal(t, "100755", session.CreationMode(SideOld))
	assert.Equal(t, "100644", session.CreationMode(SideNew))

	// An edited side keeps the state it was loaded in, and the other one takes what is read.
	assert.True(t, session.Edit(func(editor *TextEditor) bool { return editor.Type("X") }))
	changed := reading
	changed.Old = NewDocument("new left\n")
	changed.New = NewDocument("new right\n")
	changed.Files = [2]git_commands.SideContent{{Exists: true, Text: "new left\n"}, {Exists: true, Text: "new right\n"}}
	session.Show(session.Version(), changed, LineMatcher{})
	assert.Equal(t, changed.Files[SideOld], session.DiskState(SideOld))
	assert.Equal(t, right, session.DiskState(SideNew))
	assert.Equal(t, "Xtwo\n", session.Document(SideNew).Content())

	saved := git_commands.SideContent{Exists: true, Text: "Xtwo\n"}
	session.Saved(SideNew, git_commands.TreeEntry{}, saved)
	assert.False(t, session.AnyModified())
	assert.Equal(t, saved, session.DiskState(SideNew))
}

func TestSessionSideWithoutFile(t *testing.T) {
	empty := git_commands.SideContent{Exists: true}
	reading := Reading{
		Old:   NewDocument(""),
		New:   NewDocument(""),
		Files: [2]git_commands.SideContent{empty, empty},
		Modes: [2]string{"100644", "100644"},
	}
	session := NewFilePairSession("", "")
	session.Show(session.Version(), reading, LineMatcher{})

	assert.Equal(t, "", session.Path())
	assert.False(t, session.AnyModified())
	assert.True(t, session.Document(SideNew).Exists)

	// Text that is typed and removed again leaves nothing unsaved.
	assert.True(t, session.Edit(func(editor *TextEditor) bool { return editor.Type("X") }))
	assert.True(t, session.Modified(SideNew))
	assert.True(t, session.Edit((*TextEditor).Backspace))
	assert.False(t, session.AnyModified())

	// A reading leaves the typed text alone.
	assert.True(t, session.Edit(func(editor *TextEditor) bool { return editor.Type("typed") }))
	session.Show(session.Version(), reading, LineMatcher{})
	assert.Equal(t, "typed", session.Document(SideNew).Content())

	saved := git_commands.SideContent{Exists: true, Text: "typed"}
	session.SavedAs(SideNew, "/b/right", saved)
	assert.Equal(t, "/b/right", session.FilePath(SideNew))
	assert.Equal(t, "", session.FilePath(SideOld))
	assert.Equal(t, "/b/right", session.Path())
	assert.Equal(t, saved, session.DiskState(SideNew))
	assert.False(t, session.AnyModified())

	// The history survives the save, and undoing past it leaves the side unsaved.
	session.ShowEdited()
	_, ok := session.Undo()
	assert.True(t, ok)
	assert.True(t, session.Modified(SideNew))

	// The old side's file names the session while the new one has none.
	left := NewFilePairSession("", "")
	left.Show(left.Version(), reading, LineMatcher{})
	left.SavedAs(SideOld, "/a/left", empty)
	assert.Equal(t, "/a/left", left.Path())
}

func TestUnifiedDiff(t *testing.T) {
	old := NewDocument("a\nb\nc\n")
	changed := NewDocument("a\nB\nc\nd")
	diff := UnifiedDiff("dir/f", old, changed, LineMatcher{}.Match(old.Lines, changed.Lines))

	assert.Equal(t, "diff --git a/dir/f b/dir/f\n--- a/dir/f\n+++ b/dir/f\n@@ -1,3 +1,4 @@\n a\n-b\n+B\n c\n+d\n", diff)
}

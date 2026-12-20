package mergeview

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

func TestSessionTakeTypeUndo(t *testing.T) {
	raw := "<<<<<<< J\nj\n=======\nk\n>>>>>>> K\n"
	m, err := NewModel(modelDocs("b\n", "j\n", "k\n", raw), true, 7)
	if err != nil {
		t.Fatal(err)
	}
	s := NewSession(m, 4)
	if err := s.Edit(func(e *filediff.TextEditor) bool { return e.Type("oops") }); err == nil || s.Buffer.Modified() {
		t.Fatal("edited markers")
	}
	if err := s.Take(0, 1, 1); err != nil {
		t.Fatal(err)
	}
	for _, ch := range "foo" {
		if err := s.Edit(func(e *filediff.TextEditor) bool { return e.Type(string(ch)) }); err != nil {
			t.Fatal(err)
		}
	}
	if s.Buffer.Document().Content() != "fooj\n" {
		t.Fatal(s.Buffer.Document())
	}
	s.Undo()
	if m.Docs[3].Content() != "j\n" || m.Conflicts[0].Unresolved {
		t.Fatal("bad typing undo")
	}
	s.Undo()
	if m.Docs[3].Content() != raw || !m.Conflicts[0].Unresolved {
		t.Fatal("bad take undo")
	}
	s.Redo()
	s.Redo()
	if m.Docs[3].Content() != "fooj\n" || m.Conflicts[0].Unresolved {
		t.Fatal("bad redo")
	}
}

func TestSessionOrderedTakeAndInsertion(t *testing.T) {
	m, err := NewModel(modelDocs("b\n", "j\n", "k\n", "<<<<<<< J\nj\n=======\nk\n>>>>>>> K\n"), true, 7)
	if err != nil {
		t.Fatal(err)
	}
	s := NewSession(m, 4)
	if err = s.Take(0, 1, 2, 1); err != nil {
		t.Fatal(err)
	}
	if m.Docs[3].Content() != "k\nj\n" {
		t.Fatal(m.Docs[3])
	}
	if err = s.Insert(1, filediff.SplitLines("a\n")); err != nil {
		t.Fatal(err)
	}
	if m.Docs[3].Content() != "k\na\nj\n" {
		t.Fatal(m.Docs[3])
	}
	s.Undo()
	s.Undo()
	if !m.Conflicts[0].Unresolved {
		t.Fatal("lost original conflict")
	}
}

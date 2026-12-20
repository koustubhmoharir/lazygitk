package mergeview

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

func modelDocs(base, j, k, final string) [4]filediff.Document {
	return [4]filediff.Document{filediff.NewDocument(base), filediff.NewDocument(j), filediff.NewDocument(k), filediff.NewDocument(final)}
}

func TestModelMarkersAndRestore(t *testing.T) {
	for _, tc := range []struct {
		name, base, j, k, final string
		size                    int
	}{
		{"diff3 custom CRLF", "before\r\nbase\r\nafter", "before\r\nmine\r\nafter", "before\r\ntheirs\r\nafter", "before\r\n<<<< mine\r\nmine\r\n|||| base\r\nbase\r\n====\r\ntheirs\r\n>>>> theirs\r\nafter", 4},
		{"empty side", "before\nbase\nafter\n", "before\nafter\n", "before\ntheirs\nafter\n", "before\n<<<<<<< mine\n=======\ntheirs\n>>>>>>> theirs\nafter\n", 7},
		{"add add", "", "mine\n", "theirs\n", "<<<<<<< mine\nmine\n=======\ntheirs\n>>>>>>> theirs\n", 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			docs := modelDocs(tc.base, tc.j, tc.k, tc.final)
			m, err := NewModel(docs, true, tc.size)
			if err != nil {
				t.Fatal(err)
			}
			if len(m.Conflicts) != 1 || !m.Conflicts[0].Unresolved {
				t.Fatalf("conflicts: %+v", m.Conflicts)
			}
			if m.Docs[3].Content() != tc.final {
				t.Fatal("marker bytes changed")
			}
			c := m.Conflicts[0]
			for _, r := range m.Rows[c.Start:c.End] {
				if r.Line[3] != -1 {
					t.Fatalf("marker exposed: %+v", r)
				}
			}
			saved := append([]Conflict(nil), m.Conflicts...)
			if err := m.Replace(c.Start, c.End, 1); err != nil {
				t.Fatal(err)
			}
			if m.Conflicts[0].Unresolved {
				t.Fatal("take did not resolve")
			}
			m.Restore(docs[3], saved)
			if !m.Conflicts[0].Unresolved || m.Docs[3].Content() != tc.final {
				t.Fatal("restore failed")
			}
		})
	}
}

func TestModelPartialSaveReopen(t *testing.T) {
	base := "a\nb0\nx\nb1\nz\n"
	j := "a\nj0\nx\nj1\nz\n"
	k := "a\nk0\nx\nk1\nz\n"
	final := "a\n<<<<<<< mine\nj0\n=======\nk0\n>>>>>>> theirs\nx\n<<<<<<< mine\nj1\n=======\nk1\n>>>>>>> theirs\nz\n"
	docs := modelDocs(base, j, k, final)
	m, err := NewModel(docs, true, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Conflicts) != 2 {
		t.Fatalf("conflicts: %+v", m.Conflicts)
	}
	c := m.Conflicts[0]
	if err = m.Replace(c.Start, c.End, 1); err != nil {
		t.Fatal(err)
	}
	want := "a\nj0\nx\n<<<<<<< mine\nj1\n=======\nk1\n>>>>>>> theirs\nz\n"
	if got := m.Docs[3].Content(); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	docs[3] = m.Docs[3]
	reopened, err := NewModel(docs, true, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.Conflicts) != 1 || !reopened.Conflicts[0].Unresolved || reopened.Docs[3].Content() != want {
		t.Fatal("partial save did not reopen")
	}
}

func TestModelManualUpdateAndLiteralMarkers(t *testing.T) {
	raw := "before\n<<<<<<< example\na\n=======\nb\n>>>>>>> example\nafter\n"
	m, err := NewModel(modelDocs("before\nafter\n", "before\nafter\n", "before\nafter\n", raw), false, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Conflicts) != 0 || m.Docs[3].Content() != raw {
		t.Fatal("historical marker interpreted")
	}
	updated := filediff.NewDocument(strings.Replace(raw, "before", "edited", 1))
	if err = m.Update(updated); err != nil {
		t.Fatal(err)
	}
	if m.Docs[3].Content() != updated.Content() {
		t.Fatal("manual edit lost")
	}
	m.Restore(filediff.NewDocument(raw), nil)
	if m.Docs[3].Content() != raw {
		t.Fatal("restore lost text")
	}
}

func TestModelMalformedMarkers(t *testing.T) {
	_, err := NewModel(modelDocs("", "", "", "<<<<<<< mine\na\n=======\nb\n"), true, 7)
	if err == nil {
		t.Fatal("accepted incomplete marker")
	}
}

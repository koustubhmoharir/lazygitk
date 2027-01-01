package mergeview

import (
	"errors"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/stretchr/testify/assert"
)

// wantRefusal checks that err is a refusal for reason, and returns it.
func wantRefusal(t *testing.T, err error, reason Reason) Refusal {
	t.Helper()
	var r Refusal
	if !errors.As(err, &r) || r.Reason != reason {
		t.Fatalf("got %v, want a refusal for reason %d", err, reason)
	}
	return r
}

func TestMarkersThatAreDamagedAreReportedAtTheirLine(t *testing.T) {
	for _, tc := range []struct {
		name, base, j, k, final string
		line                    int
	}{
		{"incomplete", "", "", "", "a\n<<<<<<< mine\nx\n=======\ny\n", 2},
		{"ambiguous", "", "", "", "<<<<<<< mine\na\n=======\n=======\n>>>>>>> theirs\n", 4},
		{"edited inside its markers", "", "j1\n", "k\n", "<<<<<<< J\nj2\n=======\nk\n>>>>>>> K\n", 1},
		{"no longer matches its input", "", "j1\nextra\n", "k\n", "x\n<<<<<<< J\nj1\n=======\nk\n>>>>>>> K\n", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewModel(modelDocs(tc.base, tc.j, tc.k, tc.final), true, 7)
			r := wantRefusal(t, err, MarkersDamaged)
			assert.Equal(t, tc.line, r.Line)
		})
	}
}

// conflictSession is a session on a file with one unresolved conflict in the middle.
func conflictSession(t *testing.T) *Session {
	t.Helper()
	final := "z\n<<<<<<< J\nJ1\nJ2\n=======\nK\n>>>>>>> K\ny\n"
	m, err := NewModel(modelDocs("z\nb\ny\n", "z\nJ1\nJ2\ny\n", "z\nK\ny\n", final), true, 7)
	if err != nil {
		t.Fatal(err)
	}
	return NewSession(m, 4)
}

func TestTakingRowsRefusesTheSelectionsThatCannotBeTaken(t *testing.T) {
	s := conflictSession(t)
	c := s.Model.Conflicts[0]
	assert.Equal(t, 1, c.Start)
	// The conflict has two rows, so that one of them can be selected alone.
	assert.Equal(t, 2, c.End-c.Start)

	wantRefusal(t, s.Take(0, c.Start+1, 1), MixedConflict)
	wantRefusal(t, s.Take(c.Start, c.Start+1, 1), PartialConflict)
}

func TestInsertingRefusesWhatCannotBeInserted(t *testing.T) {
	s := conflictSession(t)
	c := s.Model.Conflicts[0]

	wantRefusal(t, s.Insert(0, nil), NoLinesToInsert)
	wantRefusal(t, s.Insert(c.from[3]+1, []filediff.Line{{Text: "x", Ending: "\n"}}), InsertIntoConflict)
}

func TestInsertingOutOfRangeIsABug(t *testing.T) {
	s := conflictSession(t)
	err := s.Insert(999, []filediff.Line{{Text: "x", Ending: "\n"}})
	var r Refusal
	assert.False(t, errors.As(err, &r))
	assert.True(t, strings.Contains(err.Error(), "Bug in lazygitk"), err.Error())
}

func TestEditingAcrossAnUnresolvedConflictIsRefused(t *testing.T) {
	s := conflictSession(t)
	// Deleting the first marker line of the unresolved conflict reaches into it.
	lines := s.Model.Docs[3].Lines
	lines = append(lines[:1:1], lines[2:]...)
	var content strings.Builder
	for _, l := range lines {
		content.WriteString(l.Text + l.Ending)
	}
	err := s.Model.Update(filediff.NewDocument(content.String()))
	wantRefusal(t, err, EditAcrossConflicts)
}

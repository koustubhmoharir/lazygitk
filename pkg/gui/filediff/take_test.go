package filediff

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

// indexSet returns the set of the given line indices.
func indexSet(indices ...int) map[int]bool {
	set := make(map[int]bool, len(indices))
	for _, i := range indices {
		set[i] = true
	}
	return set
}

// takeInto takes the selected lines into the target, using the blocks of the matcher, and
// returns the target after the take.
func takeInto(t *testing.T, matcher Matcher, oldDoc, newDoc Document, target Side, selectedOld, selectedNew map[int]bool) Document {
	t.Helper()
	blocks := matcher.Match(oldDoc.Lines, newDoc.Lines)
	edit := Take(oldDoc, newDoc, blocks, target, selectedOld, selectedNew)
	targetDoc := newDoc
	if target == SideOld {
		targetDoc = oldDoc
	}
	buffer := NewBuffer(targetDoc)
	buffer.Apply(edit)
	return buffer.Document()
}

func TestTakeRules(t *testing.T) {
	absent := Document{}
	tests := []struct {
		name        string
		matcher     Matcher
		oldDoc      Document
		newDoc      Document
		target      Side
		selectedOld []int
		selectedNew []int
		want        Document
	}{
		{
			name:        "target new puts back a selected old line",
			oldDoc:      NewDocument("a\nb\nc\n"),
			newDoc:      NewDocument("a\nc\n"),
			target:      SideNew,
			selectedOld: []int{1},
			want:        NewDocument("a\nb\nc\n"),
		},
		{
			name:        "target new removes a selected new line",
			oldDoc:      NewDocument("a\nb\nc\n"),
			newDoc:      NewDocument("a\nX\nc\n"),
			target:      SideNew,
			selectedNew: []int{1},
			want:        NewDocument("a\nc\n"),
		},
		{
			name:        "target new keeps unselected new lines after the restored old lines",
			oldDoc:      NewDocument("a\nb\nc\n"),
			newDoc:      NewDocument("a\nX\nY\nc\n"),
			target:      SideNew,
			selectedOld: []int{1},
			selectedNew: []int{1},
			want:        NewDocument("a\nb\nY\nc\n"),
		},
		{
			name:        "target old adds a selected new line after the unselected old lines",
			oldDoc:      NewDocument("a\nb\nc\n"),
			newDoc:      NewDocument("a\nX\nY\nc\n"),
			target:      SideOld,
			selectedNew: []int{1},
			want:        NewDocument("a\nb\nX\nc\n"),
		},
		{
			name:        "target old removes a selected old line",
			oldDoc:      NewDocument("a\nb\nc\n"),
			newDoc:      NewDocument("a\nX\nc\n"),
			target:      SideOld,
			selectedOld: []int{1},
			want:        NewDocument("a\nc\n"),
		},
		{
			name:        "target old takes the selected new line in place of the selected old line",
			oldDoc:      NewDocument("a\nb\nc\n"),
			newDoc:      NewDocument("a\nX\nY\nc\n"),
			target:      SideOld,
			selectedOld: []int{1},
			selectedNew: []int{1},
			want:        NewDocument("a\nX\nc\n"),
		},
		{
			name:        "selected lines outside the blocks change nothing",
			oldDoc:      NewDocument("a\nb\nc\n"),
			newDoc:      NewDocument("a\nX\nc\n"),
			target:      SideNew,
			selectedOld: []int{0, 2},
			selectedNew: []int{0, 2},
			want:        NewDocument("a\nX\nc\n"),
		},
		{
			name:        "taking everything from an absent file makes the target absent",
			oldDoc:      NewDocument("a\n"),
			newDoc:      absent,
			target:      SideOld,
			selectedOld: []int{0},
			want:        absent,
		},
		{
			name:        "taking everything from a file that exists but is empty keeps it existing",
			oldDoc:      NewDocument("a\n"),
			newDoc:      NewDocument(""),
			target:      SideOld,
			selectedOld: []int{0},
			want:        NewDocument(""),
		},
		{
			name:        "absent target gains lines and comes to exist",
			oldDoc:      absent,
			newDoc:      NewDocument("a\n"),
			target:      SideOld,
			selectedNew: []int{0},
			want:        NewDocument("a\n"),
		},
		{
			name:        "taking everything gives the other side's endings, with no final newline",
			oldDoc:      NewDocument("a\r\nb"),
			newDoc:      NewDocument("a\nc\n"),
			target:      SideNew,
			selectedOld: []int{0, 1},
			selectedNew: []int{0, 1},
			want:        NewDocument("a\r\nb"),
		},
		{
			name:        "a partial take gives an interior line the ending before it",
			oldDoc:      NewDocument("a\nb"),
			newDoc:      NewDocument("a\nc\nd\n"),
			target:      SideNew,
			selectedOld: []int{1},
			want:        NewDocument("a\nb\nc\nd\n"),
		},
		{
			// Ignoring whitespace matches the unended "b" with the new one, so the new line
			// goes after a last line that has no ending. That line must get one.
			name:        "a line added after a last line without an ending gives that line an ending",
			matcher:     LineMatcher{IgnoreWhitespace: true},
			oldDoc:      NewDocument("a\nb"),
			newDoc:      NewDocument("a\nb\nc\n"),
			target:      SideOld,
			selectedNew: []int{2},
			want:        NewDocument("a\nb\nc\n"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			matcher := tc.matcher
			if matcher == nil {
				matcher = LineMatcher{}
			}
			got := takeInto(t, matcher, tc.oldDoc, tc.newDoc, tc.target, indexSet(tc.selectedOld...), indexSet(tc.selectedNew...))
			assert.True(t, got.Equal(tc.want), "got %q, exists %v", got.Content(), got.Exists)
		})
	}
}

func TestTakeWithNothingSelectedIsEmpty(t *testing.T) {
	oldDoc := NewDocument("a\nb\n")
	newDoc := NewDocument("a\nX\n")
	blocks := LineMatcher{}.Match(oldDoc.Lines, newDoc.Lines)

	edit := Take(oldDoc, newDoc, blocks, SideNew, indexSet(), indexSet(0))

	assert.True(t, edit.IsEmpty(), "a selection outside the blocks makes no step")
}

// randomDocument returns a document that is absent one time in five, and otherwise has up to
// seven lines.
func randomDocument(r *rand.Rand) Document {
	if r.IntN(5) == 0 {
		return Document{}
	}
	return Document{Exists: true, Lines: randomLines(r, r.IntN(8))}
}

// randomSelection returns each line index of n lines, selected one time in two.
func randomSelection(r *rand.Rand, n int) map[int]bool {
	selected := make(map[int]bool)
	for i := range n {
		if r.IntN(2) == 0 {
			selected[i] = true
		}
	}
	return selected
}

// allIndices returns every line index of n lines.
func allIndices(n int) map[int]bool {
	selected := make(map[int]bool, n)
	for i := range n {
		selected[i] = true
	}
	return selected
}

// assertOnlyLastLineUnended checks that no line of the document but the last has no ending.
func assertOnlyLastLineUnended(t *testing.T, doc Document) {
	t.Helper()
	for i := 0; i+1 < len(doc.Lines); i++ {
		assert.NotEmpty(t, doc.Lines[i].Ending, "line %d has no ending in %q", i, doc.Content())
	}
}

func TestTakeRandomlyTakesEverythingAndNothingElseLost(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 300 {
		oldDoc, newDoc := randomDocument(r), randomDocument(r)
		for _, target := range []Side{SideOld, SideNew} {
			blocks := LineMatcher{}.Match(oldDoc.Lines, newDoc.Lines)
			got := takeInto(t, LineMatcher{}, oldDoc, newDoc, target, allIndices(len(oldDoc.Lines)), allIndices(len(newDoc.Lines)))
			want := newDoc
			if target == SideOld {
				want = oldDoc
			}
			if len(blocks) == 0 {
				// Nothing differs, so nothing can be selected. An absent file and an empty one
				// have no lines to select, so their existence is not compared here.
				assert.True(t, slices.Equal(got.Lines, want.Lines))
				continue
			}
			other := oldDoc
			if target == SideOld {
				other = newDoc
			}
			assert.True(t, got.Equal(other), "taking everything: got %q, want %q", got.Content(), other.Content())
		}
	}
}

func TestTakeRandomEditsUndoAndRedo(t *testing.T) {
	type step struct{ before, after Document }
	r := rand.New(rand.NewPCG(3, 4))
	for range 300 {
		oldDoc, newDoc := randomDocument(r), randomDocument(r)
		target := Side(r.IntN(2))
		targetDoc := newDoc
		if target == SideOld {
			targetDoc = oldDoc
		}
		buffer := NewBuffer(targetDoc)
		var steps []step

		// Each take is made against the documents as they are after the one before, as the
		// view does when it redraws the diff.
		for range 3 {
			blocks := LineMatcher{}.Match(oldDoc.Lines, newDoc.Lines)
			edit := Take(oldDoc, newDoc, blocks, target, randomSelection(r, len(oldDoc.Lines)), randomSelection(r, len(newDoc.Lines)))
			before := buffer.Document()
			buffer.Apply(edit)
			if edit.IsEmpty() {
				continue
			}
			assertOnlyLastLineUnended(t, buffer.Document())
			steps = append(steps, step{before: before, after: buffer.Document()})
			if target == SideOld {
				oldDoc = buffer.Document()
			} else {
				newDoc = buffer.Document()
			}
		}

		for i := len(steps) - 1; i >= 0; i-- {
			_, ok := buffer.Undo()
			assert.True(t, ok)
			assert.True(t, buffer.Document().Equal(steps[i].before), "undo of step %d: got %q", i, buffer.Document().Content())
		}
		for i := range steps {
			_, ok := buffer.Redo()
			assert.True(t, ok)
			assert.True(t, buffer.Document().Equal(steps[i].after), "redo of step %d: got %q", i, buffer.Document().Content())
		}
	}
}

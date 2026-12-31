package mergeview

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/stretchr/testify/assert"
)

func TestAlign(t *testing.T) {
	tests := []struct {
		name string
		text [4]string
		want [][4]int
	}{
		{"insertions", [4]string{"a\nb\n", "x\ny\na\nb\n", "z\na\nb\n", "a\nb\nt\n"}, [][4]int{{-1, 0, 0, -1}, {-1, 1, -1, -1}, {0, 2, 1, 0}, {1, 3, 2, 1}, {-1, -1, -1, 2}}},
		{"replacement and deletion", [4]string{"a\nb\nc\n", "a\nx\ny\nc\n", "a\nc\n", "a\nb\nc\n"}, [][4]int{{0, 0, 0, 0}, {1, 1, -1, 1}, {-1, 2, -1, -1}, {2, 3, 1, 2}}},
		{"empty base", [4]string{"", "a\n", "", "b\nc\n"}, [][4]int{{-1, 0, -1, 0}, {-1, -1, -1, 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var docs [4][]filediff.Line
			for i, s := range tt.text {
				docs[i] = filediff.SplitLines(s)
			}
			rows := new(region).align(nil, docs)
			got := make([][4]int, 0, len(rows))
			for _, row := range rows {
				got = append(got, row.Line)
				if row.Conflict != -1 {
					t.Fatal("unexpected conflict")
				}
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// The matching that is kept from one edit to the next gives the rows of a new model of the same text.
func TestEditedModelHasTheRowsOfANewOne(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	line := func() filediff.Line {
		return filediff.Line{Text: string(rune('a' + random.IntN(5))), Ending: "\n"}
	}
	for range 50 {
		var docs [4]filediff.Document
		for i := range docs {
			docs[i].Exists = true
			for range 5 + random.IntN(15) {
				docs[i].Lines = append(docs[i].Lines, line())
			}
		}
		merge := docs[1]
		edited, err := NewModel(docs, false, 0)
		assert.NoError(t, err)
		for range 20 {
			lines := slices.Clone(edited.Docs[3].Lines)
			at := random.IntN(len(lines) + 1)
			lines = slices.Replace(lines, at, min(len(lines), at+random.IntN(3)), line(), line())
			assert.NoError(t, edited.Update(filediff.Document{Exists: true, Lines: lines}))

			docs[3] = edited.Docs[3]
			fresh, err := NewModel(docs, false, 0)
			assert.NoError(t, err)
			assert.Equal(t, fresh.Rows, edited.Rows)
			assert.Equal(t, fresh.compareWith(&merge).Rows, edited.compareWith(&merge).Rows)
		}
	}
}

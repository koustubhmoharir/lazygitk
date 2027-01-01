package gocui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOccurrencePositions(t *testing.T) {
	// 10 columns inside the frame
	v := NewView("diff", 0, 0, 11, 4, OutputNormal)
	v.Wrap = true
	v.SetContent("heading\nxx one\nXX XX two\naaaaaaaaaaaa xx\nkept xx\n" + "1\n2\n3\n4\n5\n6\n7\n8")
	v.SetOccurrences("xx", []OccurrenceStop{
		{Line: 0},
		{Line: 1, Match: true},
		{Line: 3, Lines: 1, Match: true},
		{Line: 99, Match: true},
	})
	line := func(i int) int {
		if y, ok := v.OccurrenceViewLine(i); ok {
			return y
		}
		return -1
	}
	assert.Equal(t, []int{0, 1, 4, -1}, []int{line(0), line(1), line(2), line(3)},
		"a wrapped line is shown where the match is, and a line that isn't there has no place")

	matches := 0
	for y, found := range v.occurrences.byY {
		assert.Contains(t, []int{1, 4}, y, "only the stops' own lines are marked, in the same case")
		matches += len(found)
	}
	assert.Equal(t, 2, matches)

	v.SelectOccurrence(2, 3)
	assert.Equal(t, 3, v.OriginY(), "one line above it, in a view of three lines")
	assert.Equal(t, 4, v.SelectedLineIdx())
	y, ok := v.VisibleOccurrence()
	assert.True(t, ok)
	assert.Equal(t, 4, y)
	v.SetOriginY(8)
	_, ok = v.VisibleOccurrence()
	assert.False(t, ok)

	v.UpdateSearchResults("aa", nil)
	_, ok = v.VisibleOccurrence()
	assert.False(t, ok, "a search comes first")
	v.ClearSearch()

	v.ClearOccurrences()
	assert.Equal(t, 0, v.OccurrenceCount())
	assert.Equal(t, -1, line(0))
}

// An owner that wraps a line itself has it on several lines of the view.
func TestOccurrenceOnSeveralLines(t *testing.T) {
	v := NewView("diff", 0, 0, 30, 10, OutputNormal)
	v.SetContent("first part\nthen xx\nlast x\nx split")
	v.SetOccurrences("xx", []OccurrenceStop{{Line: 0, Lines: 2, Match: true}, {Line: 2, Lines: 2, Match: true}})

	y, ok := v.OccurrenceViewLine(0)
	assert.True(t, ok)
	assert.Equal(t, 1, y)
	y, ok = v.OccurrenceViewLine(1)
	assert.True(t, ok)
	assert.Equal(t, 2, y, "a match that wrapping splits is shown at the line's start")
}

func TestShortViewIsNotScrolledToAnOccurrence(t *testing.T) {
	v := NewView("diff", 0, 0, 30, 20, OutputNormal)
	v.SetContent("a\nb\nc\nd\ne xx")
	v.SetOccurrences("xx", []OccurrenceStop{{Line: 4, Match: true}})
	v.SelectOccurrence(0, 3)
	assert.Equal(t, 0, v.OriginY())
	assert.Equal(t, 4, v.SelectedLineIdx())
}

package gocui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCountedModelSearch(t *testing.T) {
	v := NewView("list", 0, 0, 40, 10, OutputNormal)
	v.Highlight = true
	v.SearchCountsModelResults = true
	v.SetContent("aa head\nbb xx +3 commits\ncc xx xx")
	// Two matches in commits that the second line stands for, and one that the third shows
	results := []SearchPosition{
		{XStart: 0, XEnd: 2, Y: 1, Hidden: true},
		{XStart: 0, XEnd: 2, Y: 1, Hidden: true},
		{XStart: 0, XEnd: 2, Y: 2},
	}
	status := func() [2]int {
		index, total := v.GetSearchStatus()
		return [2]int{index, total}
	}
	step := func(line int, move func() error, expected int) {
		t.Helper()
		v.FocusPoint(0, line, true)
		assert.NoError(t, move())
		assert.Equal(t, expected, v.searcher.currentSearchIndex)
	}

	v.UpdateSearchResults("xx", results)
	assert.Equal(t, [2]int{0, 3}, status(), "one match per result, however often the line shows it")
	assert.Equal(t, []SearchPosition{
		// Not the text of the line that hides the matches
		{XStart: 0, XEnd: 2, Y: 1, Hidden: true},
		{XStart: 3, XEnd: 5, Y: 2},
		{XStart: 6, XEnd: 8, Y: 2},
	}, v.searcher.highlights)

	// On the line that hides the current match, forwards goes to that match
	step(1, v.gotoNextMatch, 0)
	step(0, v.gotoNextMatch, 0)
	v.searcher.currentSearchIndex = 2
	step(2, v.gotoNextMatch, 0)
	// Backwards goes above the line
	step(1, v.gotoPreviousMatch, 2)
	step(2, v.gotoPreviousMatch, 1)
	assert.Equal(t, [2]int{1, 3}, status())

	// Moved lines keep the current match
	v.SetContent("aa head\nbb xx\nbb xx\ncc tail")
	v.UpdateSearchResultPositions([]SearchPosition{
		{XStart: 0, XEnd: 2, Y: 1},
		{XStart: 0, XEnd: 2, Y: 2},
		{XStart: 0, XEnd: 2, Y: 3},
	})
	assert.Equal(t, [2]int{1, 3}, status())
	assert.Equal(t, 2, v.searcher.searchPositions[1].Y)
}

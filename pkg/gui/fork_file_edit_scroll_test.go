package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEditScrollToShowMovesAsLittleAsItCan(t *testing.T) {
	// A view of 10 screen lines over 100, from the top at 20.
	assert.Equal(t, 20, scrollToShow(20, 10, 25, 100), "a line in view stays put")
	assert.Equal(t, 15, scrollToShow(20, 10, 15, 100), "a line above the view is brought to its top")
	assert.Equal(t, 21, scrollToShow(20, 10, 30, 100), "a line below the view is brought to its bottom")
	assert.Equal(t, 90, scrollToShow(20, 10, 99, 100), "the view stops at the end")
	assert.Equal(t, 0, scrollToShow(20, 10, 0, 100), "the view stops at the start")
}

func TestEditScrollToShowInAShortLayoutStaysAtTheTop(t *testing.T) {
	assert.Equal(t, 0, scrollToShow(3, 10, 2, 5))
}

func TestEditKeepRowHoldsTheCaretsDistanceFromTheTop(t *testing.T) {
	// The caret is 4 lines below the top, and a row above it vanishes, so the caret moves up a line on the
	// screen. The top moves with it, and the caret stays on the same screen row.
	top := keepRow(20, 24, 23, 10, 100)
	assert.Equal(t, 19, top)
	assert.Equal(t, 4, 23-top)
}

func TestEditKeepRowIsStillBroughtIntoViewAtTheEnd(t *testing.T) {
	// Near the end the layout can't scroll further, so the caret's row is kept as far as the end allows, and
	// scrollToShow then brings the caret into view.
	top := keepRow(80, 88, 99, 10, 100)
	assert.Equal(t, 90, top)
	assert.Equal(t, 90, scrollToShow(top, 10, 99, 100))
}

// TestScrollToShowAtOtherHeights checks that the view keeps its line in sight at heights other than ten lines.
func TestScrollToShowAtOtherHeights(t *testing.T) {
	assert.Equal(t, 27, scrollToShow(20, 4, 30, 100), "a line below a four-line view is brought to its bottom")
	assert.Equal(t, 20, scrollToShow(20, 4, 22, 100), "a line in a four-line view stays put")
	assert.Equal(t, 5, scrollToShow(20, 4, 5, 100), "a line above a four-line view is brought to its top")
	assert.Equal(t, 96, scrollToShow(0, 4, 99, 100), "a four-line view stops at the end")
}

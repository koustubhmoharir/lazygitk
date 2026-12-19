package blame

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStackStepsBackThroughBlames(t *testing.T) {
	var stack Stack
	first := Frame{Version: Version{Kind: KindWorking, Path: "a.go"}, Cursor: 3, Origin: 1}
	second := Frame{Version: Version{Kind: KindCommit, Commit: "abc", Path: "b.go"}}
	stack.Push(first)
	stack.SetColumn(9)
	stack.SetTop(3, 1)
	stack.Push(second)
	stack.SetTop(7, 5)

	assert.Equal(t, 2, stack.Len())
	top, ok := stack.Top()
	assert.True(t, ok)
	assert.Equal(t, second.Version, top.Version)

	back, ok := stack.StepBack()
	assert.True(t, ok)
	assert.Equal(t, Frame{Version: first.Version, Cursor: 3, Origin: 1, Column: 9}, back)
	assert.Equal(t, 1, stack.Len())
}

func TestStackStepBackFromFirstLeaves(t *testing.T) {
	var stack Stack
	stack.Push(Frame{Version: Version{Kind: KindStaged, Path: "a.go"}})

	_, ok := stack.StepBack()
	assert.False(t, ok, "the first blame is left, not stepped back from")
	assert.Equal(t, 1, stack.Len())
}

func TestStackClearAndEmpty(t *testing.T) {
	var stack Stack
	_, ok := stack.Top()
	assert.False(t, ok)

	stack.SetTop(1, 1) // with nothing shown, there is nothing to record
	stack.Push(Frame{Version: Version{Kind: KindWorking}})
	stack.Push(Frame{Version: Version{Kind: KindWorking}})
	stack.Clear()
	assert.Equal(t, 0, stack.Len())
}

func TestLineOfRow(t *testing.T) {
	side, line := LineOfRow(true, 4, 0)
	assert.Equal(t, SideOld, side)
	assert.Equal(t, 4, line, "a removed line is blamed where it was")

	side, line = LineOfRow(false, 4, 6)
	assert.Equal(t, SideNew, side)
	assert.Equal(t, 6, line, "an added or unchanged line is blamed where it is now")
}

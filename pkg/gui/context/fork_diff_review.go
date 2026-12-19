package context

import (
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

// DiffReview connects the main controller to the currently displayed
// built-in render. A Git fallback has no review geometry.
type DiffReview struct {
	Resize         func(width int)
	Split          bool
	BlockAnchor    int
	Comparison     string
	Path           string
	Column, Scroll int
	Text           bool
	Side           filediff.Side
	SwitchSide     func()
	Toggle         func()
	Block          func()
	Clear          func() bool
	Caret          func() (filediff.Caret, bool)
	Position       func() (filediff.Position, bool)
	Restore        func(filediff.Side, filediff.Position)
	Click          func(x, y int, extend, double bool) (gutter bool)
}

package mergeview

import "github.com/jesseduffield/lazygit/pkg/gui/filediff"

// A band contains panes sharing the same horizontal strip. Keep the
// aligned row and its wrapped offset so jumps never measure the whole file.
type (
	band     struct{ y, height int }
	origin   struct{ row, offset int }
	Viewport struct {
		origins                           map[band]origin
		lastRow, lastFocus, width, height int
		lastCaret                         filediff.Position
		hadCaret                          bool
		delta                             int
		center                            bool
	}
)

func (v *Viewport) Scroll(delta int) { v.delta += delta }
func (v *Viewport) Center()          { v.center = true }

func (p origin) shift(delta, last int, height func(int) int) origin {
	p.row = min(last, p.row)
	p.offset += delta
	for p.offset < 0 && p.row > 0 {
		p.row--
		p.offset += height(p.row)
	}
	for p.row < last && p.offset >= height(p.row) {
		p.offset -= height(p.row)
		p.row++
	}
	p.offset = max(0, min(p.offset, height(p.row)-1))
	return p
}

func (v *Viewport) position(o RenderOptions, b band, last, caretOffset int, parts func(int) []fragment) origin {
	height := func(row int) int { return len(parts(row)) }
	active := min(last, max(0, o.ActiveRow))
	target := origin{active, max(0, caretOffset)}
	p, ok := v.origins[b]
	switch {
	case !ok || v.center || v.width != o.Width || v.height != o.Height:
		p = target.shift(-b.height/2, last, height)
	case v.delta != 0:
		p = p.shift(v.delta, last, height)
	default:
		p = p.shift(0, last, height)
		moved := v.lastRow != active || o.Caret != nil && (!v.hadCaret || v.lastFocus != o.Focus || v.lastCaret != o.Caret.Cursor)
		if moved {
			bottom := p.shift(b.height-1, last, height)
			if target.row < p.row || target.row == p.row && caretOffset >= 0 && target.offset < p.offset {
				p = target
			} else if target.row > bottom.row || target.row == bottom.row && target.offset > bottom.offset {
				p = target.shift(1-b.height, last, height)
			}
		}
	}
	// Backfill at EOF, including when an edit shortens the file.
	return p.shift(b.height-1, last, height).shift(1-b.height, last, height)
}

func (v *Viewport) remember(o RenderOptions, origins map[band]origin) {
	v.origins = origins
	v.width, v.height = o.Width, o.Height
	v.lastRow, v.lastFocus = o.ActiveRow, o.Focus
	v.hadCaret = o.Caret != nil
	if v.hadCaret {
		v.lastCaret = o.Caret.Cursor
	}
	v.delta, v.center = 0, false
}

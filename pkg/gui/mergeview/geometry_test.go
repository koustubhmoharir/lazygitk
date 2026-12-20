package mergeview

import "testing"

func TestGeometryCoverage(t *testing.T) {
	for _, layout := range []Layout{'h', 'H', 'v', 'V', 'j', 'k', 't', '1', '2', '3', '4', '5', '6', '7'} {
		o := RenderOptions{Width: 100, Height: 40, Layout: layout}
		cells := make([][]bool, o.Height)
		for y := range cells {
			cells[y] = make([]bool, o.Width)
		}
		for _, r := range rectangles(o) {
			for y := r.y; y < r.y+r.h; y++ {
				for x := r.x; x < r.x+r.w; x++ {
					if cells[y][x] {
						t.Fatalf("%c overlaps at %d,%d", layout, x, y)
					}
					cells[y][x] = true
				}
			}
		}
		for y := range cells {
			for x := range cells[y] {
				if !cells[y][x] {
					t.Fatalf("%c missing %d,%d", layout, x, y)
				}
			}
		}
	}
}

func TestGeometryDividerAndResize(t *testing.T) {
	o := RenderOptions{Width: 100, Height: 40, Layout: 'h'}
	if got := Divider('h', 3, 10, 26, o); got != 2 {
		t.Fatalf("divider = %d", got)
	}
	if got := Divider('h', 2, 50, 15, o); got != 3 {
		t.Fatalf("divider = %d", got)
	}
	p := Resize(o, 1, 0, 38)
	if p[0] >= p[1] {
		t.Fatalf("crossed boundaries: %v", p)
	}
	o = RenderOptions{Width: 100, Height: 40, Layout: '7'}
	rs := rectangles(o)
	if len(rs) != 2 || rs[0].p != 0 || rs[1].p != 3 {
		t.Fatalf("merge pair: %+v", rs)
	}
	if got := Resize(o, 1, 70, 0); got[0] != 70 {
		t.Fatalf("resize: %v", got)
	}
}

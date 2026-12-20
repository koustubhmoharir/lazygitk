package mergeview

// DefaultProportions gives split positions as percentages of the full frame.
func DefaultProportions(layout Layout) [3]int {
	switch layout {
	case 'h', 'v':
		return [3]int{25, 65, 50}
	case 't':
		return [3]int{33, 67, 50}
	default:
		return [3]int{50, 50, 50}
	}
}

func geometryProportions(o RenderOptions) [3]int {
	p := o.Proportions[o.Layout]
	d := DefaultProportions(o.Layout)
	for i := range p {
		if p[i] <= 0 || p[i] >= 100 {
			p[i] = d[i]
		}
	}
	return p
}

func rectangles(o RenderOptions) []rect {
	w, h := max(0, o.Width), max(0, o.Height)
	p := geometryProportions(o)
	a, b, c := w*p[0]/100, w*p[1]/100, w*p[2]/100
	ay, by, cy := h*p[0]/100, h*p[1]/100, h*p[2]/100
	var out []rect
	add := func(x, y, w, h, p int) {
		if w > 0 && h > 0 {
			out = append(out, rect{x, y, w, h, p})
		}
	}
	switch o.Layout {
	case '1', '2', '3', '4', '5', '6', '7':
		pairs := map[Layout][2]int{'1': {0, 1}, '2': {0, 2}, '3': {0, 3}, '4': {1, 2}, '5': {1, 3}, '6': {2, 3}, '7': {0, 3}}
		q := pairs[o.Layout]
		add(0, 0, a, h, q[0])
		add(a, 0, w-a, h, q[1])
	case 'v':
		add(0, 0, a, h, 0)
		add(a, 0, b-a, cy, 1)
		add(a, cy, b-a, h-cy, 2)
		add(b, 0, w-b, h, 3)
	case 'V':
		add(0, 0, a, cy, 1)
		add(0, cy, a, h-cy, 2)
		add(a, 0, w-a, h, 3)
	case 'j', 'k':
		j, k := 1, 2
		if o.Layout == 'k' {
			j, k = k, j
		}
		add(0, 0, a, by, 0)
		add(a, 0, w-a, by, j)
		add(0, by, a, h-by, k)
		add(a, by, w-a, h-by, 3)
	case 't':
		add(0, 0, a, cy, 1)
		add(a, 0, b-a, cy, 0)
		add(b, 0, w-b, cy, 2)
		add(0, cy, w, h-cy, 3)
	case 'H':
		add(0, 0, c, ay, 1)
		add(c, 0, w-c, ay, 2)
		add(0, ay, w, h-ay, 3)
	default:
		add(0, 0, w, ay, 0)
		add(0, ay, c, by-ay, 1)
		add(c, ay, w-c, by-ay, 2)
		add(0, by, w, h-by, 3)
	}
	return out
}

// Divider identifies the split at a pane's top or left edge. Coordinates are
// frame-relative. A corner belongs to the top divider.
func Divider(layout Layout, pane, x, y int, o RenderOptions) int {
	o.Layout = layout
	for _, r := range rectangles(o) {
		if r.p != pane || x < r.x || x >= r.x+r.w || y < r.y || y >= r.y+r.h {
			continue
		}
		switch layout {
		case 'h':
			if y == r.y {
				if pane == 1 || pane == 2 {
					return 1
				}
				if pane == 3 {
					return 2
				}
			}
			if pane == 2 && x == r.x {
				return 3
			}
		case 'H':
			if pane == 3 && y == r.y {
				return 1
			}
			if pane == 2 && x == r.x {
				return 3
			}
		case 'v':
			if pane == 2 && y == r.y {
				return 3
			}
			if x == r.x {
				if pane == 1 || pane == 2 {
					return 1
				}
				if pane == 3 {
					return 2
				}
			}
		case 'V':
			if pane == 2 && y == r.y {
				return 3
			}
			if pane == 3 && x == r.x {
				return 1
			}
		case 'j', 'k':
			if (pane == 1 || pane == 2 || pane == 3) && y == r.y && r.y > 0 {
				return 2
			}
			if x == r.x && r.x > 0 {
				return 1
			}
		case 't':
			if pane == 3 && y == r.y {
				return 3
			}
			if x == r.x {
				if pane == 0 {
					return 1
				}
				if pane == 2 {
					return 2
				}
			}
		default:
			if r.x > 0 && x == r.x {
				return 1
			}
		}
	}
	return 0
}

// Resize returns percentages with enough space between major boundaries to
// prevent a pane from reversing direction.
func Resize(o RenderOptions, divider, x, y int) [3]int {
	p := geometryProportions(o)
	if divider < 1 || divider > 3 {
		return p
	}
	axisX := true
	switch o.Layout {
	case 'h', 'H':
		axisX = divider == 3
	case 'v', 'V':
		axisX = divider != 3
	case 'j', 'k':
		axisX = divider == 1
	case 't':
		axisX = divider != 3
	}
	n, pos := o.Width, x
	if !axisX {
		n, pos = o.Height, y
	}
	if n <= 0 {
		return p
	}
	value := min(95, max(5, pos*100/n))
	index := divider - 1
	if o.Layout == 'h' || o.Layout == 'v' || o.Layout == 't' {
		if index == 0 {
			value = min(value, p[1]-5)
		}
		if index == 1 {
			value = max(value, p[0]+5)
		}
	}
	p[index] = value
	return p
}

package mergeview

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"

	"github.com/rivo/uniseg"
)

type Layout rune

type RenderOptions struct {
	Viewport                                *Viewport
	Style                                   func(name string) string
	Syntax                                  func(pane, line, byteOffset int) string
	Width, Height                           int
	Layout                                  Layout
	Focus                                   int
	ActiveRow, SelectionStart, SelectionEnd int
	Titles                                  [4]string
	Reference                               int
	Proportions                             map[Layout][3]int
	Caret                                   *filediff.Caret
	Edit                                    bool
	TabWidth                                int
	Merge                                   *filediff.Document
	mergeReference                          *Model
}

func semantic(o RenderOptions, name, fallback string) string {
	if o.Style != nil {
		return o.Style(name)
	}
	return fallback
}

type Hit struct {
	Pane, Row, Column int
	Divider           int
}
type Frame struct {
	Text             string
	Hits             [][]Hit
	CursorX, CursorY int
	HasCursor        bool
}

type rect struct{ x, y, w, h, p int }

// Panes returns the roles in screen order for keyboard focus.
func Panes(l Layout) []int {
	rects := rectangles(RenderOptions{Layout: l, Width: 100, Height: 100})
	out := make([]int, 0, len(rects))
	for _, r := range rects {
		out = append(out, r.p)
	}
	return out
}

// Each glyph carries the original byte offset, even across wrapping and tabs.
type glyph struct {
	text, style string
	col, width  int
}
type fragment []glyph

// eachGlyph calls fn with the glyphs of a text from the byte offset at on, which is drawn at
// column x, until fn returns false. Each comes with the number of times that the text was
// wrapped to width up to it, and the column that the glyph before it ended at.
func eachGlyph(text string, at, x, width, tab int, fn func(line, x int, g glyph) bool) {
	line := 0
	for a := at; a < len(text); {
		b, n := filediff.ClusterEnd(text, a), 1
		s := text[a:b]
		if b-a > 1 || s[0] < ' ' || s[0] > '~' {
			ch, _ := utf8.DecodeRuneInString(s)
			if ch == '\t' {
				s = strings.Repeat(" ", max(1, tab)-x%max(1, tab))
			} else if unicode.IsControl(ch) {
				s = "?"
				if ch < 32 {
					s = "^" + string(ch+64)
				}
			}
			n = uniseg.StringWidth(s)
		}
		if n == 0 {
			a = b
			continue
		}
		if n > width {
			s = "…"
			n = 1
		}
		before := x
		if x+n > width {
			line++
			x = 0
		}
		if !fn(line, before, glyph{text: s, col: a, width: n}) {
			return
		}
		x += n
		a = b
	}
}

// wrapped is a text cut into fragments. Only the places where they start are found for all of
// them, as most fragments of a very long line are not on the screen.
type wrapped struct {
	text       string
	width, tab int
	starts     []fragmentStart
	// ink completes a glyph with its style.
	ink func(g *glyph)
}

// fragmentStart is the byte offset where a fragment starts, and the column where the one before it
// ended, which the width of a tab at the start depends on.
type fragmentStart struct{ offset, x int }

func wrapText(text string, width, tab int, ink func(g *glyph)) wrapped {
	w := wrapped{text: text, width: width, tab: tab, starts: []fragmentStart{{}}, ink: ink}
	eachGlyph(text, 0, 0, width, tab, func(line, x int, g glyph) bool {
		if line == len(w.starts) {
			w.starts = append(w.starts, fragmentStart{g.col, x})
		}
		return true
	})
	return w
}

func (w wrapped) fragment(i int) fragment {
	var out fragment
	// The first glyph of every fragment but the first is the one that wraps.
	wanted := min(i, 1)
	eachGlyph(w.text, w.starts[i].offset, w.starts[i].x, w.width, w.tab, func(line, _ int, g glyph) bool {
		if line != wanted {
			return false
		}
		w.ink(&g)
		out = append(out, g)
		return true
	})
	return out
}

// fragments are the parts of a row in one pane: the removed text, if it is shown, and the pane's
// own, which extra follows when the caret needs a fragment of its own at the end.
type fragments struct {
	texts []wrapped
	extra fragment
}

func (f fragments) count() int {
	n := 0
	for _, w := range f.texts {
		n += len(w.starts)
	}
	if f.extra != nil {
		n++
	}
	return n
}

// at returns a fragment, which is nil past the last one.
func (f fragments) at(i int) fragment {
	for _, w := range f.texts {
		if i < len(w.starts) {
			return w.fragment(i)
		}
		i -= len(w.starts)
	}
	if i == 0 {
		return f.extra
	}
	return nil
}

// caretAt returns the fragment that shows a byte offset of the pane's own text, or -1.
func (f fragments) caretAt(offset int) int {
	if f.extra != nil && offset >= f.extra[0].col {
		return f.count() - 1
	}
	last := f.texts[len(f.texts)-1]
	i := sort.Search(len(last.starts), func(i int) bool { return last.starts[i].offset > offset }) - 1
	if g := last.fragment(max(i, 0)); len(g) == 0 || g[0].col < 0 || g[0].col > offset {
		return -1
	}
	for _, w := range f.texts[:len(f.texts)-1] {
		i += len(w.starts)
	}
	return i
}

// plainText is a message in one style in place of a line.
func plainText(text string, width int, o RenderOptions, style string) fragments {
	return fragments{texts: []wrapped{wrapText(text, width, o.TabWidth, func(g *glyph) { g.style = style })}}
}

func (m *Model) line(r Row, s int) (filediff.Line, bool) {
	if s < 0 || s >= 4 {
		return filediff.Line{}, false
	}
	i := r.Line[s]
	if i < 0 || i >= len(m.Docs[s].Lines) {
		return filediff.Line{}, i >= 0 && m.lineAtEnd[s]
	}
	return m.Docs[s].Lines[i], true
}

func (m *Model) fragments(o RenderOptions, r rect, row, width int) fragments {
	rr := m.Rows[row]
	if r.p == 3 && rr.Conflict >= 0 && m.Conflicts[rr.Conflict].Unresolved {
		msg := "┊"
		if row == m.Conflicts[rr.Conflict].Start {
			msg = fmt.Sprintf("◆ Unresolved %d   x Take", rr.Conflict+1)
		}
		return plainText(msg, width, o, semantic(o, "unresolved", "1;33"))
	}
	l, ok := m.line(rr, r.p)
	ref := 0
	if r.p == 3 {
		ref = o.Reference
	}
	if o.Layout >= '1' && o.Layout <= '7' {
		for _, s := range Panes(o.Layout) {
			if s != r.p {
				ref = s
			}
		}
	}
	old, has := m.line(rr, ref)
	changed := ok != has || l != old
	ink := semantic(o, "text", "")
	emphasis := semantic(o, "changed-span", "1;30;103")
	var spans []filediff.Span
	if o.Layout < 'A' || r.p != 0 {
		if changed {
			ink = semantic(o, "added", "32")
			if r.p == 0 || o.Layout == '4' && r.p == 1 {
				ink = semantic(o, "removed", "31")
				emphasis = semantic(o, "removed-span", "1;30;103")
			}
			if has && ok {
				_, spans = filediff.ChangedSpans(old.Text, l.Text)
			}
		}
	} else if rr.Changed {
		ink = semantic(o, "changed", "33")
	}
	var out fragments
	if (o.Layout == 'H' || o.Layout == 'V') && (r.p == 1 || r.p == 2) && has && changed {
		// The gutter already marks the deletion. Keep an empty deleted
		// line distinguishable from an alignment gap.
		text := old.Text
		if text == "" {
			text = " "
		}
		style := semantic(o, "inline-removed", "31;9")
		out.texts = append(out.texts, wrapText(text, width, o.TabWidth, func(g *glyph) { g.style, g.col = style, -2 }))
	}
	if !ok {
		if len(out.texts) > 0 {
			return out
		}
		return plainText("·", width, o, semantic(o, "missing", "2"))
	}
	own := wrapText(l.Text, width, o.TabWidth, func(g *glyph) {
		g.style = ink
		for _, span := range spans {
			if g.col < span.End && g.col+1 > span.Start {
				g.style = emphasis
				break
			}
		}
		if o.Syntax == nil {
			return
		}
		if syntax := o.Syntax(r.p, rr.Line[r.p], g.col); syntax != "" {
			if g.style == "" {
				g.style = syntax
			} else {
				g.style += ";" + syntax
			}
		}
	})
	out.texts = append(out.texts, own)
	if o.Caret != nil && o.Focus == r.p && o.Caret.Cursor.Line == rr.Line[r.p] && o.Caret.Cursor.Offset == len(l.Text) {
		n := 0
		for _, g := range own.fragment(len(own.starts) - 1) {
			n += g.width
		}
		if n == width {
			out.extra = fragment{{" ", "", len(l.Text), 1}}
		}
	}
	return out
}

// Render lays out only visible rows. Adjacent panes in a band share wrapping
// heights. A vertically separate band gets its own amount of context.
func Render(m *Model, o RenderOptions) Frame {
	w, h := o.Width, o.Height
	if w < 1 || h < 1 || m == nil || len(m.Rows) == 0 {
		return Frame{}
	}
	if o.Reference == 4 && o.Merge != nil && o.Layout >= 'A' {
		// Reuse Final's row positions to compare against the original merge.
		o.mergeReference = m.compareWith(o.Merge)
		o.Reference = 0
	}
	frame := Frame{}
	if o.Caret != nil && o.Caret.Cursor.Line == len(m.Docs[o.Focus].Lines) {
		// A caret after a trailing newline has a real editable position at EOF.
		clone := *m
		clone.lineAtEnd[o.Focus] = true
		row := Row{Line: [4]int{-1, -1, -1, -1}, Conflict: -1}
		row.Line[o.Focus] = o.Caret.Cursor.Line
		// rebuild left room for the row, so that the others are not copied.
		clone.Rows = append(m.Rows, row)
		m = &clone
		o.ActiveRow = len(m.Rows) - 1
		o.mergeReference = nil
	}
	hits := make([][]Hit, h)
	cells := make([][]string, h)
	for y := range cells {
		hits[y] = make([]Hit, w)
		cells[y] = make([]string, w)
		for x := range cells[y] {
			cells[y][x] = " "
			hits[y][x] = Hit{-1, -1, -1, 0}
		}
	}
	put := func(x, y int, g glyph, hit Hit) {
		if x < 0 || x+g.width > w || y < 0 || y >= h {
			return
		}
		s := g.text
		if g.style != "" {
			s = "\x1b[" + g.style + "m" + s + "\x1b[0m"
		}
		cells[y][x] = s
		for i := range g.width {
			if i > 0 {
				cells[y][x+i] = ""
			}
			hits[y][x+i] = hit
		}
	}
	rects := rectangles(o)
	// The panes of a band ask for each other's fragments, for the height of a row.
	type part struct{ pane, row int }
	cache := map[part]fragments{}
	parts := func(r rect, i int) fragments {
		key := part{r.p, i}
		if f, ok := cache[key]; ok {
			return f
		}
		doc := m
		if r.p == 3 && o.mergeReference != nil {
			doc = o.mergeReference
		}
		f := doc.fragments(o, r, i, max(1, r.w-min(7, max(2, r.w/3))))
		cache[key] = f
		return f
	}
	bandOrigins := map[band]origin{}
	viewport := o.Viewport
	if viewport == nil {
		viewport = &Viewport{}
	}
	for _, r := range rects {
		title := o.Titles[r.p]
		if title == "" {
			title = []string{"Base", "J", "K", "Final"}[r.p]
		}
		style := semantic(o, "header", "1;37;44")
		if r.p == o.Focus {
			style = semantic(o, "header-focus", "1;30;106")
		}
		pos := 0
		rule := semantic(o, "separator", "2")
		heading := wrapText("─ "+title+" ", r.w, 1, func(g *glyph) { g.style = style })
		for _, g := range heading.fragment(0) {
			if pos == 0 {
				g.style = rule
			}
			put(r.x+pos, r.y, g, Hit{r.p, -1, -1, 0})
			pos += g.width
		}
		for ; pos < r.w; pos++ {
			put(r.x+pos, r.y, glyph{"─", rule, 0, 1}, Hit{r.p, -1, -1, 0})
		}
		if r.h < 2 {
			continue
		}
		gutter := min(7, max(2, r.w/3))
		height := func(i int) int {
			height := 1
			for _, other := range rects {
				if other.y == r.y && other.h == r.h {
					height = max(height, parts(other, i).count())
				}
			}
			return height
		}
		b := band{r.y, r.h - 1}
		top, found := bandOrigins[b]
		if !found {
			caretOffset := -1
			if o.Caret != nil && o.ActiveRow >= 0 && o.ActiveRow < len(m.Rows) {
				for _, focused := range rects {
					if focused.p != o.Focus || focused.y != r.y || focused.h != r.h {
						continue
					}
					caretOffset = parts(focused, o.ActiveRow).caretAt(o.Caret.Cursor.Offset)
				}
			}
			top = viewport.position(o, b, len(m.Rows)-1, caretOffset, height)
			bandOrigins[b] = top
		}
		first := top.row
		yy := r.y + 1 - top.offset
		for i := first; i < len(m.Rows) && yy < r.y+r.h; i++ {
			row := m.Rows[i]
			line := row.Line[r.p]
			number := true
			own := parts(r, i)
			for k := range height(i) {
				if yy >= r.y+r.h {
					break
				}
				if yy <= r.y {
					yy++
					continue
				}
				frag := own.at(k)
				removed := len(frag) > 0 && frag[0].col == -2
				label := ""
				if removed {
					label = "−"
				} else if number {
					if line >= 0 {
						label = fmt.Sprint(line + 1)
					}
					if row.Conflict >= 0 {
						if m.Conflicts[row.Conflict].Unresolved {
							label = "!" + label
						} else {
							label = "✓" + label
						}
					}
					number = false
				}
				gs := semantic(o, "gutter", "2")
				if row.Conflict >= 0 {
					gs = semantic(o, "gutter-conflict", "33")
				}
				if i == o.ActiveRow || i >= o.SelectionStart && i < o.SelectionEnd {
					gs = semantic(o, "gutter-active", "1;30;106")
					if r.p == o.Focus {
						gs = semantic(o, "gutter-focus", "1;30;103")
					}
				}
				gutterText := fmt.Sprintf("%*s ", max(1, gutter-1), label)
				for x, ch := range []rune(gutterText) {
					if x >= gutter || x >= r.w {
						break
					}
					if x == 0 && r.x > 0 {
						put(r.x, yy, glyph{"│", rule, 0, 1}, Hit{r.p, i, -1, 0})
						continue
					}
					put(r.x+x, yy, glyph{string(ch), gs, 0, 1}, Hit{r.p, i, -1, 0})
				}
				x := r.x + gutter
				end := 0
				if line >= 0 && line < len(m.Docs[r.p].Lines) {
					end = len(m.Docs[r.p].Lines[line].Text)
				}
				if len(frag) == 0 || frag[len(frag)-1].col+len(frag[len(frag)-1].text) >= end {
					frag = append(frag, glyph{" ", "", end, 1})
				}
				for _, g := range frag {
					if x+g.width > r.x+r.w {
						break
					}
					if !removed && r.p == o.Focus && o.Caret != nil {
						a, b, sel := o.Caret.Range()
						if sel && (line > a.Line || line == a.Line && g.col >= a.Offset) && (line < b.Line || line == b.Line && g.col < b.Offset) {
							g.style = semantic(o, "selection", "7")
						}
						if line == o.Caret.Cursor.Line && g.col == o.Caret.Cursor.Offset && !frame.HasCursor {
							frame.CursorX, frame.CursorY, frame.HasCursor = x, yy, true
						}
					}
					put(x, yy, g, Hit{r.p, i, g.col, 0})
					x += g.width
				}
				for ; x < r.x+r.w; x++ {
					hits[yy][x] = Hit{r.p, i, end, 0}
				}
				yy++
			}
		}
	}
	// Extend dividers through empty rows.
	for _, r := range rects {
		if r.x == 0 {
			continue
		}
		for y := r.y + 1; y < r.y+r.h; y++ {
			if hits[y][r.x].Pane < 0 {
				put(r.x, y, glyph{"│", semantic(o, "separator", "2"), 0, 1}, Hit{r.p, -1, -1, 0})
			}
		}
	}
	// Join only the edges the horizontal rule touches. In a vertical
	// layout it ends at the full-height pane on either side of the stack.
	for _, r := range rects {
		for _, edge := range rects {
			x, y := edge.x, r.y
			if x == 0 || x < r.x || x > r.x+r.w || y < edge.y || y > edge.y+edge.h {
				continue
			}
			up, down, left, right := false, false, false, false
			for _, other := range rects {
				if other.x == x {
					up = up || other.y < y && y <= other.y+other.h
					down = down || other.y <= y && y < other.y+other.h
				}
				if other.y == y {
					left = left || other.x < x && x <= other.x+other.w
					right = right || other.x <= x && x < other.x+other.w
				}
			}
			joint := "┼"
			switch {
			case !left:
				joint = "├"
			case !right:
				joint = "┤"
			case !up:
				joint = "┬"
			case !down:
				joint = "┴"
			}
			put(x, y, glyph{joint, semantic(o, "separator", "2"), 0, 1}, hits[y][x])
		}
	}
	viewport.remember(o, bandOrigins)
	var out strings.Builder
	for y, row := range cells {
		if y > 0 {
			out.WriteByte('\n')
		}
		for x, s := range row {
			hit := &hits[y][x]
			if hit.Pane >= 0 && (hit.Row < 0 || hit.Column < 0 && x > 0 && hits[y][x-1].Pane != hit.Pane) {
				hit.Divider = Divider(o.Layout, hit.Pane, x, y, o)
			}
			out.WriteString(s)
		}
	}
	frame.Text, frame.Hits = out.String(), hits
	return frame
}

func (m *Model) RowForLine(side, line int) int {
	for i, r := range m.Rows {
		if r.Line[side] >= line || side == 3 && r.Conflict >= 0 && m.Conflicts[r.Conflict].Unresolved && line < m.Conflicts[r.Conflict].to[3] {
			return i
		}
	}
	return len(m.Rows) - 1
}

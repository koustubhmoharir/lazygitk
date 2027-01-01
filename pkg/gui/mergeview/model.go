// Package mergeview aligns three immutable inputs and a mutable merge result.
package mergeview

import (
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

type Row struct {
	Line     [4]int // raw document lines, -1 for a gap
	Conflict int    // -1 outside an original conflict
	Changed  bool
}

type Conflict struct {
	Start, End int // half-open display rows
	Unresolved bool
	from, to   [4]int // original input spans and current Final span
}

type Model struct {
	Docs      [4]filediff.Document
	Rows      []Row
	Conflicts []Conflict

	// regions are the parts that the conflicts divide the file into, which each have rows of their own.
	regions []region
	// against is the merge that Final was last compared with, until Final changes (see compareWith).
	against *comparison
	// lineAtEnd says for which versions the empty line after the last line break is shown.
	lineAtEnd [4]bool
}

type marker struct {
	start, base, split, end int
}

// Only live Work is parsed. Historical files may contain literal example markers.
func markers(lines []filediff.Line, n int) ([]marker, error) {
	if n <= 0 {
		n = 7
	}
	var out []marker
	var m marker
	open := false
	for i, l := range lines {
		if len(l.Text) < n {
			continue
		}
		c := l.Text[0]
		if !strings.ContainsRune("<|=>", rune(c)) || l.Text[:n] != strings.Repeat(string(c), n) || len(l.Text) > n && l.Text[n] != ' ' {
			continue
		}
		switch {
		case c == '<' && !open:
			open = true
			m = marker{i, -1, -1, -1}
		case !open:
			continue
		case c == '|' && m.base < 0 && m.split < 0:
			m.base = i
		case c == '=' && m.split < 0:
			m.split = i
		case c == '>' && m.split >= 0:
			m.end = i
			out = append(out, m)
			open = false
		default:
			return nil, Refusal{Reason: MarkersDamaged, Line: i + 1}
		}
	}
	if open {
		return nil, Refusal{Reason: MarkersDamaged, Line: m.start + 1}
	}
	return out, nil
}

// Project every marker onto one input before matching. Surrounding automatically
// merged text provides anchors even for repeated lines or an empty side.
func (m *Model) locate(ms []marker, side int) error {
	var projection []filediff.Line
	lines := m.Docs[3].Lines
	prev := 0
	for i, r := range ms {
		projection = append(projection, lines[prev:r.start]...)
		a, b := r.start+1, r.split
		if r.base >= 0 {
			b = r.base
		}
		if side == 0 && r.base >= 0 {
			a, b = r.base+1, r.split
		}
		if side == 2 {
			a, b = r.split+1, r.end
		}
		c := &m.Conflicts[i]
		c.from[side] = len(projection)
		projection = append(projection, lines[a:b]...)
		c.to[side] = len(projection)
		prev = r.end + 1
	}
	projection = append(projection, lines[prev:]...)
	target := m.Docs[side].Lines
	blocks := (filediff.LineMatcher{}).Match(projection, target)
	// A boundary inside an unrelated replacement cannot be located safely.
	boundary := func(p int, end bool) (int, bool) {
		delta := 0
		for _, b := range blocks {
			if p < b.OldStart {
				break
			}
			if p == b.OldStart && (b.OldEnd > p || !end) {
				return b.NewStart, true
			}
			if p < b.OldEnd {
				return 0, false
			}
			delta = b.NewEnd - b.OldEnd
		}
		return p + delta, true
	}
	last := 0
	for i := range m.Conflicts {
		c := &m.Conflicts[i]
		a, b := c.from[side], c.to[side]
		// Every problem of a conflict is reported at its start marker, which is where the user
		// looks for the conflict.
		damaged := Refusal{Reason: MarkersDamaged, Line: ms[i].start + 1}
		x, ok := boundary(a, false)
		if !ok {
			return damaged
		}
		y, ok := boundary(b, true)
		if !ok {
			return damaged
		}
		if x < last || y < x || y > len(target) {
			return utils.BugError("overlapping conflict %d in %s", i+1, []string{"Base", "J", "K", "Final"}[side])
		}
		if side != 0 || ms[i].base >= 0 {
			if y-x != b-a {
				return damaged
			}
			for j := range b - a {
				if projection[a+j].Text != target[x+j].Text {
					return damaged
				}
			}
		}
		c.from[side], c.to[side], last = x, y, y
	}
	return nil
}

func NewModel(docs [4]filediff.Document, live bool, markerSize int) (*Model, error) {
	m := &Model{Docs: docs}
	if live {
		ms, err := markers(docs[3].Lines, markerSize)
		if err != nil {
			return nil, err
		}
		for _, r := range ms {
			c := Conflict{Unresolved: true}
			c.from[3], c.to[3] = r.start, r.end+1
			m.Conflicts = append(m.Conflicts, c)
		}
		if len(ms) > 0 {
			for s := range 3 {
				if err := m.locate(ms, s); err != nil {
					return nil, err
				}
			}
		}
	}
	m.rebuild()
	return m, nil
}

// Align separately between conflict boundaries. Typing in one resolution
// cannot pull matching lines across a neighbouring conflict.
func (m *Model) rebuild() {
	if n := 2*len(m.Conflicts) + 1; len(m.regions) != n {
		m.regions = make([]region, n)
	}
	m.Rows = make([]Row, 0, max(len(m.Rows), len(m.Docs[0].Lines))+64)
	m.against = m.against.forEdited()
	var prev, end [4]int
	for s, d := range m.Docs {
		end[s] = len(d.Lines)
	}
	next := 0
	emit := func(to [4]int, id int, hidden bool) {
		var docs [4][]filediff.Line
		for s, d := range m.Docs {
			if !hidden || s != 3 {
				docs[s] = d.Lines[prev[s]:to[s]]
			}
		}
		first := len(m.Rows)
		m.Rows = m.regions[next].align(m.Rows, docs)
		next++
		if len(m.Rows) == first && id >= 0 {
			m.Rows = append(m.Rows, Row{Line: [4]int{-1, -1, -1, -1}, Changed: true})
		}
		for i := first; i < len(m.Rows); i++ {
			r := &m.Rows[i]
			for s := range r.Line {
				if r.Line[s] >= 0 {
					r.Line[s] += prev[s]
				}
			}
			r.Conflict = id
		}
		prev = to
	}
	for i := range m.Conflicts {
		c := &m.Conflicts[i]
		emit(c.from, -1, false)
		c.Start = len(m.Rows)
		emit(c.to, i, c.Unresolved)
		c.End = len(m.Rows)
	}
	emit(end, -1, false)
	if len(m.Rows) == 0 {
		m.Rows = append(m.Rows, Row{Line: [4]int{-1, -1, -1, -1}, Conflict: -1})
	}
	// Render adds a row for a caret at the end of the file.
	m.Rows = slices.Grow(m.Rows, 1)
}

// comparison is Final's rows against another merge of the same versions, in the place of Base.
type comparison struct {
	other  *filediff.Document
	differ filediff.Differ
	// model is nil when Final has changed since.
	model *Model
}

func (c *comparison) forEdited() *comparison {
	if c != nil {
		c.model = nil
	}
	return c
}

// compareWith returns the model with the lines of the other merge in the place of Base's, on the rows of
// Final's lines that they match.
func (m *Model) compareWith(other *filediff.Document) *Model {
	if m.against == nil || m.against.other != other {
		m.against = &comparison{other: other}
	}
	c := m.against
	if c.model != nil {
		return c.model
	}
	blocks := c.differ.Match(filediff.LineMatcher{}, other.Lines, m.Docs[3].Lines)
	c.model = &Model{Docs: m.Docs, Rows: slices.Clone(m.Rows), Conflicts: m.Conflicts}
	c.model.Docs[0] = *other
	delta := 0
	for i := range c.model.Rows {
		r := &c.model.Rows[i]
		r.Line[0] = -1
		line := r.Line[3]
		if line < 0 {
			continue
		}
		for len(blocks) > 0 && blocks[0].NewEnd <= line {
			delta = blocks[0].OldEnd - blocks[0].NewEnd
			blocks = blocks[1:]
		}
		switch {
		case len(blocks) == 0 || line < blocks[0].NewStart:
			r.Line[0] = line + delta
		case line-blocks[0].NewStart < paired(blocks[0]):
			r.Line[0] = blocks[0].OldStart + line - blocks[0].NewStart
		}
	}
	return c.model
}

// FinalLine maps a display boundary to Work, including hidden marker text.
func (m *Model) FinalLine(row int) int {
	for ; row < len(m.Rows); row++ {
		r := m.Rows[row]
		if r.Conflict >= 0 && m.Conflicts[r.Conflict].Unresolved {
			return m.Conflicts[r.Conflict].from[3]
		}
		if r.Line[3] >= 0 {
			return r.Line[3]
		}
	}
	return len(m.Docs[3].Lines)
}

func (m *Model) Replace(first, end int, sources ...int) error {
	if first < 0 || first >= end || end > len(m.Rows) {
		return utils.BugError("taking rows %d to %d of %d", first, end, len(m.Rows))
	}
	id := m.Rows[first].Conflict
	for _, r := range m.Rows[first:end] {
		if r.Conflict != id {
			return Refusal{Reason: MixedConflict}
		}
	}
	a, b := m.FinalLine(first), m.FinalLine(end)
	if id >= 0 {
		c := m.Conflicts[id]
		if first == c.Start && end == c.End {
			a, b = c.from[3], c.to[3]
		} else if c.Unresolved {
			return Refusal{Reason: PartialConflict}
		}
	}
	var lines []filediff.Line
	for _, s := range sources {
		for _, r := range m.Rows[first:end] {
			if l := r.Line[s]; l >= 0 {
				lines = append(lines, m.Docs[s].Lines[l])
			}
		}
	}
	return m.splice(a, b, lines, id)
}

func (m *Model) splice(a, b int, lines []filediff.Line, id int) error {
	doc := m.Docs[3]
	doc.Lines = slices.Replace(slices.Clone(doc.Lines), a, b, lines...)
	for i := max(0, a-1); i < min(a+len(lines), len(doc.Lines)-1); i++ {
		if doc.Lines[i].Ending == "" {
			doc.Lines[i].Ending = "\n"
		}
	}
	doc.Exists = true
	delta := len(lines) - (b - a)
	for i := range m.Conflicts {
		c := &m.Conflicts[i]
		if i == id {
			c.Unresolved = false
			c.to[3] += delta
		} else if c.from[3] >= b && (id < 0 || i > id) {
			c.from[3] += delta
			c.to[3] += delta
		}
	}
	m.Docs[3] = doc
	m.rebuild()
	return nil
}

// Update accepts a contiguous manual edit. Never let a normal editing command
// consume hidden markers or join two original regions.
func (m *Model) Update(doc filediff.Document) error {
	old, next := m.Docs[3].Lines, doc.Lines
	a, b, n := 0, len(old), len(next)
	for a < b && a < n && old[a] == next[a] {
		a++
	}
	for b > a && n > a && old[b-1] == next[n-1] {
		b--
		n--
	}
	if a == b && a == n {
		return nil
	}
	id := -1
	for i, c := range m.Conflicts {
		if b <= c.from[3] || a >= c.to[3] {
			continue
		}
		if c.Unresolved || a < c.from[3] || b > c.to[3] {
			return Refusal{Reason: EditAcrossConflicts}
		}
		id = i
	}
	return m.splice(a, b, next[a:n], id)
}

// Restore reuses immutable documents and the small conflict table kept for
// each undo step. The (potentially large) alignment is derived on demand.
func (m *Model) Restore(doc filediff.Document, conflicts []Conflict) {
	m.Docs[3] = doc
	m.Conflicts = slices.Clone(conflicts)
	m.rebuild()
}

package mergeview

import "github.com/jesseduffield/lazygit/pkg/gui/filediff"

// region is a part of the merge between two conflict boundaries, and what is known of how its versions match.
// Only Final is edited, so the other versions' blocks are found once, and Final's again from the lines that
// changed.
type region struct {
	sides [4]regionSide
}

type regionSide struct {
	differ filediff.Differ
	lines  [2][]filediff.Line
	blocks []filediff.Block
	done   bool
}

// match returns the blocks between Base's lines and those of a side.
func (g *region) match(side int, base, lines []filediff.Line) []filediff.Block {
	s := &g.sides[side]
	if !s.done || !sameLines(s.lines[0], base) || !sameLines(s.lines[1], lines) {
		s.blocks = s.differ.Match(filediff.LineMatcher{}, base, lines)
		s.lines, s.done = [2][]filediff.Line{base, lines}, true
	}
	return s.blocks
}

// sameLines reports whether the slices are the same lines in memory.
func sameLines(a, b []filediff.Line) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

// sideWalk is how far align has come in one version.
type sideWalk struct {
	// blocks are those that Base's lines have not passed.
	blocks []filediff.Block
	// delta is how much further down the version's lines are than Base's, between two blocks.
	delta int
}

// paired returns how many lines of a block are paired with a line of Base.
func paired(b filediff.Block) int {
	return min(b.OldEnd-b.OldStart, b.NewEnd-b.NewStart)
}

// pass goes past a block that ends at line i of Base, and returns the lines that the block adds there.
func (w *sideWalk) pass(i int) (first, end int) {
	if len(w.blocks) == 0 || w.blocks[0].OldEnd != i {
		return 0, 0
	}
	b := w.blocks[0]
	w.blocks, w.delta = w.blocks[1:], b.NewEnd-b.OldEnd
	return b.NewStart + paired(b), b.NewEnd
}

// at returns the line that is on the row of line i of Base, or -1, and whether it is in a block.
func (w *sideWalk) at(i int) (line int, inBlock bool) {
	if len(w.blocks) == 0 || i < w.blocks[0].OldStart {
		return i + w.delta, false
	}
	b := w.blocks[0]
	if k := i - b.OldStart; k < paired(b) {
		return b.NewStart + k, true
	}
	return -1, true
}

// align appends the rows that lay out each version against Base, including insertions at every Base boundary.
func (g *region) align(rows []Row, docs [4][]filediff.Line) []Row {
	n := len(docs[0])
	var walks [4]sideWalk
	for side := 1; side < 4; side++ {
		walks[side].blocks = g.match(side, docs[0], docs[side])
	}
	for i := 0; ; {
		var first, end [4]int
		width := 0
		for side := 1; side < 4; side++ {
			first[side], end[side] = walks[side].pass(i)
			width = max(width, end[side]-first[side])
		}
		for j := range width {
			row := Row{Line: [4]int{-1, -1, -1, -1}, Conflict: -1, Changed: true}
			for side := 1; side < 4; side++ {
				if first[side]+j < end[side] {
					row.Line[side] = first[side] + j
				}
			}
			rows = append(rows, row)
		}
		if i == n {
			return rows
		}
		// The lines up to the next block are the same in every version.
		next := n
		for side := 1; side < 4; side++ {
			if len(walks[side].blocks) > 0 {
				next = min(next, walks[side].blocks[0].OldStart)
			}
		}
		if i < next {
			for ; i < next; i++ {
				rows = append(rows, Row{Line: [4]int{i, i + walks[1].delta, i + walks[2].delta, i + walks[3].delta}, Conflict: -1})
			}
			continue
		}
		row := Row{Line: [4]int{i, -1, -1, -1}, Conflict: -1}
		for side := 1; side < 4; side++ {
			line, inBlock := walks[side].at(i)
			row.Line[side] = line
			if line < 0 || inBlock && docs[side][line] != docs[0][i] {
				row.Changed = true
			}
		}
		rows = append(rows, row)
		i++
	}
}

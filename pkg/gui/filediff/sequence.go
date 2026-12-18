package filediff

import "slices"

// This file holds the sequence diff that LineMatcher and ChangedSpans share. It works on
// ints, so that comparing two items is one integer comparison.

// maxEditCost is how many edits a search may make in each direction before it gives up on
// a region. A search that gives up costs about maxEditCost squared steps, so this keeps two
// unrelated 20,000-line files quick. The region is then reported as one block: that is
// correct, but not minimal.
const maxEditCost = 4000

// internPair gives each distinct item of a and b one int, so that the diff compares ints.
// Equal items get equal ints across both slices.
func internPair[T comparable](a, b []T) (aIDs, bIDs []int) {
	ids := make(map[T]int)
	intern := func(items []T) []int {
		result := make([]int, len(items))
		for i, item := range items {
			id, ok := ids[item]
			if !ok {
				id = len(ids)
				ids[item] = id
			}
			result[i] = id
		}
		return result
	}
	aIDs = intern(a)
	bIDs = intern(b)
	return aIDs, bIDs
}

// diffSequences returns the blocks that turn a into b, with the blocks normalised so that
// each pure insertion or deletion is as far down as it can go.
func diffSequences(a, b []int) []Block {
	d := &sequenceDiffer{a: a, b: b}
	d.diff(0, len(a), 0, len(b))
	return normaliseBlocks(d.blocks, a, b)
}

// sequenceDiffer collects the blocks of a diff as it recurses over the two sequences.
type sequenceDiffer struct {
	a, b   []int
	blocks []Block
}

// diff adds the blocks that turn a[aLo:aHi] into b[bLo:bHi].
func (d *sequenceDiffer) diff(aLo, aHi, bLo, bHi int) {
	// Equal items at either end are never part of a change. Trimming them also makes a
	// region with items on both sides start and end with a difference, which the
	// middle-snake search relies on.
	for aLo < aHi && bLo < bHi && d.a[aLo] == d.b[bLo] {
		aLo++
		bLo++
	}
	for aLo < aHi && bLo < bHi && d.a[aHi-1] == d.b[bHi-1] {
		aHi--
		bHi--
	}
	if aLo == aHi && bLo == bHi {
		return
	}
	if aLo == aHi || bLo == bHi {
		d.add(aLo, aHi, bLo, bHi)
		return
	}
	sn, ok := middleSnake(d.a[aLo:aHi], d.b[bLo:bHi])
	if !ok {
		// Too many edits to be worth searching further: report the whole region.
		d.add(aLo, aHi, bLo, bHi)
		return
	}
	// Each half has fewer edits than the whole, so the recursion ends.
	d.diff(aLo, aLo+sn.x0, bLo, bLo+sn.y0)
	d.diff(aLo+sn.x1, aHi, bLo+sn.y1, bHi)
}

// add records a block of a[aLo:aHi] and b[bLo:bHi], which are not both empty.
func (d *sequenceDiffer) add(aLo, aHi, bLo, bHi int) {
	d.blocks = append(d.blocks, Block{OldStart: aLo, OldEnd: aHi, NewStart: bLo, NewEnd: bHi})
}

// snake is a run of equal items, from (x0, y0) to (x1, y1), that an optimal edit path
// passes through.
type snake struct {
	x0, y0, x1, y1 int
}

// middleSnake runs Myers' search from both ends of a and b at once, and returns the snake
// where the two searches meet. Splitting there gives two halves with about half the edits
// each, so that the search takes linear space. ok is false when either direction would
// need more than maxEditCost edits.
//
// Both a and b are non-empty, and their first and last items differ.
func middleSnake(a, b []int) (sn snake, ok bool) {
	n, m := len(a), len(b)
	delta := n - m
	odd := delta%2 != 0
	maxD := min((n+m+1)/2, maxEditCost)
	// Diagonal k is x - y. The arrays hold the furthest x reached on each diagonal, indexed
	// by k+off. Backward searches measure from the end of a and b, on reversed sequences.
	off := maxD + 1
	fwd := make([]int, 2*maxD+3)
	bwd := make([]int, 2*maxD+3)
	for d := 0; d <= maxD; d++ {
		for k := -d; k <= d; k += 2 {
			x := startX(fwd, off, k, d)
			y := x - k
			sx, sy := x, y
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			fwd[off+k] = x
			// With an odd delta the forward search reaches the diagonals that the backward
			// search of the previous round covered, so they can meet here.
			kb := delta - k
			if odd && kb >= -(d-1) && kb <= d-1 && fwd[off+k]+bwd[off+kb] >= n {
				return snake{sx, sy, x, y}, true
			}
		}
		for k := -d; k <= d; k += 2 {
			x := startX(bwd, off, k, d)
			y := x - k
			sx, sy := x, y
			for x < n && y < m && a[n-1-x] == b[m-1-y] {
				x++
				y++
			}
			bwd[off+k] = x
			// With an even delta the forward search of this round has finished, so the
			// backward snake can be checked against it.
			kf := delta - k
			if !odd && kf >= -d && kf <= d && fwd[off+kf]+x >= n {
				return snake{n - x, m - y, n - sx, m - sy}, true
			}
		}
	}
	return snake{}, false
}

// startX returns the x where a search step on diagonal k begins. The step comes either
// down from diagonal k+1 or right from diagonal k-1, whichever has reached further.
func startX(v []int, off, k, d int) int {
	if k == -d || (k != d && v[off+k-1] < v[off+k+1]) {
		return v[off+k+1]
	}
	return v[off+k-1] + 1
}

// normaliseBlocks merges blocks that touch, and slides each pure insertion or deletion down
// past equal items as far as it goes, as git does without its indent heuristic. The same
// change is then always shown in the same place, and a slide that reaches the next block
// merges the two.
//
// The blocks are visited from the last to the first, so that each block's right neighbour
// is final by the time the block is slid.
func normaliseBlocks(blocks []Block, a, b []int) []Block {
	var done []Block // in reverse order: the last element is the nearest block to the right
	for i := len(blocks) - 1; i >= 0; i-- {
		cur := blocks[i]
		for {
			// The lines between cur and its right neighbour are equal on both sides, so
			// the gap is the same whichever side it is measured on.
			rightStart := len(a)
			if len(done) > 0 {
				rightStart = done[len(done)-1].OldStart
			}
			gap := rightStart - cur.OldEnd
			if gap == 0 && len(done) > 0 {
				cur = join(cur, done[len(done)-1])
				done = done[:len(done)-1]
				continue
			}
			if gap == 0 || !canSlideDown(cur, a, b) {
				break
			}
			cur = Block{cur.OldStart + 1, cur.OldEnd + 1, cur.NewStart + 1, cur.NewEnd + 1}
		}
		done = append(done, cur)
	}
	slices.Reverse(done)
	return done
}

// canSlideDown reports whether a pure insertion or deletion can move down by one line. It
// can when the line it would pass over is equal to the line that it starts with, so the
// same lines are kept in the same order. Its right neighbour is a line that matches, which
// the caller checks.
func canSlideDown(blk Block, a, b []int) bool {
	if blk.OldStart == blk.OldEnd {
		return b[blk.NewStart] == b[blk.NewEnd]
	}
	if blk.NewStart == blk.NewEnd {
		return a[blk.OldStart] == a[blk.OldEnd]
	}
	return false
}

// join returns the block that covers left and right, which touch.
func join(left, right Block) Block {
	return Block{left.OldStart, right.OldEnd, left.NewStart, right.NewEnd}
}

package filediff

import "sort"

// This file cuts a region that needs too many edits for the search of sequence.go into regions that
// are searched on their own.

// occurrence is where an item was found in a region, and how often on each side.
type occurrence struct {
	oldCount, newCount int
	oldIndex           int
}

// split adds the blocks of a region that middleSnake gave up on. The items that occur once on each side
// are matched, as long as they are in the same order, since those are the lines that a reader takes for
// the same ones; what lies between two of them is a region of its own. Without such an item, the items
// that only one side has are taken out, as they can't match, and the rest is compared. split returns
// false, and adds nothing, when there are none of those either.
func (d *sequenceDiffer) split(aLo, aHi, bLo, bHi int) bool {
	d.seen = make(map[int]occurrence, aHi-aLo)
	for i := aLo; i < aHi; i++ {
		o := d.seen[d.a[i]]
		o.oldCount++
		o.oldIndex = i
		d.seen[d.a[i]] = o
	}
	for j := bLo; j < bHi; j++ {
		if o, ok := d.seen[d.b[j]]; ok {
			o.newCount++
			d.seen[d.b[j]] = o
		}
	}

	if matches := d.uniqueMatches(bLo, bHi); len(matches) > 0 {
		for _, m := range matches {
			d.diff(aLo, m.old, bLo, m.new)
			aLo, bLo = m.old+1, m.new+1
		}
		d.diff(aLo, aHi, bLo, bHi)
		return true
	}

	var olds, news []int
	for i := aLo; i < aHi; i++ {
		if d.seen[d.a[i]].newCount > 0 {
			olds = append(olds, i)
		}
	}
	for j := bLo; j < bHi; j++ {
		if d.seen[d.b[j]].oldCount > 0 {
			news = append(news, j)
		}
	}
	if len(olds) == aHi-aLo && len(news) == bHi-bLo {
		return false
	}
	oldPos, newPos := aLo, bLo
	for _, m := range matchesOf(rawBlocks(itemsAt(d.a, olds), itemsAt(d.b, news)), len(olds)) {
		old, new := olds[m.old], news[m.new]
		d.addBetween(oldPos, old, newPos, new)
		oldPos, newPos = old+1, new+1
	}
	d.addBetween(oldPos, aHi, newPos, bHi)
	return true
}

// match is an item of each side that are the same.
type match struct{ old, new int }

// uniqueMatches returns the longest run, in the order of both sides, of the items that d.seen has once on
// each side.
func (d *sequenceDiffer) uniqueMatches(bLo, bHi int) []match {
	// This is patience sorting: ends[n] is the match with the lowest old index that a run of n+1 matches
	// can end with, and previous is the match before each in its run.
	var candidates []match
	var previous, ends []int
	for j := bLo; j < bHi; j++ {
		o := d.seen[d.b[j]]
		if o.oldCount != 1 || o.newCount != 1 {
			continue
		}
		n := sort.Search(len(ends), func(n int) bool { return candidates[ends[n]].old > o.oldIndex })
		before := -1
		if n > 0 {
			before = ends[n-1]
		}
		if n == len(ends) {
			ends = append(ends, 0)
		}
		ends[n] = len(candidates)
		candidates = append(candidates, match{o.oldIndex, j})
		previous = append(previous, before)
	}
	if len(ends) == 0 {
		return nil
	}
	run := make([]match, len(ends))
	for n, i := len(ends)-1, ends[len(ends)-1]; n >= 0; n, i = n-1, previous[i] {
		run[n] = candidates[i]
	}
	return run
}

// matchesOf returns the items that lie between the blocks, of which the old side has oldLen in all.
func matchesOf(blocks []Block, oldLen int) []match {
	var matches []match
	old, new := 0, 0
	keepUntil := func(end int) {
		for ; old < end; old, new = old+1, new+1 {
			matches = append(matches, match{old, new})
		}
	}
	for _, blk := range blocks {
		keepUntil(blk.OldStart)
		old, new = blk.OldEnd, blk.NewEnd
	}
	keepUntil(oldLen)
	return matches
}

func itemsAt(items []int, indices []int) []int {
	result := make([]int, len(indices))
	for i, index := range indices {
		result[i] = items[index]
	}
	return result
}

// addBetween adds the block between two matches, if there is anything between them.
func (d *sequenceDiffer) addBetween(aLo, aHi, bLo, bHi int) {
	if aLo < aHi || bLo < bHi {
		d.add(aLo, aHi, bLo, bHi)
	}
}

package filediff

import "slices"

// Differ matches the two sides of a comparison again each time that one of them is edited. Comparing lines by
// their text takes most of the time of a match, so it keeps the number that each line got for its text, and
// only looks at the lines that changed since the last match. The blocks are the ones a new match gives. It
// belongs to one goroutine at a time.
type Differ struct {
	matcher LineMatcher
	// ids are the numbers of the texts met so far, and sides the lines last matched, with their numbers.
	ids   map[Line]int
	sides [2]numberedLines
}

type numberedLines struct {
	lines []Line
	ids   []int
}

// Match returns the blocks that the matcher finds. The lines must not be changed afterwards. Only a
// LineMatcher works on numbers, so any other matcher is just asked.
func (d *Differ) Match(matcher Matcher, oldLines, newLines []Line) []Block {
	lineMatcher, ok := matcher.(LineMatcher)
	if !ok {
		return matcher.Match(oldLines, newLines)
	}
	// The texts of lines that are gone keep their numbers, so they are all given up once in a while.
	if d.ids == nil || d.matcher != lineMatcher || len(d.ids) > 2*(len(oldLines)+len(newLines)+1000) {
		*d = Differ{matcher: lineMatcher, ids: make(map[Line]int, len(oldLines))}
	}
	return diffSequences(d.number(SideOld, oldLines), d.number(SideNew, newLines))
}

// number returns the numbers of a side's lines.
func (d *Differ) number(s Side, lines []Line) []int {
	side := &d.sides[s]
	prefix, suffix := CommonEnds(side.lines, lines)
	changed := slices.Clone(lines[prefix : len(lines)-suffix])
	if d.matcher.IgnoreWhitespace {
		changed = withoutWhitespace(changed)
	}
	ids := make([]int, len(changed))
	for i, line := range changed {
		id, ok := d.ids[line]
		if !ok {
			id = len(d.ids)
			d.ids[line] = id
		}
		ids[i] = id
	}
	side.ids = slices.Replace(side.ids, prefix, len(side.ids)-suffix, ids...)
	side.lines = lines
	return side.ids
}

// CommonEnds returns how many lines two versions of a text have in common at their start and, of the rest,
// at their end. An edit changes a few lines of a file, so what is known of the others can be kept.
func CommonEnds(before, after []Line) (prefix, suffix int) {
	shorter := min(len(before), len(after))
	if len(before) == len(after) && (shorter == 0 || &before[0] == &after[0]) {
		return shorter, 0
	}
	for prefix < shorter && before[prefix] == after[prefix] {
		prefix++
	}
	for suffix < shorter-prefix && before[len(before)-1-suffix] == after[len(after)-1-suffix] {
		suffix++
	}
	return prefix, suffix
}

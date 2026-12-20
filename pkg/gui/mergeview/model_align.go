package mergeview

import "github.com/jesseduffield/lazygit/pkg/gui/filediff"

// align lays out each version against Base, including insertions at every Base boundary.
func align(docs [4]filediff.Document) []Row {
	n := len(docs[0].Lines)
	type mapping struct {
		at   [][]int
		base []int
	}
	var maps [4]mapping
	for side := 1; side < 4; side++ {
		m := mapping{at: make([][]int, n+1), base: make([]int, n)}
		for i := range m.base {
			m.base[i] = -1
		}
		old, next := 0, 0
		for _, b := range (filediff.LineMatcher{}).Match(docs[0].Lines, docs[side].Lines) {
			for old < b.OldStart {
				m.base[old] = next
				old++
				next++
			}
			count := b.OldEnd - b.OldStart
			if x := b.NewEnd - b.NewStart; x < count {
				count = x
			}
			for i := 0; i < count; i++ {
				m.base[b.OldStart+i] = b.NewStart + i
			}
			for i := b.NewStart + count; i < b.NewEnd; i++ {
				m.at[b.OldEnd] = append(m.at[b.OldEnd], i)
			}
			old, next = b.OldEnd, b.NewEnd
		}
		for old < n {
			m.base[old] = next
			old++
			next++
		}
		maps[side] = m
	}
	var rows []Row
	for i := 0; i <= n; i++ {
		width := 0
		for side := 1; side < 4; side++ {
			if len(maps[side].at[i]) > width {
				width = len(maps[side].at[i])
			}
		}
		for j := 0; j < width; j++ {
			row := Row{Line: [4]int{-1, -1, -1, -1}, Conflict: -1, Changed: true}
			for side := 1; side < 4; side++ {
				if j < len(maps[side].at[i]) {
					row.Line[side] = maps[side].at[i][j]
				}
			}
			rows = append(rows, row)
		}
		if i == n {
			break
		}
		row := Row{Line: [4]int{i, -1, -1, -1}, Conflict: -1}
		for side := 1; side < 4; side++ {
			idx := maps[side].base[i]
			row.Line[side] = idx
			if idx < 0 || docs[side].Lines[idx] != docs[0].Lines[i] {
				row.Changed = true
			}
		}
		rows = append(rows, row)
	}
	return rows
}

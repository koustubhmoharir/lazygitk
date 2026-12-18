package filediff

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

// linesOf returns one line for each text, each ending in a newline.
func linesOf(texts ...string) []Line {
	lines := make([]Line, len(texts))
	for i, text := range texts {
		lines[i] = Line{Text: text, Ending: "\n"}
	}
	return lines
}

func TestLineMatcher(t *testing.T) {
	tests := []struct {
		name string
		old  []Line
		new  []Line
		want []Block
	}{
		{
			name: "empty against empty",
			old:  nil,
			new:  nil,
			want: nil,
		},
		{
			name: "empty old against non-empty new",
			old:  nil,
			new:  linesOf("a", "b"),
			want: []Block{{0, 0, 0, 2}},
		},
		{
			name: "non-empty old against empty new",
			old:  linesOf("a", "b"),
			new:  nil,
			want: []Block{{0, 2, 0, 0}},
		},
		{
			name: "identical files",
			old:  linesOf("a", "b", "c"),
			new:  linesOf("a", "b", "c"),
			want: nil,
		},
		{
			name: "one line replaced",
			old:  linesOf("a", "b", "c"),
			new:  linesOf("a", "x", "c"),
			want: []Block{{1, 2, 1, 2}},
		},
		{
			name: "insertion in the middle",
			old:  linesOf("a", "c"),
			new:  linesOf("a", "b", "c"),
			want: []Block{{1, 1, 1, 2}},
		},
		{
			name: "deletion at the end",
			old:  linesOf("a", "b"),
			new:  linesOf("a"),
			want: []Block{{1, 2, 1, 1}},
		},
		{
			name: "insertion slides down past equal lines",
			old:  linesOf("x", "a", "b", "c"),
			new:  linesOf("x", "a", "a", "b", "c"),
			want: []Block{{2, 2, 2, 3}},
		},
		{
			name: "deletion slides down past equal lines",
			old:  linesOf("x", "a", "a", "b"),
			new:  linesOf("x", "a", "b"),
			want: []Block{{2, 3, 2, 2}},
		},
		{
			name: "missing final newline differs from a final newline",
			old:  []Line{{Text: "a", Ending: "\n"}, {Text: "b"}},
			new:  []Line{{Text: "a", Ending: "\n"}, {Text: "b", Ending: "\n"}},
			want: []Block{{1, 2, 1, 2}},
		},
		{
			name: "CRLF differs from LF",
			old:  []Line{{Text: "a", Ending: "\r\n"}},
			new:  []Line{{Text: "a", Ending: "\n"}},
			want: []Block{{0, 1, 0, 1}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, LineMatcher{}.Match(tt.old, tt.new))
		})
	}
}

// numberedLines returns n lines whose text is the prefix and the line's number.
func numberedLines(prefix string, n int) []Line {
	lines := make([]Line, n)
	for i := range lines {
		lines[i] = Line{Text: fmt.Sprintf("%s %d", prefix, i), Ending: "\n"}
	}
	return lines
}

func TestLineMatcherLargeFiles(t *testing.T) {
	const n = 20000
	t.Run("unrelated files are one block", func(t *testing.T) {
		old := numberedLines("old", n)
		newLines := numberedLines("new", n)
		assert.Equal(t, []Block{{0, n, 0, n}}, LineMatcher{}.Match(old, newLines))
	})
	t.Run("a few changes in a large file are found exactly", func(t *testing.T) {
		old := numberedLines("line", n)
		newLines := slices.Clone(old)
		newLines[5000] = Line{Text: "changed", Ending: "\n"}
		newLines[15000] = Line{Text: "changed", Ending: "\n"}
		want := []Block{{5000, 5001, 5000, 5001}, {15000, 15001, 15000, 15001}}
		assert.Equal(t, want, LineMatcher{}.Match(old, newLines))
	})
}

// randomLines returns n lines drawn from a small alphabet, so that many lines repeat and
// the matcher has to choose between alignments. Some endings are CRLF, and the last line may
// lack its newline.
func randomLines(r *rand.Rand, n int) []Line {
	texts := []string{"a", "b", "c", "d"}
	lines := make([]Line, n)
	for i := range lines {
		ending := "\n"
		if r.IntN(4) == 0 {
			ending = "\r\n"
		}
		lines[i] = Line{Text: texts[r.IntN(len(texts))], Ending: ending}
	}
	if n > 0 && r.IntN(3) == 0 {
		lines[n-1].Ending = ""
	}
	return lines
}

// mutateLines returns a copy of lines with a few random insertions, deletions and
// replacements.
func mutateLines(r *rand.Rand, lines []Line) []Line {
	out := slices.Clone(lines)
	for range r.IntN(5) {
		pos := r.IntN(len(out) + 1)
		switch r.IntN(3) {
		case 0:
			out = slices.Insert(out, pos, randomLines(r, 1+r.IntN(3))...)
		case 1:
			if pos < len(out) {
				out = slices.Delete(out, pos, pos+1)
			}
		case 2:
			if pos < len(out) {
				out[pos] = randomLines(r, 1)[0]
			}
		}
	}
	return out
}

// checkBlocks fails the test unless blocks describe a valid diff of old into new: the blocks
// are ordered, non-empty and separated by matching lines, and applying them to old gives new.
// It stops at the first bad block, so that a wrong range is not sliced below.
func checkBlocks(t *testing.T, old, new []Line, blocks []Block) {
	t.Helper()
	oldPos, newPos := 0, 0
	var applied []Line
	for i, blk := range blocks {
		if i > 0 {
			// Blocks are separated by at least one line that matches on both sides.
			if !assert.Less(t, oldPos, blk.OldStart, "blocks %d and %d touch", i-1, i) ||
				!assert.Less(t, newPos, blk.NewStart, "blocks %d and %d touch", i-1, i) {
				return
			}
		}
		if !assert.True(t, blk.OldStart < blk.OldEnd || blk.NewStart < blk.NewEnd, "block %d is empty", i) ||
			!assert.LessOrEqual(t, oldPos, blk.OldStart) || !assert.LessOrEqual(t, newPos, blk.NewStart) {
			return
		}
		if !sameLines(t, old[oldPos:blk.OldStart], new[newPos:blk.NewStart]) {
			return
		}
		applied = append(applied, old[oldPos:blk.OldStart]...)
		applied = append(applied, new[blk.NewStart:blk.NewEnd]...)
		oldPos, newPos = blk.OldEnd, blk.NewEnd
	}
	if !sameLines(t, old[oldPos:], new[newPos:]) {
		return
	}
	applied = append(applied, old[oldPos:]...)
	assert.True(t, slices.Equal(new, applied), "applying the blocks to old does not give new")
}

// sameLines reports whether the two runs of lines are equal, and fails the test if not.
func sameLines(t *testing.T, a, b []Line) bool {
	t.Helper()
	if !assert.Equal(t, len(a), len(b), "lines outside the blocks differ in number") {
		return false
	}
	for i := range a {
		if !assert.Equal(t, a[i], b[i], "line outside the blocks differs") {
			return false
		}
	}
	return true
}

func TestLineMatcherRandomFilesGiveValidBlocks(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 300 {
		old := randomLines(r, r.IntN(40))
		var newLines []Line
		if r.IntN(4) == 0 {
			newLines = randomLines(r, r.IntN(40))
		} else {
			newLines = mutateLines(r, old)
		}
		checkBlocks(t, old, newLines, LineMatcher{}.Match(old, newLines))
	}
}

func TestLineMatcherIgnoringWhitespace(t *testing.T) {
	tests := []struct {
		name string
		old  []Line
		new  []Line
		want []Block
	}{
		{
			name: "a line that differs only in its indentation matches",
			old:  linesOf("func f() {", "\treturn 1", "}"),
			new:  linesOf("func f() {", "    return 1", "}"),
			want: nil,
		},
		{
			name: "whitespace inside a line is removed too",
			old:  linesOf("a b  c"),
			new:  linesOf("abc"),
			want: nil,
		},
		{
			name: "a change of text is still a change",
			old:  linesOf("a", "b", "c"),
			new:  linesOf("a", "  x ", "c"),
			want: []Block{{1, 2, 1, 2}},
		},
		{
			name: "a CRLF ending matches an LF ending, as git ignores it",
			old:  []Line{{Text: "a", Ending: "\n"}},
			new:  []Line{{Text: "a", Ending: "\r\n"}},
			want: nil,
		},
		{
			name: "a last line without a newline matches one with it",
			old:  []Line{{Text: "a", Ending: "\n"}, {Text: "b", Ending: ""}},
			new:  []Line{{Text: "a", Ending: "\n"}, {Text: "b", Ending: "\n"}},
			want: nil,
		},
		{
			name: "a line that is only whitespace is an added line",
			old:  linesOf("a", "c"),
			new:  linesOf("a", " ", "c"),
			want: []Block{{1, 1, 1, 2}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, LineMatcher{IgnoreWhitespace: true}.Match(tt.old, tt.new))
		})
	}
}

func TestLineMatcherWithoutIgnoringWhitespaceSeesIndentation(t *testing.T) {
	assert.Equal(t, []Block{{0, 1, 0, 1}}, LineMatcher{}.Match(linesOf("a b"), linesOf("ab")))
}

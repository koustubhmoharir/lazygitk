package gui

import (
	"math/rand/v2"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

// testWork is tokenising that nobody stops or waits for.
var testWork = syntaxWork{stopped: func() bool { return false }, arrived: func() {}}

// finalText returns the text of the rows once all of their colours are there.
func finalText(rows *lazyRows) string {
	rows.wait(rows.count, nil)
	return rows.text()
}

// holdSyntaxSlots keeps files from being tokenised until release is called.
func holdSyntaxSlots() (release func()) {
	for range cap(syntaxSlots) {
		syntaxSlots <- struct{}{}
	}
	return func() {
		for range cap(syntaxSlots) {
			<-syntaxSlots
		}
	}
}

// The rows are shown without waiting for the tokens of either side, and get the colours of the whole file's
// tokens once those are there: first those of the line alone, and then those of the comment that it is in.
func TestRowsAreShownBeforeTheirColours(t *testing.T) {
	old := "/*\n" + strings.Repeat("x := 1\n", 300) + "*/\n"
	updated := strings.Replace(old, "x := 1\n", "x := 2\n", 1)
	for _, width := range []int{80, 200} {
		opts := types.FileDiffOptions{Context: filediff.WholeFile, TabWidth: 4, WrapLines: true}
		whole, _ := renderReview("a.go", newFilePair(old, updated), opts, darkTrueColor, width, 0, testWork)
		want := strings.Split(finalText(whole), "\n")

		release := holdSyntaxSlots()
		rows, _ := renderReview("a.go", newFilePair(old, updated), opts, darkTrueColor, width, 0, testWork)
		plain := make([]string, rows.count)
		for i := range plain {
			plain[i] = rows.line(i)
			assert.Equal(t, stripAnsi(want[i]), stripAnsi(plain[i]))
		}
		alone, ok := rows.fresh(3)
		assert.True(t, ok)
		assert.NotEqual(t, plain[3], alone)
		assert.NotEqual(t, want[3], alone)
		_, ok = rows.fresh(3)
		assert.False(t, ok, "the line has the colours there are for now")

		release()
		rows.wait(rows.count, nil)
		for i := range want {
			fresh, ok := rows.fresh(i)
			assert.True(t, ok)
			assert.Equal(t, want[i], fresh)
			_, ok = rows.fresh(i)
			assert.False(t, ok, "the line has its final colours")
		}
	}
}

// Tokenising that is no longer wanted ends in the middle of the file, and whoever waits for it goes on.
func TestTokenisingEndsWhenTheFileIsLeft(t *testing.T) {
	left := &atomic.Bool{}
	lines := filediff.SplitLines(strings.Join(sourceLines(mediumFileLines), "\n"))
	syntax := newFileSyntax(highlight.ForPath("a.go"), lines)
	syntax.start(len(lines), left.Load, func() { left.Store(true) })
	syntax.wait(len(lines), nil)
	assert.Less(t, syntax.reached, len(lines))
	assert.Positive(t, syntax.reached)
}

// The lines of a page with several diffs are found in the diff that they are of.
func TestLazyPartsFindTheRowsOfALine(t *testing.T) {
	part := func(name string, count int) *lazyRows {
		draw := func(i int, _ bool) string { return name + string(rune('0'+i)) }
		return newLazyRows(rowSource{
			count: count, draw: draw, drawOnUI: draw,
			final: func(int) bool { return true }, wait: func(int, <-chan struct{}) {},
		})
	}
	parts := &lazyParts{}
	_, ok := parts.fresh(0)
	assert.False(t, ok)
	parts.add(2, part("a", 3))
	parts.add(7, part("b", 2))
	got := ""
	for line := range 12 {
		text, ok := parts.fresh(line)
		if !ok {
			text = "-"
		}
		got += text + " "
	}
	assert.Equal(t, "- - a0 a1 a2 - - b0 b1 - - - ", got)
}

// A long line is only drawn as far as its column shows it, which must not change what is shown.
func TestALineIsCutBeforeItIsDrawn(t *testing.T) {
	random := rand.New(rand.NewPCG(7, 8))
	pieces := []string{"a", "bc := ", "\"text\" ", "\t", "中", "e\u0301", "\x1b", "👩‍💻", "\xff", "é", "/* "}
	for range 2000 {
		sides := [2]string{}
		for i := range sides {
			for range random.IntN(40) {
				sides[i] += pieces[random.IntN(len(pieces))]
			}
		}
		if random.IntN(2) == 0 {
			sides[1] = sides[0] + "end"
		}
		opts := types.FileDiffOptions{Context: 3, TabWidth: 4}
		d, _ := newFileDiff("a.go", newFilePair(sides[0], sides[1]), opts, darkTrueColor)
		scroll, width := random.IntN(20), 1+random.IntN(30)
		for _, side := range []*fileSide{&d.old, &d.new} {
			if len(side.lines) == 0 {
				continue
			}
			shown := func(columns int) []run {
				return cutRuns(scrolledRuns(expandTabs(d.runsOf(side, 0, columns), d.tabWidth), scroll), width)
			}
			assert.Equal(t, shown(-1), shown(scroll+width))
		}
	}
}

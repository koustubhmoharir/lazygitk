package gui

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/assert"
)

// joiningPieces are characters whose width depends on what is next to them, and the parts of such characters.
var joiningPieces = []string{
	"a", "x := 1 ", "\"text\"", "/* ", " */", "\t", "中", "界", "\U0001F600", "\u00a9\ufe0f", "\u00a9", "\ufe0f",
	"\U0001F469\u200d\U0001F4BB", "\U0001F469", "\u200d", "e\u0301", "\u0301", "\U0001F1E9\U0001F1EA", "\U0001F1E9",
	"\u0600", "\u200b", "\u1100\u1161", "\u0e33", "\x1b", "\x7f", "\u0085", "\xff", "\xf0\x9f", "é",
}

func joiningText(random *rand.Rand, pieces int) string {
	text := ""
	for range pieces {
		text += strings.Repeat(joiningPieces[random.IntN(len(joiningPieces))], 1+random.IntN(3))
	}
	return text
}

// shownLines returns the text of lines of a diff, without their records and colours.
func shownLines(lines []string) []string {
	shown := screenText(lines)
	for i, line := range shown {
		shown[i] = line[strings.LastIndex(line, "\a")+1:]
	}
	return shown
}

// drawnStages draws the rows without the colours of their files, with those of each line alone, and with their
// final ones.
func drawnStages(t *testing.T, draw func() (*lazyRows, *diffReview)) ([3][]string, *diffReview) {
	t.Helper()
	var stages [3][]string
	release := holdSyntaxSlots()
	rows, r := draw()
	// The first line would wait for its colours, for longer than the rest of the test takes.
	wait := rows.wait
	rows.wait = func(int, <-chan struct{}) {}
	for i := range rows.count {
		stages[0] = append(stages[0], rows.line(i))
	}
	fresh := func() (lines []string) {
		for i := range rows.count {
			line, ok := rows.fresh(i)
			assert.True(t, ok)
			lines = append(lines, line)
		}
		return lines
	}
	stages[1] = fresh()
	release()
	wait(rows.count, nil)
	stages[2] = fresh()
	return stages, r
}

// A token may begin inside a character. The row was measured without it, so it had fewer screen lines than were
// drawn, or more.
func TestATokenInsideACharacterDoesNotChangeTheRow(t *testing.T) {
	for _, text := range []string{
		strings.Repeat("\u00a9\ufe0f", 30) + "abc",
		strings.Repeat("\U0001F469\u200d\U0001F4BB", 20) + "abc",
	} {
		opts := types.FileDiffOptions{Context: filediff.WholeFile, Layout: config.DiffLayoutSideBySide, WrapLines: true, TabWidth: 4}
		stages, _ := drawnStages(t, func() (*lazyRows, *diffReview) {
			return renderReview("a.go", newFilePair("", text+"\n"), opts, darkTrueColor, 101, 0, testWork)
		})
		for _, lines := range stages {
			shown := strings.Join(shownLines(lines), "")
			shown = strings.NewReplacer(" ", "", hatchMark, "", columnBar, "").Replace(shown)
			assert.Equal(t, "1"+text, shown)
		}
	}
}

// isDrawnAt reports whether the text is at the column x of a line.
func isDrawnAt(line string, x int, text string) bool {
	for before := 0; ; before++ {
		i := strings.Index(line[before:], text)
		if i < 0 {
			return false
		}
		before += i
		if uniseg.StringWidth(line[:before]) == x {
			return true
		}
	}
}

// Whatever a line has, its screen lines are as many as the row was measured for, they are as wide as the view,
// and each character is where the caret finds it, before its colours have come and after.
func TestCharactersAreDrawnWhereTheyAreMeasured(t *testing.T) {
	random := rand.New(rand.NewPCG(11, 12))
	for iteration := range 400 {
		var texts [2]string
		for i := range texts {
			for range 1 + random.IntN(2) {
				texts[i] += joiningText(random, random.IntN(12)) + "\n"
			}
		}
		if random.IntN(2) == 0 {
			texts[1] = joiningText(random, 2) + strings.TrimSuffix(texts[0], "\n") + joiningText(random, 2)
		}
		opts := types.FileDiffOptions{
			Context: filediff.WholeFile, Layout: config.DiffLayoutSideBySide, TabWidth: 1 + random.IntN(8),
			WrapLines: random.IntN(3) > 0, NoFinalNewlineNote: "no line break ⏎",
		}
		width, scroll := 9+random.IntN(76), 0
		if !opts.WrapLines {
			scroll = random.IntN(20)
		}
		stages, r := drawnStages(t, func() (*lazyRows, *diffReview) {
			return renderReview("a.go", newFilePair(texts[0], texts[1]), opts, darkTrueColor, width, scroll, testWork)
		})
		total := types.ColumnWidthOf(width)*2 + 1
		for _, lines := range stages {
			lines = shownLines(lines)
			assert.Equal(t, shownLines(stages[0]), lines)
			for _, line := range lines {
				assert.Equal(t, total, uniseg.StringWidth(line), "iteration %d: %q", iteration, line)
			}
			for s, side := range r.lines {
				start, end := r.textBounds(filediff.Side(s))
				for i := range side {
					// The text of each screen line, and the column that it starts in, as the caret goes through them.
					var texts []string
					var starts []int
					r.walk(filediff.Side(s), i, gocui.LineWrapping{}, func(segment, x int, c editCell) bool {
						// The last column of a line that is cut has the ellipsis.
						if c.kind == cellBreak || x < start || x+c.width >= end && !opts.WrapLines {
							return true
						}
						if segment == len(texts) {
							if c.width == 0 {
								// A mark at the start joins the space before the text.
								return true
							}
							texts, starts = append(texts, ""), append(starts, x)
						}
						texts[segment] += c.text
						return true
					})
					for segment, text := range texts {
						line := lines[r.buffers[s][i]+segment]
						assert.True(t, isDrawnAt(line, starts[segment], text),
							"iteration %d: %q of %q is not at %d of %q", iteration, text, side[i].Text, starts[segment], line)
					}
				}
			}
		}
		if t.Failed() {
			return
		}
	}
}

// The parts of a character are never given to the view in two colours, as it would draw each by itself.
func TestATokenThatEndsInsideACharacterTakesAllOfIt(t *testing.T) {
	random := rand.New(rand.NewPCG(13, 14))
	for range 2000 {
		shown := showControlCharacters(joiningText(random, 6))
		var tokens []highlight.Token
		for rest := len(shown); rest > 0 && random.IntN(9) > 0; {
			n := 1 + random.IntN(min(rest, 6))
			rest -= n
			tokens = append(tokens, highlight.Token{Len: int32(n)})
		}
		joined, off := "", 0
		for _, token := range chromaTokens(tokens, shown) {
			for off < len(joined)+len(token.Value) {
				off = filediff.ClusterEnd(shown, off)
			}
			joined += token.Value
			assert.Len(t, joined, off, "%q ends inside a character of %q", token.Value, shown)
		}
		assert.Equal(t, shown, joined)
	}
}

// eachCharacter calls fn with the offset of each character of a line that takes a column, and how it is drawn.
func eachCharacter(text string, fn func(offset int, drawn string)) {
	for off := 0; off < len(text); {
		end := filediff.ClusterEnd(text, off)
		drawn := showControlCharacters(text[off:end])
		if drawn == "\t" {
			drawn = " "
		}
		if uniseg.StringWidth(drawn) > 0 {
			fn(off, drawn)
		}
		off = end
	}
}

// The editor's caret is on the character that is drawn at its place, with the colours of the line alone and
// with those of the whole file.
func TestTheEditorsCaretIsOnTheCharacterDrawn(t *testing.T) {
	random := rand.New(rand.NewPCG(15, 16))
	for iteration := range 200 {
		oldDoc := testDoc(joiningText(random, random.IntN(12)) + "\n")
		newDoc := testDoc(joiningText(random, random.IntN(12)) + "\n" + joiningText(random, 3))
		layout, width := config.DiffLayoutInline, 16+random.IntN(40)
		if random.IntN(2) == 0 {
			layout, width = config.DiffLayoutSideBySide, 2*width
		}
		l := newTestEditLayoutOf("a.go", oldDoc, newDoc, [2]bool{true, true}, layout, width, 1+random.IntN(8), filediff.SideNew)
		for range 2 {
			lines := shownLines(l.frame(0, l.height(), filediff.Caret{}))
			for _, line := range lines {
				if layout == config.DiffLayoutInline {
					assert.Equal(t, width, uniseg.StringWidth(line), "iteration %d: %q", iteration, line)
				} else {
					assert.Equal(t, 2*types.ColumnWidthOf(width)+1, uniseg.StringWidth(line), "iteration %d: %q", iteration, line)
				}
			}
			for i, line := range newDoc.Lines {
				eachCharacter(line.Text, func(offset int, drawn string) {
					y, x, ok := l.caretAt(at(i, offset))
					assert.True(t, ok && isDrawnAt(lines[y], x, drawn), "iteration %d: %q of %q is not at %d of %q", iteration, drawn, line.Text, x, lines[y])
					_, p, _ := l.positionAt(y, x)
					assert.Equal(t, at(i, offset), p)
				})
			}
			adoptWhole(l.sides[filediff.SideOld].highlight)
			adoptWhole(l.sides[filediff.SideNew].highlight)
		}
		if t.Failed() {
			return
		}
	}
}

func TestTheBlamesCaretIsOnTheCharacterDrawn(t *testing.T) {
	random := rand.New(rand.NewPCG(17, 18))
	blame := blameTestResult()
	for range 100 {
		for i := range blame.Lines {
			blame.Lines[i].Text = joiningText(random, random.IntN(12))
		}
		rows, r := renderBlame(blame, "a.go", 80, indexedAppearance, blameTestFormats, blameTestNow, "not committed", func() {})
		for i, line := range shownLines(strings.Split(finalText(rows), "\n")) {
			eachCharacter(blame.Lines[i].Text, func(offset int, drawn string) {
				assert.True(t, isDrawnAt(line, r.numbers.End+r.column(at(i, offset)), drawn), "%q of %q is not at its place in %q", drawn, blame.Lines[i].Text, line)
			})
		}
		if t.Failed() {
			return
		}
	}
}

// The tokens count a broken byte as the three bytes of the character that the view shows for it, so they must be
// given that text: the raw one is shorter, and the colours moved along it.
func TestFileContentsWithBrokenBytesKeepTheirColours(t *testing.T) {
	broken := []byte("s := \"a\xffb\xe4\xb8\" + 12 // \xff end\nx := \"\xff\"\n")
	assert.Equal(t,
		highlightFileContent("a.go", []byte(string([]rune(string(broken)))), darkTrueColor),
		highlightFileContent("a.go", broken, darkTrueColor))
}

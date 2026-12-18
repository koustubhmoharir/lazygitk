package gui

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

// sideBySideOptions returns the options of a side-by-side test: the whole file, and wrapping lines.
func sideBySideOptions() types.FileDiffOptions {
	opts := testDiffOptions(filediff.WholeFile)
	opts.TabWidth = 4
	opts.WrapLines = true
	return opts
}

// renderSideBySide renders a diff side by side with the given column width, and returns its screen
// lines.
func renderSideBySide(oldContent, newContent string, colWidth int, opts types.FileDiffOptions, appearance fileHighlightAppearance) []string {
	return strings.Split(renderSideBySideFileDiff("f.txt", oldContent, newContent, opts, appearance, colWidth), "\n")
}

// visibleText returns a screen line as it is drawn: its characters without colours or records.
func visibleText(line string) string {
	var b strings.Builder
	for _, c := range styledChars(line) {
		b.WriteString(c.char)
	}
	return b.String()
}

// visibleLines returns the visible text of each screen line.
func visibleLines(lines []string) []string {
	texts := make([]string, len(lines))
	for i, line := range lines {
		texts[i] = visibleText(line)
	}
	return texts
}

func TestSideBySideShowsEachSideInItsOwnColumnWithAHatchForAMissingLine(t *testing.T) {
	lines := renderSideBySide("a\nb\nc\n", "a\nX\nc\nd\n", 8, sideBySideOptions(), indexedAppearance)

	assert.Equal(t, []string{
		"1 a     │1 a     ",
		"2 b     │2 X     ",
		"3 c     │3 c     ",
		"╱╱╱╱╱╱╱╱│4 d     ",
	}, visibleLines(lines))
}

func TestSideBySideHatchesTheColumnOfAFileThatIsEmptyOnThatSide(t *testing.T) {
	lines := renderSideBySide("", "x\n", 8, sideBySideOptions(), indexedAppearance)
	assert.Equal(t, []string{"╱╱╱╱╱╱╱╱│1 x     "}, visibleLines(lines))
}

func TestSideBySideDrawsAnEmptyLineDifferentlyFromAMissingOne(t *testing.T) {
	// The old side has an empty line here, which is numbered and drawn blank; a missing line is hatched.
	lines := renderSideBySide("\n", "x\n", 8, sideBySideOptions(), indexedAppearance)
	assert.Equal(t, []string{"1       │1 x     "}, visibleLines(lines))
}

func TestSideBySideStatesEveryScreenLineWithItsRowsRecords(t *testing.T) {
	opts := sideBySideOptions()
	out := renderSideBySideFileDiff("f.txt", "abcdefghijkl\nshort\n", "x\nshort\n", opts, indexedAppearance, 8)
	records := recordsOf(renderedView(t, out))

	// Row 1 is a changed pair: the deletion's record, then the addition's, on each of its two lines.
	changed := "1;d;1;1;f.txt | 1;a;1;;f.txt"
	assert.Equal(t, []string{changed, changed, "1;c;2;;f.txt"}, records)
}

func TestSideBySideWrapsLongLinesInTheirColumnAndPadsTheShorterSide(t *testing.T) {
	lines := renderSideBySide("abcdefghijkl\nshort\n", "x\nshort\n", 8, sideBySideOptions(), indexedAppearance)

	assert.Equal(t, []string{
		"1 abcdef│1 x     ",
		"  ghijkl│        ",
		"2 short │2 short ",
	}, visibleLines(lines))
}

func TestSideBySideCutsLongLinesWithAnEllipsisWhenWrappingIsOff(t *testing.T) {
	opts := sideBySideOptions()
	opts.WrapLines = false
	lines := renderSideBySide("abcdefghijkl\n", "x\n", 8, opts, indexedAppearance)

	assert.Equal(t, []string{"1 abcde…│1 x     "}, visibleLines(lines))
}

func TestSideBySideExpandsTabsFromTheStartOfTheText(t *testing.T) {
	lines := renderSideBySide("a\n", "x\ty\n", 8, sideBySideOptions(), indexedAppearance)
	assert.Equal(t, []string{"1 a     │1 x   y "}, visibleLines(lines))
}

func TestSideBySideTintsEachColumnWithItsOwnBackgroundInTrueColour(t *testing.T) {
	assertColumnTints(t, darkTrueColourBackgrounds, darkTrueColor)
}

func TestSideBySideTintsEachColumnWithItsOwnBackgroundIn256Colours(t *testing.T) {
	assertColumnTints(t, darkIndexedBackgrounds, indexedAppearance)
}

// assertColumnTints checks that a changed pair's left column is tinted as a removal and its right
// column as an addition, across the whole width of each column, with the bar between them untinted.
func assertColumnTints(t *testing.T, bgs diffBackgrounds, appearance fileHighlightAppearance) {
	t.Helper()
	lines := renderSideBySide("abc\n", "xyz\n", 8, sideBySideOptions(), appearance)
	chars := styledChars(lines[0])
	if !assert.Len(t, chars, 8+1+8, "the row is the two columns and the bar") {
		return
	}
	for i := range 8 {
		assert.Equal(t, bgs.removed, chars[i].bg, "column of the removed line, at %d", i)
	}
	assert.Equal(t, "", chars[8].bg, "the bar")
	for i := 9; i < 17; i++ {
		assert.Equal(t, bgs.added, chars[i].bg, "column of the added line, at %d", i)
	}
}

func TestSideBySideDrawsAFoldAcrossTheFullWidth(t *testing.T) {
	opts := sideBySideOptions()
	opts.Context = 1
	lines := renderSideBySide("a\nb\nc\nd\ne\nf\ng\n", "a\nb\nc\nD\ne\nf\ng\n", 8, opts, indexedAppearance)

	texts := visibleLines(lines)
	assert.Equal(t, "⋯ 2 unchanged lines", texts[0])
	assert.NotContains(t, texts[0], "│", "a fold has no columns")
	assert.Equal(t, "⋯ 2 unchanged lines", texts[len(texts)-1])
}

func TestSideBySideNotesBelongToTheirColumnAndWrapInIt(t *testing.T) {
	// The new side has no final newline, so its note is wrapped inside the right column, and the
	// left column, which has nothing to note, is blank on the second line.
	opts := sideBySideOptions()
	lines := renderSideBySide("a\n", "a", 12, opts, indexedAppearance)
	assert.Equal(t, []string{
		"1 a         │1 a [no fina",
		"            │  l newline]",
	}, visibleLines(lines))
}

func TestSideBySideMarksTheActiveSideNumbersInTheTextColour(t *testing.T) {
	active := filediff.SideNew
	opts := sideBySideOptions()
	opts.ActiveSide = &active
	chars := styledChars(renderSideBySide("a\n", "b\n", 8, opts, indexedAppearance)[0])

	inactive := styledChars(renderSideBySide("a\n", "b\n", 8, sideBySideOptions(), indexedAppearance)[0])
	assert.NotEqual(t, inactive[0].fg, chars[9].fg, "the active side's number is in the text colour")
	assert.Equal(t, inactive[0].fg, chars[0].fg, "the other side's number stays subdued")
}

func TestSideBySideRowsAreAsWideAsTheTwoColumnsAndTheBar(t *testing.T) {
	lines := renderSideBySide("one two three four five\nsix\n", "one two\nseven eight nine ten\n", 9, sideBySideOptions(), indexedAppearance)
	for _, line := range visibleLines(lines) {
		assert.Equal(t, 19, len([]rune(line)), "line %q", line)
	}
}

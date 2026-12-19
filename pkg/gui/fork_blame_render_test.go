package gui

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/authors"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

const (
	blameTestHashAnn = "1111111111111111111111111111111111111111"
	blameTestHashBen = "2222222222222222222222222222222222222222"
)

// blameTestFormats are the formats of the tests, which are the Commits panel's defaults.
var blameTestFormats = blameFormats{hashLength: 8, timeFormat: "02 Jan 06", shortTimeFormat: time.Kitchen}

// blameTestNow is the time that the tests' dates are shown relative to: no date in it is today.
var blameTestNow = time.Date(2026, time.December, 19, 12, 0, 0, 0, time.UTC)

// blameTestResult returns a blame of six lines in four runs: two lines of Ann's commit, one of Ben's,
// two uncommitted, and one more of Ann's.
func blameTestResult() git_commands.BlameResult {
	ann := git_commands.BlameCommit{
		Hash:       blameTestHashAnn,
		AuthorName: "Ann",
		AuthorTime: time.Date(2024, time.March, 5, 10, 0, 0, 0, time.UTC).Unix(),
	}
	ben := git_commands.BlameCommit{
		Hash:       blameTestHashBen,
		AuthorName: "Ben",
		AuthorTime: time.Date(2025, time.January, 2, 9, 30, 0, 0, time.UTC).Unix(),
	}
	return git_commands.BlameResult{
		Lines: []git_commands.BlameLine{
			{CommitHash: blameTestHashAnn, Path: "f.txt", Number: 1, Text: "one"},
			{CommitHash: blameTestHashAnn, Path: "f.txt", Number: 2, Text: "two"},
			{CommitHash: blameTestHashBen, Path: "f.txt", Number: 3, Text: "three"},
			{Uncommitted: true, Path: "f.txt", Number: 4, Text: "four"},
			{Uncommitted: true, Path: "f.txt", Number: 5, Text: "five"},
			{CommitHash: blameTestHashAnn, Path: "f.txt", Number: 6, Text: "six"},
		},
		Commits: map[string]git_commands.BlameCommit{blameTestHashAnn: ann, blameTestHashBen: ben},
	}
}

// blameEscape matches the colour escape sequences that the renderers write.
var blameEscape = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// blameVisible returns a row as it is drawn, without its colours.
func blameVisible(row string) string {
	return blameEscape.ReplaceAllString(row, "")
}

// renderBlameTest renders the test blame at a width, with the test's formats and the given appearance.
func renderBlameTest(blame git_commands.BlameResult, path string, width int, appearance fileHighlightAppearance) []string {
	text, _ := renderBlame(blame, path, width, appearance, blameTestFormats, blameTestNow, "not committed")
	return strings.Split(text, "\n")
}

// blameBarIndex returns the screen column of the bar that separates the blame columns from the number.
func blameBarIndex(row string) int {
	return utils.StringWidth(blameVisible(row)[:strings.Index(blameVisible(row), blameBar)])
}

// anyColoured reports whether any of the foregrounds is a colour.
func anyColoured(fgs []string) bool {
	for _, fg := range fgs {
		if fg != "" {
			return true
		}
	}
	return false
}

// textColours returns the foreground in effect at each character of a row's text, which comes after
// the bar, the one-digit line number and its space.
func textColours(row string) []string {
	chars := styledChars(row)
	fgs := make([]string, 0, len(chars))
	for _, c := range chars[blameBarIndex(row)+3:] {
		fgs = append(fgs, c.fg)
	}
	return fgs
}

func TestRenderBlameShowsTheColumnsOnTheFirstLineOfEachRun(t *testing.T) {
	rows := renderBlameTest(blameTestResult(), "f.txt", 120, indexedAppearance)

	assert.Len(t, rows, 6, "one screen line for each file line")
	assert.Contains(t, blameVisible(rows[0]), "11111111")
	assert.Contains(t, blameVisible(rows[0]), "05 Mar 24")
	assert.Contains(t, blameVisible(rows[0]), "Ann")
	assert.True(t, strings.HasPrefix(blameVisible(rows[1]), strings.Repeat(" ", 39)+blameBar), "a continuation line leaves the columns blank")
	assert.Contains(t, blameVisible(rows[2]), "22222222")
	assert.Contains(t, blameVisible(rows[2]), "02 Jan 25")
	assert.Equal(t, 1, strings.Count(blameVisible(rows[3])+blameVisible(rows[4]), "not committed"), "the text of an uncommitted run is shown once")
	assert.Contains(t, blameVisible(rows[5]), "11111111", "a run of the same commit later on starts its own columns")
	assert.Contains(t, blameVisible(rows[5]), "six")
}

func TestRenderBlameSaysTheLineNumberAndTheText(t *testing.T) {
	rows := renderBlameTest(blameTestResult(), "f.txt", 120, indexedAppearance)

	for i, row := range rows {
		text := blameVisible(row)
		assert.Equal(t, 1, strings.Count(text, blameBar), "line %d has one bar", i+1)
		assert.True(t, strings.HasSuffix(text, " "+[]string{"one", "two", "three", "four", "five", "six"}[i]), "line %d ends with its text: %q", i+1, text)
		assert.Contains(t, text, blameBar+strconv.Itoa(i+1)+" ", "line %d shows its number", i+1)
	}
}

func TestRenderBlameKeepsTheTextAtLeastHalfTheWidth(t *testing.T) {
	type scenario struct {
		width      int
		wantAuthor bool
		wantDate   bool
	}
	scenarios := []scenario{
		{width: 120, wantAuthor: true, wantDate: true},
		{width: 60, wantAuthor: false, wantDate: true},
		{width: 50, wantAuthor: false, wantDate: true},
		{width: 40, wantAuthor: false, wantDate: false},
	}

	for _, s := range scenarios {
		rows := renderBlameTest(blameTestResult(), "f.txt", s.width, indexedAppearance)
		first := blameVisible(rows[0])
		assert.Equal(t, s.wantAuthor, strings.Contains(first, "Ann"), "author at width %d", s.width)
		assert.Equal(t, s.wantDate, strings.Contains(first, "05 Mar 24"), "date at width %d", s.width)
		assert.Contains(t, first, "11111111", "the hash is kept at width %d", s.width)
		// The text starts after the blame columns, the bar and the number, and has the rest of the width.
		for _, row := range rows {
			assert.LessOrEqual(t, blameBarIndex(row)+3, s.width-s.width/2, "the text keeps half the width at %d", s.width)
		}
	}
}

func TestRenderBlameAtAVeryNarrowWidthCutsTheHash(t *testing.T) {
	rows := renderBlameTest(blameTestResult(), "f.txt", 20, indexedAppearance)

	assert.Equal(t, "1111111", strings.TrimSpace(blameVisible(rows[0])[:blameBarIndex(rows[0])]))
	assert.LessOrEqual(t, blameBarIndex(rows[0])+3, 20-10, "the text keeps half the width")
}

func TestRenderBlameWideAuthorNamesKeepTheirColumnWidth(t *testing.T) {
	blame := blameTestResult()
	wide := git_commands.BlameCommit{Hash: blameTestHashBen, AuthorName: "漢字 Name", AuthorTime: blame.Commits[blameTestHashBen].AuthorTime}
	blame.Commits[blameTestHashBen] = wide

	rows := renderBlameTest(blame, "f.txt", 120, indexedAppearance)

	bar := blameBarIndex(rows[0])
	for i, row := range rows {
		assert.Equal(t, bar, blameBarIndex(row), "the bar of line %d is in the same column", i+1)
	}
	assert.Contains(t, blameVisible(rows[2]), utils.Decolorise(authors.AuthorWithLength("漢字 Name", blameAuthorWidth(120))), "the author is as the Commits panel shows it")
}

func TestRenderBlameTintsAlternateRunsInTheBlameColumnsOnly(t *testing.T) {
	type scenario struct {
		name       string
		appearance fileHighlightAppearance
		background string
	}
	scenarios := []scenario{
		{"dark, 256 colours", fileHighlightAppearance{lightBackground: false, trueColor: false}, "\x1b[48;5;236m"},
		{"light, 256 colours", fileHighlightAppearance{lightBackground: true, trueColor: false}, "\x1b[48;5;252m"},
		{"dark, 24-bit colour", fileHighlightAppearance{lightBackground: false, trueColor: true}, trueColourBackground(config.ForkPaletteRunBackground(false))},
		{"light, 24-bit colour", fileHighlightAppearance{lightBackground: true, trueColor: true}, trueColourBackground(config.ForkPaletteRunBackground(true))},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			rows := renderBlameTest(blameTestResult(), "f.txt", 120, s.appearance)

			// Runs one and three are tinted: Ben's line, and Ann's last line. Ann's first run is run zero, untinted.
			assert.Equal(t, s.background, bgOfChar(rows[2]), "the tinted run's columns have the background")
			assert.Equal(t, s.background, bgOfChar(rows[5]))
			assert.Equal(t, "", bgOfChar(rows[0]), "an untinted run has none")
			assert.Equal(t, "", bgOfChar(rows[3]))
			assert.Equal(t, "", bgOfVisible(rows[2], blameBarIndex(rows[2])+3), "the text has no background")
			assert.Equal(t, "", bgOfVisible(rows[5], blameBarIndex(rows[5])+3), "the text has no background")
		})
	}
}

// bgOfChar returns the background in effect at the screen column of a row.
func bgOfChar(row string) string {
	return styledChars(row)[0].bg
}

// bgOfVisible returns the background of the visible character at index i of the row's text.
func bgOfVisible(row string, i int) string {
	return styledChars(row)[i].bg
}

func TestRenderBlameColoursDoNotLeakBetweenLines(t *testing.T) {
	appearance := fileHighlightAppearance{lightBackground: false, trueColor: true}
	rows := renderBlameTest(blameTestResult(), "x.go", 120, appearance)

	for i, row := range rows {
		assert.True(t, strings.HasSuffix(row, resetStyle), "line %d ends its colours", i+1)
		chars := styledChars(row)
		assert.Equal(t, "", chars[len(chars)-1].bg, "line %d leaves no background", i+1)
	}
}

func TestRenderBlameHighlightsAsTheDiffViewDoes(t *testing.T) {
	blame := git_commands.BlameResult{
		Lines: []git_commands.BlameLine{
			{Uncommitted: true, Path: "x.go", Number: 1, Text: "package main"},
			{Uncommitted: true, Path: "x.go", Number: 2, Text: "func main() {}"},
		},
		Commits: map[string]git_commands.BlameCommit{},
	}

	rows := renderBlameTest(blame, "x.go", 120, indexedAppearance)
	plainRows := renderBlameTest(blame, "x.unknownext", 120, indexedAppearance)

	assert.True(t, anyColoured(textColours(rows[1])), "a Go file is highlighted")
	assert.False(t, anyColoured(textColours(plainRows[1])), "a file of no known language is plain")
	assert.Equal(t, blameVisible(plainRows[1]), blameVisible(rows[1]))
}

func TestRenderBlameShowsControlCharactersInCaretNotation(t *testing.T) {
	blame := git_commands.BlameResult{
		Lines:   []git_commands.BlameLine{{Uncommitted: true, Path: "f.txt", Number: 1, Text: "a\x1bb"}},
		Commits: map[string]git_commands.BlameCommit{},
	}

	rows := renderBlameTest(blame, "f.txt", 120, indexedAppearance)

	assert.True(t, strings.HasSuffix(blameVisible(rows[0]), " a^[b"), "the escape is shown as text: %q", blameVisible(rows[0]))
}

func TestRenderBlameLeavesAFileOverTheLimitPlain(t *testing.T) {
	big := strings.Repeat("x", maxHighlightedFileSize+1)
	blame := git_commands.BlameResult{
		Lines:   []git_commands.BlameLine{{Uncommitted: true, Path: "x.go", Number: 1, Text: "package main"}, {Uncommitted: true, Path: "x.go", Number: 2, Text: big}},
		Commits: map[string]git_commands.BlameCommit{},
	}

	rows := renderBlameTest(blame, "x.go", 120, indexedAppearance)

	assert.Len(t, rows, 2)
	assert.True(t, strings.HasSuffix(blameVisible(rows[0]), " package main"), "the text is still drawn")
	assert.False(t, anyColoured(textColours(rows[0])), "the text is not highlighted")
	assert.True(t, strings.HasSuffix(blameVisible(rows[1]), big))
}

func TestRenderBlameOfNoLinesIsEmpty(t *testing.T) {
	text, _ := renderBlame(git_commands.BlameResult{}, "f.txt", 120, indexedAppearance, blameTestFormats, blameTestNow, "not committed")
	assert.Empty(t, text)
}

package gui

import (
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/stretchr/testify/assert"
)

// textRuns returns a line of plain text as runs, with one style.
func textRuns(text string) []run {
	return []run{{token: chroma.Token{Type: chroma.Text, Value: text}}}
}

// linesText returns the text of each screen line of wrapped runs.
func linesText(lines [][]run) []string {
	texts := make([]string, len(lines))
	for i, line := range lines {
		var b strings.Builder
		for _, r := range line {
			b.WriteString(r.token.Value)
		}
		texts[i] = b.String()
	}
	return texts
}

func runsText(runs []run) string {
	return strings.Join(linesText([][]run{runs}), "")
}

func TestWrapRunsFitsALineExactly(t *testing.T) {
	assert.Equal(t, []string{"abcd"}, linesText(wrapRuns(textRuns("abcd"), 4)))
}

func TestWrapRunsBreaksALineOneColumnTooLong(t *testing.T) {
	assert.Equal(t, []string{"abcd", "e"}, linesText(wrapRuns(textRuns("abcde"), 4)))
}

func TestWrapRunsCutsAtAnyColumnNotOnlyAtSpaces(t *testing.T) {
	assert.Equal(t, []string{"ab cd", "ef"}, linesText(wrapRuns(textRuns("ab cdef"), 5)))
}

func TestWrapRunsKeepsAWideCharacterWhole(t *testing.T) {
	// 中 is two columns wide, so it moves to the next line rather than being split.
	assert.Equal(t, []string{"a中", "中"}, linesText(wrapRuns(textRuns("a中中"), 3)))
	assert.Equal(t, []string{"a ", "中", "中"}, linesText(wrapRuns(textRuns("a 中中"), 3)))
}

func TestWrapRunsNeverSplitsAGraphemeCluster(t *testing.T) {
	// e followed by a combining acute accent is one cluster, one column wide.
	assert.Equal(t, []string{"ae\u0301", "b"}, linesText(wrapRuns(textRuns("ae\u0301b"), 2)))
	assert.Equal(t, []string{"a", "e\u0301", "b"}, linesText(wrapRuns(textRuns("ae\u0301b"), 1)))
}

func TestWrapRunsShowsACharacterWiderThanTheColumnAsAnEllipsis(t *testing.T) {
	assert.Equal(t, []string{"…", "a"}, linesText(wrapRuns(textRuns("中a"), 1)))
}

func TestWrapRunsOfNothingIsOneEmptyLine(t *testing.T) {
	lines := wrapRuns(nil, 4)
	assert.Len(t, lines, 1)
	assert.Empty(t, lines[0])
}

func TestWrapRunsKeepsEachRunsStyleAcrossALineBreak(t *testing.T) {
	runs := []run{
		{token: chroma.Token{Type: chroma.Keyword, Value: "ab"}},
		{token: chroma.Token{Type: chroma.Text, Value: "cd"}, emph: true},
	}
	lines := wrapRuns(runs, 3)
	assert.Len(t, lines, 2)
	assert.Equal(t, []run{
		{token: chroma.Token{Type: chroma.Keyword, Value: "ab"}},
		{token: chroma.Token{Type: chroma.Text, Value: "c"}, emph: true},
	}, lines[0])
	assert.Equal(t, []run{{token: chroma.Token{Type: chroma.Text, Value: "d"}, emph: true}}, lines[1])
}

func TestExpandTabsReachesTheNextTabStopFromTheStartOfTheText(t *testing.T) {
	assert.Equal(t, "a   b", runsText(expandTabs(textRuns("a\tb"), 4)))
	assert.Equal(t, "abcd    x", runsText(expandTabs(textRuns("abcd\tx"), 4)))
	assert.Equal(t, " ", runsText(expandTabs(textRuns("\t"), 1)), "a tab stop 1 column away is one space")
}

func TestExpandTabsCountsWideCharactersAsTwoColumns(t *testing.T) {
	// 中 takes two columns, so the tab after it reaches column 4 with two spaces.
	assert.Equal(t, "中  x", runsText(expandTabs(textRuns("中\tx"), 4)))
}

func TestExpandTabsKeepsTheStyleOfTheTabsRun(t *testing.T) {
	runs := []run{{token: chroma.Token{Type: chroma.Keyword, Value: "\t"}, emph: true}}
	assert.Equal(t, []run{{token: chroma.Token{Type: chroma.Keyword, Value: "    "}, emph: true}}, expandTabs(runs, 4))
}

func TestCutRunsLeavesALineThatFitsWhole(t *testing.T) {
	assert.Equal(t, "abcd", runsText(cutRuns(textRuns("abcd"), 4)))
}

func TestCutRunsEndsWithAnEllipsisWhenTextIsLeftOut(t *testing.T) {
	assert.Equal(t, "abc…", runsText(cutRuns(textRuns("abcdef"), 4)))
	assert.Equal(t, "…", runsText(cutRuns(textRuns("abcdef"), 1)))
}

func TestCutRunsDoesNotCutAWideCharacterInHalf(t *testing.T) {
	assert.Equal(t, "a…", runsText(cutRuns(textRuns("a中中"), 3)))
}

func TestRunsWidthCountsWideCharactersAndClustersByColumns(t *testing.T) {
	assert.Equal(t, 3, runsWidth(textRuns("a中")))
	assert.Equal(t, 1, runsWidth(textRuns("e\u0301")))
}

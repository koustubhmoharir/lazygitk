package gui

import (
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/stretchr/testify/assert"
)

// tokensText returns the text that tokens spell out.
func tokensText(tokens []chroma.Token) string {
	var b strings.Builder
	for _, token := range tokens {
		b.WriteString(token.Value)
	}
	return b.String()
}

// tokenisedLines returns the tokens of every line of the highlighting, as the editor draws them.
func tokenisedLines(h *editHighlight, lines []filediff.Line) [][]chroma.Token {
	tokens := make([][]chroma.Token, len(lines))
	for i, line := range lines {
		tokens[i] = h.tokensOf(i, showControlCharacters(line.Text), line.Ending)
	}
	return tokens
}

// goLines returns the lines of a small Go file.
func goLines(content string) []filediff.Line {
	return filediff.NewDocument(content).Lines
}

func TestEditHighlightTokenisesALineAloneAndSpellsItOut(t *testing.T) {
	lines := goLines("package main\n\nfunc main() {}\n")
	h := newEditHighlight("main.go", lines, darkTrueColor)
	tokens := tokenisedLines(h, lines)
	assert.Equal(t, "package main", tokensText(tokens[0]))
	assert.Equal(t, "func main() {}", tokensText(tokens[2]))
	assert.Equal(t, chroma.Keyword, tokens[0][0].Type.Category(), "a Go keyword is coloured")
}

func TestEditHighlightKeepsTheTokensOfLinesAnEditDidNotChange(t *testing.T) {
	before := goLines("package main\n\nfunc main() {}\nvar x = 1\n")
	h := newEditHighlight("main.go", before, darkTrueColor)
	tokensBefore := tokenisedLines(h, before)

	// Typing in the third line changes only that line.
	after := goLines("package main\n\nfunc main() { x() }\nvar x = 1\n")
	h.carry(after, 1)
	assert.Nil(t, h.tokens[2], "the changed line has no tokens until it is drawn")
	assert.Equal(t, &tokensBefore[0][0], &h.tokens[0][0], "the first line keeps its tokens")
	assert.Equal(t, &tokensBefore[3][0], &h.tokens[3][0], "the last line keeps its tokens, moved with it")
	assert.Equal(t, "func main() { x() }", tokensText(h.tokensOf(2, showControlCharacters(after[2].Text), after[2].Ending)))
}

func TestEditHighlightMovesTokensWhenLinesAreInsertedOrDeleted(t *testing.T) {
	before := goLines("a := 1\nb := 2\nc := 3\n")
	h := newEditHighlight("x.go", before, darkTrueColor)
	tokensBefore := tokenisedLines(h, before)

	inserted := goLines("a := 1\nnew := 0\nb := 2\nc := 3\n")
	h.carry(inserted, 1)
	assert.Equal(t, &tokensBefore[1][0], &h.tokens[2][0], "b moved down past the new line, with its tokens")
	assert.Nil(t, h.tokens[1], "the new line has none")

	deleted := goLines("a := 1\nc := 3\n")
	h.carry(deleted, 2)
	assert.Equal(t, &tokensBefore[2][0], &h.tokens[1][0], "c moved up over the deleted line, with its tokens")
}

func TestEditHighlightJoinedLinesAreTokenisedAgain(t *testing.T) {
	before := goLines("a := 1\nb := 2\nc := 3\n")
	h := newEditHighlight("x.go", before, darkTrueColor)
	tokensBefore := tokenisedLines(h, before)

	joined := goLines("a := 1\nb := 2c := 3\n")
	h.carry(joined, 1)
	assert.Nil(t, h.tokens[1], "the joined line has no tokens of its own")
	assert.Equal(t, &tokensBefore[0][0], &h.tokens[0][0], "the line before the join keeps its tokens")
	assert.Equal(t, "b := 2c := 3", tokensText(h.tokensOf(1, showControlCharacters(joined[1].Text), joined[1].Ending)))
}

func TestEditHighlightAdoptsOnlyTheResultForTheCurrentText(t *testing.T) {
	first := goLines("package main\n")
	h := newEditHighlight("main.go", first, darkTrueColor)
	stale := highlightWhole("main.go", first, 0)

	second := goLines("package main\n\nfunc f() {}\n")
	h.carry(second, 1)
	assert.False(t, h.adopt(stale), "a result for an older text is dropped")
	assert.Nil(t, h.tokens[2])

	current := highlightWhole("main.go", second, 1)
	assert.True(t, h.adopt(current))
	assert.Equal(t, "func f() {}", tokensText(h.tokens[2]))
}

func TestEditHighlightIsPlainWithoutALexerOrOverTheLimit(t *testing.T) {
	lines := goLines("hello world\n")
	h := newEditHighlight("notes.unknownext", lines, darkTrueColor)
	assert.True(t, h.plain)
	assert.Equal(t, []chroma.Token{{Type: chroma.Text, Value: "hello world"}}, h.tokensOf(0, "hello world", "\n"))
	assert.True(t, highlightWhole("notes.unknownext", lines, 0).plain)

	big := []filediff.Line{{Text: strings.Repeat("x", maxHighlightedFileSize), Ending: "\n"}, {Text: "y"}}
	result := highlightWhole("main.go", big, 0)
	assert.True(t, result.plain, "a file over the limit is not highlighted")
	assert.Nil(t, result.tokens)
}

func TestEditHighlightWholeFileTokensMatchTheLines(t *testing.T) {
	lines := goLines("package main\n\nvar s = `a\nb`\n")
	result := highlightWhole("main.go", lines, 7)
	assert.False(t, result.plain)
	assert.Equal(t, uint64(7), result.version)
	assert.Len(t, result.tokens, len(lines))
	for i, line := range lines {
		assert.Equal(t, showControlCharacters(line.Text), tokensText(result.tokens[i]))
	}
}

package gui

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/stretchr/testify/assert"
)

// tokensText returns the piece of the text that each token stands for.
func tokensText(tokens []highlight.Token, text string) []string {
	var pieces []string
	for _, token := range chromaTokens(tokens, text) {
		pieces = append(pieces, token.Value)
	}
	return pieces
}

// adoptWhole gives the highlighting the tokens of its whole text, as a pass does.
func adoptWhole(h *editHighlight) {
	h.lexer.Tokenise(shownRunes(h.lines, false), len(h.lines), func() bool { return false }, func(b highlight.Batch) bool {
		h.adopt(b)
		return true
	})
}

// tokenisedLines returns the tokens of every line of the highlighting, as the editor draws them.
func tokenisedLines(h *editHighlight, lines []filediff.Line) [][]highlight.Token {
	tokens := make([][]highlight.Token, len(lines))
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
	h := newEditHighlight(highlight.ForFile("main.go", "", nil), lines, darkTrueColor)
	tokens := tokenisedLines(h, lines)
	assert.Equal(t, []string{"package", " ", "main"}, tokensText(tokens[0], lines[0].Text))
	assert.Equal(t, "func", tokensText(tokens[2], lines[2].Text)[0])
	assert.Equal(t, chroma.Keyword, tokens[0][0].Type().Category(), "a Go keyword is coloured")
}

func TestEditHighlightKeepsTheTokensOfLinesAnEditDidNotChange(t *testing.T) {
	before := goLines("package main\n\nfunc main() {}\nvar x = 1\n")
	h := newEditHighlight(highlight.ForFile("main.go", "", nil), before, darkTrueColor)
	tokensBefore := tokenisedLines(h, before)

	// Typing in the third line changes only that line.
	after := goLines("package main\n\nfunc main() { x() }\nvar x = 1\n")
	h.carry(after, 1)
	assert.Nil(t, h.tokens[2], "the changed line has no tokens until it is drawn")
	assert.Equal(t, &tokensBefore[0][0], &h.tokens[0][0], "the first line keeps its tokens")
	assert.Equal(t, &tokensBefore[3][0], &h.tokens[3][0], "the last line keeps its tokens, moved with it")
	assert.Contains(t, tokensText(h.tokensOf(2, after[2].Text, after[2].Ending), after[2].Text), "x")
}

func TestEditHighlightMovesTokensWhenLinesAreInsertedOrDeleted(t *testing.T) {
	before := goLines("a := 1\nb := 2\nc := 3\n")
	h := newEditHighlight(highlight.ForFile("x.go", "", nil), before, darkTrueColor)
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
	h := newEditHighlight(highlight.ForFile("x.go", "", nil), before, darkTrueColor)
	tokensBefore := tokenisedLines(h, before)

	joined := goLines("a := 1\nb := 2c := 3\n")
	h.carry(joined, 1)
	assert.Nil(t, h.tokens[1], "the joined line has no tokens of its own")
	assert.Equal(t, &tokensBefore[0][0], &h.tokens[0][0], "the line before the join keeps its tokens")
	assert.NotEmpty(t, h.tokensOf(1, joined[1].Text, joined[1].Ending))
}

func TestEditHighlightIsPlainWithoutALexer(t *testing.T) {
	h := newEditHighlight(highlight.ForFile("notes.unknownext", "", nil), goLines("hello world\n"), darkTrueColor)
	assert.Nil(t, h.tokensOf(0, "hello world", "\n"))
}

func TestEditHighlightAdoptsSomeOfTheLines(t *testing.T) {
	lines := goLines("/* a\nb\nc */\nvar x = 1\n")
	h := newEditHighlight(highlight.ForFile("main.go", "", nil), lines, darkTrueColor)
	alone := tokenisedLines(h, lines)
	whole := newEditHighlight(highlight.ForFile("main.go", "", nil), lines, darkTrueColor)
	adoptWhole(whole)

	h.adopt(highlight.Batch{First: 1, Lines: whole.tokens[1:3]})
	assert.Equal(t, alone[0], h.tokens[0], "the lines outside the batch keep what they had")
	assert.Equal(t, chroma.CommentMultiline, h.tokens[1][0].Type())
	assert.Equal(t, alone[3], h.tokens[3])
}

// Whatever is edited while the tokens of the file arrive, they end up as those of the whole text.
func TestEditHighlightEndsAsTheWholeFileTokenised(t *testing.T) {
	random := rand.New(rand.NewPCG(5, 6))
	pieces := []string{"/*", "*/", "`", "x := 1", "\"a\"", "// c", "func f() {", "}", ""}
	lines := goLines(strings.Repeat("a := 1\n", 20))
	h := newEditHighlight(highlight.ForFile("main.go", "", nil), lines, darkTrueColor)
	clock := &fakeClock{}
	hooks := clock.hooks()
	hooks.adopt = func(_ int, b highlight.Batch) { h.adopt(b) }
	pass := newHighlightPass(hooks)
	for version := range 200 {
		edited := slices.Clone(lines)
		at := random.IntN(len(edited))
		switch random.IntN(3) {
		case 0:
			edited = slices.Insert(edited, at, filediff.Line{Text: pieces[random.IntN(len(pieces))], Ending: "\n"})
		case 1:
			edited[at].Text = pieces[random.IntN(len(pieces))]
		case 2:
			edited = slices.Delete(edited, at, min(at+2, len(edited)))
		}
		if len(edited) == 0 {
			continue
		}
		lines = edited
		h.carry(lines, uint64(version+1))
		pass.changed(highlightSnapshot{lexer: highlight.ForFile("main.go", "", nil), lines: [][]filediff.Line{lines}}, 0)
		tokenisedLines(h, lines)
		// Some of the work for this text is done before the next edit, and some of it is still queued.
		if random.IntN(2) == 0 && len(clock.background) > 0 {
			job := clock.background[0]
			clock.background = clock.background[1:]
			job()
		}
		if random.IntN(3) > 0 {
			continue
		}
		clock.drain()
		want := newEditHighlight(highlight.ForFile("main.go", "", nil), lines, darkTrueColor)
		adoptWhole(want)
		assert.Equal(t, want.tokens, h.tokens)
	}
}

package gui

import (
	"slices"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
)

// Fork: the editors keep the syntax tokens of each side's lines, so that a keystroke does not tokenise the
// whole file. Tokenising the whole file runs on goroutines (see highlightPass), and its results are taken in
// as they come (adopt). Between those, a line that an edit did not change keeps the tokens it had, and a line
// that it changed is tokenised alone when it is first drawn. A file with no lexer is shown as plain text.

// editHighlight is the syntax colouring of one side's lines in an editor. It keeps a token list per line of
// the text it was last given, and the lexer of the file.
type editHighlight struct {
	// lexer is nil for a file that is shown as plain text.
	lexer   *highlight.Lexer
	style   *chroma.Style
	version uint64
	// lines is the text the tokens are for.
	lines []filediff.Line
	// tokens are per line, and nil for a line not tokenised yet.
	tokens [][]highlight.Token
}

// newEditHighlight returns the highlighting of a side whose lines are given, at version 0, with the lexer that the
// editor found when it opened (nil for plain text). Nothing is tokenised until a line is drawn, or the tokens of the
// whole file come.
func newEditHighlight(lexer *highlight.Lexer, lines []filediff.Line, appearance fileHighlightAppearance) *editHighlight {
	return &editHighlight{
		lexer:  lexer,
		style:  forkFileHighlightStyle(appearance.lightBackground),
		lines:  lines,
		tokens: make([][]highlight.Token, len(lines)),
	}
}

// carry gives the highlighting the lines of a new version of the text, after an edit. A line that the
// edit did not change keeps its tokens, moved to its new place, and a changed line has none until it is
// drawn.
func (h *editHighlight) carry(lines []filediff.Line, version uint64) {
	prefix, suffix := filediff.CommonEnds(h.lines, lines)
	oldEnd, newEnd := len(h.lines)-suffix, len(lines)-suffix
	changed := make([][]highlight.Token, newEnd-prefix)
	for j, i := range matchedLines(h.lines[prefix:oldEnd], lines[prefix:newEnd]) {
		if i >= 0 {
			changed[j] = h.tokens[prefix+i]
		}
	}
	h.tokens = slices.Replace(h.tokens, prefix, oldEnd, changed...)
	h.lines, h.version = lines, version
}

// adopt takes the tokens that the tokenising of the whole of h.lines found for some of them.
func (h *editHighlight) adopt(b highlight.Batch) {
	copy(h.tokens[b.First:], b.Lines)
}

// tokensOf returns the tokens of line i, whose shown text and ending are given. A line that has no tokens
// yet is tokenised alone, and they are kept, so that it is drawn with the same ones next time.
func (h *editHighlight) tokensOf(i int, shown string, ending string) []highlight.Token {
	if h.lexer == nil || i >= len(h.tokens) {
		return nil
	}
	if h.tokens[i] == nil {
		h.tokens[i] = tokeniseAlone(h.lexer, shown, ending)
	}
	return h.tokens[i]
}

// matchedLines returns, for each line of the new text, the index of the line of the old text that it is
// unchanged from, or -1 for a line the edit changed: the lines between two blocks are the same in both
// texts, in the same order.
func matchedLines(oldLines, newLines []filediff.Line) []int {
	matched := filledInts(len(newLines), -1)
	oldPos, newPos := 0, 0
	keepUntil := func(end int) {
		for ; newPos < end; newPos++ {
			matched[newPos] = oldPos
			oldPos++
		}
	}
	for _, blk := range (filediff.LineMatcher{}).Match(oldLines, newLines) {
		keepUntil(blk.NewStart)
		oldPos, newPos = blk.OldEnd, blk.NewEnd
	}
	keepUntil(len(newLines))
	return matched
}

// tokenCursor reads the token type at the shown offsets of a line in ascending order, so that each token is
// passed once.
type tokenCursor struct {
	tokens []highlight.Token
	// end is the shown offset that the first of the tokens ends at.
	end int
}

func newTokenCursor(tokens []highlight.Token) tokenCursor {
	c := tokenCursor{tokens: tokens}
	if len(tokens) > 0 {
		c.end = int(tokens[0].Len)
	}
	return c
}

// typeAt returns the type of the token that holds the shown offset. Offsets are asked for in ascending order.
// An offset past the tokens is plain text.
func (c *tokenCursor) typeAt(offset int) chroma.TokenType {
	for len(c.tokens) > 0 && offset >= c.end {
		c.tokens = c.tokens[1:]
		if len(c.tokens) > 0 {
			c.end += int(c.tokens[0].Len)
		}
	}
	if len(c.tokens) == 0 {
		return chroma.Text
	}
	return c.tokens[0].Type()
}

package gui

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

// Fork: the editor keeps the syntax tokens of each side's lines, so that a keystroke does not tokenise
// the whole file. Tokenising the whole file runs on a goroutine (highlightWhole), and its result is
// taken only if the text it was made from is still the text (adopt). Between those, a line that an edit
// did not change keeps the tokens it had, and a line that it changed is tokenised alone when it is first
// drawn. A file with no lexer, or larger than maxHighlightedFileSize, is shown as plain text, as the
// built-in renderer shows it.

// highlightResult is the tokens of a side's lines, made for the text of one version of the edits.
type highlightResult struct {
	version uint64
	// plain is set when the file is not highlighted, in which case tokens is nil.
	plain bool
	// tokens are the tokens of each line, spelling out the line's shown text.
	tokens [][]chroma.Token
}

// highlightWhole tokenises all of a side's lines at once. It reads nothing but its arguments, so it can
// run on a goroutine, and the version is the one of the text it was given.
func highlightWhole(path string, lines []filediff.Line, version uint64) highlightResult {
	lexer := lexers.Match(path)
	if lexer == nil || contentSize(lines) > maxHighlightedFileSize {
		return highlightResult{version: version, plain: true}
	}
	tokens, err := tokeniseWithLexer(lexer, fileText(lines), len(lines))
	if err != nil {
		return highlightResult{version: version, plain: true}
	}
	return highlightResult{version: version, tokens: tokens}
}

// contentSize returns the number of bytes in the lines with their endings, which is the size of the file
// that the built-in renderer checks against maxHighlightedFileSize.
func contentSize(lines []filediff.Line) int {
	size := 0
	for _, line := range lines {
		size += len(line.Text) + len(line.Ending)
	}
	return size
}

// editHighlight is the syntax colouring of one side's lines in the editor. It keeps a token list per line
// of the text it was last given, and the lexer of the file.
type editHighlight struct {
	path    string
	lexer   chroma.Lexer
	style   *chroma.Style
	version uint64
	// lines is the text the tokens are for.
	lines []filediff.Line
	// tokens are per line, and nil for a line not tokenised yet.
	tokens [][]chroma.Token
	plain  bool
}

// newEditHighlight returns the highlighting of a side whose lines are given, at version 0. Nothing is
// tokenised until a line is drawn, or a whole-file result is adopted.
func newEditHighlight(path string, lines []filediff.Line, appearance fileHighlightAppearance) *editHighlight {
	h := &editHighlight{path: path, lexer: lexers.Match(path), style: forkFileHighlightStyle(appearance.lightBackground)}
	h.lines = lines
	h.tokens = make([][]chroma.Token, len(lines))
	h.plain = h.lexer == nil || contentSize(lines) > maxHighlightedFileSize
	return h
}

// carry gives the highlighting the lines of a new version of the text, after an edit. A line that the
// edit did not change keeps its tokens, moved to its new place, and a changed line has none until it is
// drawn.
func (h *editHighlight) carry(lines []filediff.Line, version uint64) {
	matched := matchedLines(h.lines, lines)
	tokens := make([][]chroma.Token, len(lines))
	for j, i := range matched {
		if i >= 0 && i < len(h.tokens) {
			tokens[j] = h.tokens[i]
		}
	}
	h.lines, h.tokens, h.version = lines, tokens, version
	h.plain = h.lexer == nil || contentSize(lines) > maxHighlightedFileSize
}

// adopt takes the whole-file tokens of a result, when the result is for the text the highlighting holds
// now. A result for an older text is dropped, since its lines have moved. It reports whether it was taken.
func (h *editHighlight) adopt(result highlightResult) bool {
	if result.version != h.version {
		return false
	}
	h.plain = result.plain
	if !result.plain && len(result.tokens) == len(h.lines) {
		h.tokens = result.tokens
	}
	return true
}

// tokensOf returns the tokens of line i, whose shown text and ending are given. A line that has no tokens
// yet is tokenised alone, and kept, so that it is drawn with the same tokens next time. A plain file's line
// is one token of plain text.
func (h *editHighlight) tokensOf(i int, shown string, ending string) []chroma.Token {
	if h.plain || i >= len(h.tokens) {
		return []chroma.Token{{Type: chroma.Text, Value: shown}}
	}
	if h.tokens[i] == nil {
		h.tokens[i] = h.tokeniseAlone(shown, ending)
	}
	return h.tokens[i]
}

// tokeniseAlone tokenises one line on its own, as the whole file would tokenise it with its line break.
// A line that chroma can't tokenise is plain text.
func (h *editHighlight) tokeniseAlone(shown string, ending string) []chroma.Token {
	text := shown
	if ending != "" {
		text += "\n"
	}
	lines, err := tokeniseWithLexer(h.lexer, text, 1)
	if err != nil || len(lines) == 0 {
		return []chroma.Token{{Type: chroma.Text, Value: shown}}
	}
	return lines[0]
}

// matchedLines returns, for each line of the new text, the index of the line of the old text that it is
// unchanged from, or -1 for a line the edit changed. An edit changes a few lines of a long file, so the lines
// before the first difference and after the last one are matched without the matcher, which then compares
// only the lines in between.
func matchedLines(oldLines, newLines []filediff.Line) []int {
	prefix := 0
	for prefix < len(oldLines) && prefix < len(newLines) && oldLines[prefix] == newLines[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(oldLines)-prefix && suffix < len(newLines)-prefix &&
		oldLines[len(oldLines)-1-suffix] == newLines[len(newLines)-1-suffix] {
		suffix++
	}
	matched := make([]int, len(newLines))
	for i := range prefix {
		matched[i] = i
	}
	for i := range suffix {
		matched[len(newLines)-suffix+i] = len(oldLines) - suffix + i
	}
	middle := matchedBetween(oldLines[prefix:len(oldLines)-suffix], newLines[prefix:len(newLines)-suffix])
	for j, i := range middle {
		if i >= 0 {
			i += prefix
		}
		matched[prefix+j] = i
	}
	return matched
}

// matchedBetween is matchedLines for lines that the matcher compares: the lines between two blocks are the
// same in both texts, in the same order.
func matchedBetween(oldLines, newLines []filediff.Line) []int {
	matched := make([]int, len(newLines))
	oldPos, newPos := 0, 0
	keepUntil := func(end int) {
		for ; newPos < end; newPos++ {
			matched[newPos] = oldPos
			oldPos++
		}
	}
	for _, blk := range (filediff.LineMatcher{}).Match(oldLines, newLines) {
		keepUntil(blk.NewStart)
		for ; newPos < blk.NewEnd; newPos++ {
			matched[newPos] = -1
		}
		oldPos = blk.OldEnd
	}
	keepUntil(len(newLines))
	return matched
}

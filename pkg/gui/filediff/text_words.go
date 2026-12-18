package filediff

import "strings"

// The word rules are those of the text prompts in pkg/gocui (TextArea): whitespace is skipped, then
// a run of word separators, or else a run of other characters. A line break is never whitespace, a
// separator or part of a word, so a word stops at the end of its line.
const (
	whitespaces    = " \t"
	wordSeparators = "*?_+-.[]~=/&;!#$%^(){}<>"
	lineBreakCell  = "\n"
)

// cellWalk steps from a position to the cell before or after it, as cellBefore and cellAfter do.
type cellWalk func(lines []Line, p Position) (Position, string, bool)

// inSet reports whether the cell is one character of the set. A cell of several characters, such as
// a letter with a combining mark, is never in a set.
func inSet(set string, cell string) bool {
	return cell != "" && strings.Contains(set, cell)
}

func isWhitespace(cell string) bool {
	return inSet(whitespaces, cell)
}

func isSeparator(cell string) bool {
	return inSet(wordSeparators, cell)
}

func isWordCell(cell string) bool {
	return cell != lineBreakCell && !isWhitespace(cell) && !isSeparator(cell)
}

// skipCells walks from p while the cells match, and returns the position it stops at, and whether
// it passed any cell.
func skipCells(lines []Line, p Position, walk cellWalk, match func(cell string) bool) (Position, bool) {
	passed := false
	for {
		next, cell, ok := walk(lines, p)
		if !ok || !match(cell) {
			return p, passed
		}
		p = next
		passed = true
	}
}

// wordLeft returns the position where the word before p starts. From the start of a line it goes to
// the end of the line before, which is where its line break is.
func wordLeft(lines []Line, p Position) Position {
	next, cell, ok := cellBefore(lines, p)
	if !ok {
		return p
	}
	if cell == lineBreakCell {
		return next
	}
	p, _ = skipCells(lines, p, cellBefore, isWhitespace)
	p, separators := skipCells(lines, p, cellBefore, isSeparator)
	if !separators {
		p, _ = skipCells(lines, p, cellBefore, isWordCell)
	}
	return p
}

// wordRight returns the position where the word after p ends. From the end of a line it goes to the
// start of the next line, past the line break.
func wordRight(lines []Line, p Position) Position {
	next, cell, ok := cellAfter(lines, p)
	if !ok {
		return p
	}
	if cell == lineBreakCell {
		return next
	}
	p, _ = skipCells(lines, p, cellAfter, isWhitespace)
	p, separators := skipCells(lines, p, cellAfter, isSeparator)
	if !separators {
		p, _ = skipCells(lines, p, cellAfter, isWordCell)
	}
	return p
}

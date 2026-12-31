// Package filediff compares two versions of one file. It splits the files into lines, finds
// the blocks of lines that differ, lays them out as rows for a diff view, and finds the
// words that changed within a line. It has no dependencies on the GUI, git or processes.
package filediff

import "strings"

// Line is one line of a file, without its line ending.
type Line struct {
	// Text is the line's content. A lone "\r" in the middle of a line is part of the text.
	Text string
	// Ending is "\n", "\r\n", or "" for the last line of a file with no final newline.
	Ending string
}

// SplitLines splits content into lines, keeping each line's own ending, so that JoinLines
// gives back the same content. Empty content has no lines.
func SplitLines(content string) []Line {
	if content == "" {
		return nil
	}
	lines := make([]Line, 0, strings.Count(content, "\n")+1)
	for content != "" {
		newline := strings.IndexByte(content, '\n')
		if newline < 0 {
			lines = append(lines, Line{Text: content})
			break
		}
		text, ending := content[:newline], "\n"
		// Only a "\r" directly before the "\n" belongs to the ending. Any other "\r" stays
		// in the text, so that files with stray carriage returns round-trip unchanged.
		if strings.HasSuffix(text, "\r") {
			text, ending = text[:len(text)-1], "\r\n"
		}
		lines = append(lines, Line{Text: text, Ending: ending})
		content = content[newline+1:]
	}
	return lines
}

// JoinLines returns the content that the lines were split from.
func JoinLines(lines []Line) string {
	var content strings.Builder
	for _, line := range lines {
		content.WriteString(line.Text)
		content.WriteString(line.Ending)
	}
	return content.String()
}

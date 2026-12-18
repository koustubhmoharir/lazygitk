package blame

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

// Side says which side of a diff row a blame takes its line from.
type Side int

const (
	// SideNew is the new side of the row: the version the row shows, for an added or unchanged line.
	SideNew Side = iota
	// SideOld is the old side: the line a removed row shows.
	SideOld
)

// LineOfRow says which side of a diff row the blame takes its line from, and the line's number
// there, counted from 1. A removed line is blamed on the old side, where it is; any other row
// shows the new side's line, so a row that shows both takes the new side.
func LineOfRow(removed bool, oldLine int, newLine int) (Side, int) {
	if removed {
		return SideOld, oldLine
	}
	return SideNew, newLine
}

// PreviousLine returns the index of the line of the older version that corresponds to the line at
// index newLine of the newer version, which is how a line is blamed again from before the commit
// that changed it. ok is false when the older version has no lines.
func PreviousLine(older []filediff.Line, newer []filediff.Line, newLine int) (int, bool) {
	blocks := filediff.LineMatcher{}.Match(older, newer)
	return filediff.OldLineFor(blocks, newLine, len(older))
}

// PreviousIndex returns the index of the line of the older text that matches the line at index of the
// newer lines, as a diff matches them. Line endings are not compared: the newer lines have none, as the blame
// holds them, and the older text's CRLF endings, as autocrlf keeps them, are taken away.
func PreviousIndex(older string, newer []string, index int) (int, bool) {
	newerText := ""
	for _, line := range newer {
		newerText += line + "\n"
	}
	olderLines := filediff.SplitLines(strings.ReplaceAll(older, "\r\n", "\n"))
	newerLines := filediff.SplitLines(newerText)
	return PreviousLine(olderLines, newerLines, index)
}

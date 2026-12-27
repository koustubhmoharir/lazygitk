package filediff

import (
	"fmt"
	"strings"
)

// UnifiedDiff returns the diff of two versions of a file as one hunk that holds every line, with
// path as the file's name on both sides. It is what rows of the built-in view are copied from where
// git is not asked, as for two files that are not versions of each other in a repository.
func UnifiedDiff(path string, old Document, new Document, blocks []Block) string {
	var diff strings.Builder
	fmt.Fprintf(&diff, "diff --git a/%[1]s b/%[1]s\n--- a/%[1]s\n+++ b/%[1]s\n@@ -1,%[2]d +1,%[3]d @@\n",
		path, len(old.Lines), len(new.Lines))
	write := func(marker byte, lines []Line) {
		for _, line := range lines {
			diff.WriteByte(marker)
			diff.WriteString(line.Text)
			diff.WriteString("\n")
		}
	}
	oldLine := 0
	for _, block := range blocks {
		write(' ', old.Lines[oldLine:block.OldStart])
		write('-', old.Lines[block.OldStart:block.OldEnd])
		write('+', new.Lines[block.NewStart:block.NewEnd])
		oldLine = block.OldEnd
	}
	write(' ', old.Lines[oldLine:])
	return diff.String()
}

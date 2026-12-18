package filediff

import "slices"

// Document is one version of a file. A file that does not exist is not the same as an empty
// one, so Exists tells them apart: the zero Document is a file that does not exist.
type Document struct {
	Exists bool
	Lines  []Line
}

// NewDocument returns the document of a file that exists and has the given content.
func NewDocument(content string) Document {
	return Document{Exists: true, Lines: SplitLines(content)}
}

// Content returns the exact text of the document, with its line endings. A file that does not
// exist has no text.
func (d Document) Content() string {
	return JoinLines(d.Lines)
}

// Equal reports whether two documents have the same content: both exist or both do not, and
// their lines have the same text and endings.
func (d Document) Equal(other Document) bool {
	return d.Exists == other.Exists && slices.Equal(d.Lines, other.Lines)
}

// fixEndings gives an ending to every line that is not the last, since only the last line of
// a file may lack one. A line that lacks one takes the ending of the line before it, which
// has been fixed already, or "\n" when it is the first line.
func fixEndings(lines []Line) {
	for i := 0; i+1 < len(lines); i++ {
		if lines[i].Ending != "" {
			continue
		}
		lines[i].Ending = "\n"
		if i > 0 {
			lines[i].Ending = lines[i-1].Ending
		}
	}
}

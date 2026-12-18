package gui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

// keystrokeFixture is a file with some of its lines changed on the editable side, for a benchmark of one
// keystroke: the text changes, the highlighting is carried, and the layout and frame are drawn again.
type keystrokeFixture struct {
	path     string
	old, new []filediff.Line
	mid      int
	oldHigh  *editHighlight
	newHigh  *editHighlight
}

// newKeystrokeFixture returns a file of lines lines, where every (lines/changed)th line of the new side differs
// from the old side.
func newKeystrokeFixture(path string, lines []string, changed int) keystrokeFixture {
	oldLines := filediff.NewDocument(strings.Join(lines, "\n") + "\n").Lines
	newLines := slices.Clone(oldLines)
	stride := max(len(lines)/changed, 1)
	for i := 0; i < len(newLines) && i/stride < changed; i += stride {
		newLines[i].Text = "changed " + newLines[i].Text
	}
	return keystrokeFixture{
		path:    path,
		old:     oldLines,
		new:     newLines,
		mid:     len(lines) / 2,
		oldHigh: newEditHighlight(path, oldLines, darkTrueColor),
		newHigh: newEditHighlight(path, newLines, darkTrueColor),
	}
}

// keystroke makes one keystroke in the middle of the file: the line gets one character more or less, so that
// each keystroke is a change to the text, and returns the layout and the caret's position.
func (f *keystrokeFixture) keystroke(i int) (*editLayout, filediff.Caret, filediff.Position) {
	edited := slices.Clone(f.new)
	line := &edited[f.mid]
	if i%2 == 0 {
		line.Text += "x"
	} else {
		line.Text = line.Text[:len(line.Text)-1]
	}
	f.new = edited
	f.newHigh.carry(edited, uint64(i+1))
	caret := filediff.Caret{Cursor: filediff.Position{Line: f.mid, Offset: min(4, len(line.Text))}}
	layout := newEditLayout(editLayoutInput{
		sides: [2]editSide{
			{lines: f.old, highlight: f.oldHigh},
			{lines: edited, virtual: true, highlight: f.newHigh},
		},
		matcher:    filediff.LineMatcher{},
		layout:     config.DiffLayoutSideBySide,
		width:      160,
		tabWidth:   4,
		active:     filediff.SideNew,
		notes:      testEditorNotes,
		appearance: darkTrueColor,
	})
	return layout, caret, caret.Cursor
}

// benchmarkKeystroke is one keystroke from the changed document to the frame: the diff, the rows, the layout,
// the visible lines of a 40-line view, and the caret's place. The token cache is carried, and the changed
// line is tokenised alone when it is first drawn, as the editor does.
func benchmarkKeystroke(b *testing.B, path string, lines []string, changed int) {
	b.Helper()
	f := newKeystrokeFixture(path, lines, changed)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		layout, caret, cursor := f.keystroke(i)
		top := max(0, layout.height()/2-20)
		layout.frame(top, 40, caret)
		layout.caretAt(cursor)
	}
}

// numberedLines returns n lines of text like source code, each with its number.
func numberedLines(n int) []string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = fmt.Sprintf("%05d func f%d(a, b int) int { return a + b*%d }", i, i, i%7)
	}
	return lines
}

// BenchmarkEditKeystrokeOrdinaryFile is a keystroke in a file of 2,000 lines, of which 60 are changed.
func BenchmarkEditKeystrokeOrdinaryFile(b *testing.B) {
	benchmarkKeystroke(b, "file.go", numberedLines(2000), 60)
}

// BenchmarkEditKeystrokeLargeFile is a keystroke in a file of 30,000 lines, of which 300 are changed. It is over
// the highlighting limit, so it is plain text.
func BenchmarkEditKeystrokeLargeFile(b *testing.B) {
	benchmarkKeystroke(b, "file.go", numberedLines(30000), 300)
}

// BenchmarkEditKeystrokeLargeHighlightedFile is a keystroke in a file just under the highlighting limit.
func BenchmarkEditKeystrokeLargeHighlightedFile(b *testing.B) {
	benchmarkKeystroke(b, "file.go", numberedLines(20000), 300)
}

// BenchmarkEditKeystrokeOneLineFile is a keystroke in a file of one line of 1 MiB, which is the whole file. The
// line is plain text, as a file with no lexer is.
func BenchmarkEditKeystrokeOneLineFile(b *testing.B) {
	benchmarkKeystroke(b, "file.txt", []string{strings.Repeat("x y ", (1<<20)/4)}, 1)
}

// BenchmarkEditHighlightWholeLargeFile is the whole-file tokenisation of a file just under the limit, which runs on a goroutine
// and is not on the keystroke's path.
func BenchmarkEditHighlightWholeLargeFile(b *testing.B) {
	lines := filediff.NewDocument(strings.Join(numberedLines(20000), "\n") + "\n").Lines
	if highlightWhole("file.go", lines, 0).plain {
		b.Fatal("the file is over the limit, so nothing is highlighted")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		highlightWhole("file.go", lines, uint64(i))
	}
}

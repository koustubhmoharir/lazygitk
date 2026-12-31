package gui

import (
	"bufio"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeview"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Benchmarks of the built-in views for ordinary source text of about 1 MiB and 10 MiB, which is about
// 20,000 and 200,000 lines, with 300 changed lines.

const (
	mediumFileLines = 20000
	largeFileLines  = 200000
	changedLines    = 300
)

// sourceLines returns n lines of Go code. The code repeats, with the numbers in it changing, so that most
// lines are unlike any other, as in real code, and some, such as closing braces, occur many times.
func sourceLines(n int) []string {
	const function = `// handle%[1]d applies step %[1]d of the plan to the given items, and
// returns how many of them it changed.
func (s *server%[1]d) handle%[1]d(ctx context.Context, items []item) (int, error) {
	count := 0
	for i, it := range items {
		if it.kind != kindOfStep%[1]d || it.size > %[1]d*1024 {
			continue
		}
		/* The step is made in place. An item that fails
		   is skipped, not retried: step %[1]d. */
		if err := s.apply(ctx, it, "step-%[1]d", 0x%[1]x, true); err != nil {
			return count, fmt.Errorf("item %%d of step %[1]d: %%w", i, err)
		}
		count += len(it.parts[%[1]d %% 7:]) + 3.25*%[1]d
	}
	s.log.Printf("step %[1]d changed %%d items\n", count)
	return count, nil
}
`
	lines := make([]string, 0, n+20)
	for i := 0; len(lines) < n; i++ {
		lines = append(lines, strings.Split(fmt.Sprintf(function, 1000+i), "\n")...)
	}
	return lines[:n]
}

// sourcePair returns the two sides of a file of n lines, of which changedLines differ.
func sourcePair(n int) (string, string) {
	old := sourceLines(n)
	return strings.Join(old, "\n") + "\n", strings.Join(withChangedLines(old, changedLines), "\n") + "\n"
}

func withChangedLines(lines []string, changed int) []string {
	result := slices.Clone(lines)
	stride := len(lines) / changed
	for i := range changed {
		result[i*stride+stride/2] += " // changed"
	}
	return result
}

func forEachFileSize(b *testing.B, run func(b *testing.B, lines int)) {
	b.Helper()
	for _, size := range []struct {
		name  string
		lines int
	}{{"1MiB", mediumFileLines}, {"10MiB", largeFileLines}} {
		b.Run(size.name, func(b *testing.B) {
			b.ReportAllocs()
			run(b, size.lines)
		})
	}
}

// readScreen reads the first screen of the rows, as the view does.
func readScreen(rows *lazyRows) {
	for i := range min(firstScreen, rows.count) {
		rows.line(i)
	}
}

// stoppableWork is the tokenising of a view that is left when done is called.
func stoppableWork() (work syntaxWork, done func()) {
	stopped := &atomic.Bool{}
	return syntaxWork{stopped: stopped.Load, arrived: func() {}}, func() { stopped.Store(true) }
}

// BenchmarkLargeFileFirstRows is the time from the two sides' text to the first screen of the diff view, which
// includes syntaxGrace at the most.
func BenchmarkLargeFileFirstRows(b *testing.B) {
	forEachFileSize(b, func(b *testing.B, lines int) {
		b.Helper()
		old, updated := sourcePair(lines)
		opts := types.FileDiffOptions{Context: 3, TabWidth: 4, FoldFormat: "%d lines"}
		b.ResetTimer()
		for range b.N {
			work, done := stoppableWork()
			rows, _ := renderReview("file.go", newFilePair(old, updated), opts, darkTrueColor, 160, 0, work)
			readScreen(rows)
			done()
		}
	})
}

// BenchmarkLargeFileKeystroke is a keystroke in the diff editor.
func BenchmarkLargeFileKeystroke(b *testing.B) {
	forEachFileSize(b, func(b *testing.B, lines int) {
		b.Helper()
		benchmarkKeystroke(b, "file.go", sourceLines(lines), changedLines)
	})
}

// largeEditor is the diff editor of two large files, and its view.
type largeEditor struct {
	session *filediff.EditSession
	state   *diffEditorState
	view    *gocui.View
	screen  diffEditorScreen
}

func newLargeEditor(lines int) *largeEditor {
	editor := newEditorOf(sourcePair(lines))
	editor.session.ActiveEditor().MoveTo(filediff.Position{Line: lines / 2}, false)
	return editor
}

func newEditorOf(old, updated string) *largeEditor {
	view := gocui.NewView("editor", 0, 0, 160, 41, gocui.OutputTrue)
	view.Editable = true
	state := &diffEditorState{hooks: (&fakeClock{}).hooks()}
	state.pass = newHighlightPass(state.hooks)
	screen := editorTestScreen
	screen.width, screen.height = 160, 40
	return &largeEditor{session: newSessionOf(old, updated), state: state, view: view, screen: screen}
}

// draw lays out the text and draws the lines around the caret, as drawDiffEditor does.
func (e *largeEditor) draw() {
	layout := e.state.layoutFor(e.session, e.screen)
	caret := e.session.ActiveEditor().Caret()
	line, _, _ := layout.caretAt(caret.Cursor)
	top := max(0, line-20)
	e.view.OverwriteOnlyLines(layout.height(), top, strings.Join(layout.frame(top, 40, caret), "\n"))
	e.view.ViewLinesHeight()
}

// key types a character, or takes it back, and draws the editor.
func (e *largeEditor) key(i int) {
	e.session.Edit(func(e *filediff.TextEditor) bool { return typeOrErase(e, i) })
	e.session.AnyModified()
	e.draw()
}

func typeOrErase(e *filediff.TextEditor, i int) bool {
	if i%2 == 1 {
		return e.Backspace()
	}
	return e.Type("x")
}

// BenchmarkLargeFileEditorOpen is the first drawing of the diff editor.
func BenchmarkLargeFileEditorOpen(b *testing.B) {
	forEachFileSize(b, func(b *testing.B, lines int) {
		b.Helper()
		for range b.N {
			b.StopTimer()
			editor := newLargeEditor(lines)
			b.StartTimer()
			editor.draw()
		}
	})
}

// BenchmarkLargeFileEditorType is a typed character in the diff editor, from the edit of the text to its view.
func BenchmarkLargeFileEditorType(b *testing.B) {
	forEachFileSize(b, func(b *testing.B, lines int) {
		b.Helper()
		editor := newLargeEditor(lines)
		editor.draw()
		b.ResetTimer()
		for i := range b.N {
			editor.key(i)
		}
	})
}

// BenchmarkLargeFileEditorMove is a move of the caret in the diff editor, which scrolls the view.
func BenchmarkLargeFileEditorMove(b *testing.B) {
	forEachFileSize(b, func(b *testing.B, lines int) {
		b.Helper()
		editor := newLargeEditor(lines)
		editor.draw()
		b.ResetTimer()
		for i := range b.N {
			editor.session.ActiveEditor().MoveLines(1-i%2*2, false)
			editor.draw()
		}
	})
}

// BenchmarkLargeFileMatch is the line diff of the two sides.
func BenchmarkLargeFileMatch(b *testing.B) {
	forEachFileSize(b, func(b *testing.B, lines int) {
		b.Helper()
		old, updated := sourcePair(lines)
		oldLines, newLines := filediff.SplitLines(old), filediff.SplitLines(updated)
		b.ResetTimer()
		for range b.N {
			filediff.LineMatcher{}.Match(oldLines, newLines)
		}
	})
}

// largeMerge returns a merge of three versions, whose J and K each changed other lines.
func largeMerge(lines int) [4]filediff.Document {
	base := sourceLines(lines)
	j, k := slices.Clone(base), slices.Clone(base)
	stride := len(base) / changedLines
	for i := range changedLines {
		j[i*stride+stride/3] += " // j"
		k[i*stride+stride/2] += " // k"
	}
	final := slices.Clone(j)
	for i := range changedLines {
		final[i*stride+stride/2] += " // k"
	}
	var docs [4]filediff.Document
	for i, side := range [][]string{base, j, k, final} {
		docs[i] = filediff.NewDocument(strings.Join(side, "\n") + "\n")
	}
	return docs
}

// BenchmarkLargeFileMergeOpen is the alignment of the four versions of a merge.
func BenchmarkLargeFileMergeOpen(b *testing.B) {
	forEachFileSize(b, func(b *testing.B, lines int) {
		b.Helper()
		docs := largeMerge(lines)
		b.ResetTimer()
		for range b.N {
			if _, err := mergeview.NewModel(docs, false, 0); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkLargeFileMergeKeystroke is a keystroke in Final and the frame after it.
func BenchmarkLargeFileMergeKeystroke(b *testing.B) {
	forEachFileSize(b, func(b *testing.B, lines int) {
		b.Helper()
		benchmarkMergeKey(b, largeMerge(lines), filediff.Position{Line: lines / 2})
	})
}

func benchmarkMergeKey(b *testing.B, docs [4]filediff.Document, caret filediff.Position) {
	b.Helper()
	model, err := mergeview.NewModel(docs, false, 0)
	if err != nil {
		b.Fatal(err)
	}
	session := mergeview.NewSession(model, 4)
	session.Editor.MoveTo(caret, false)
	viewport := mergeview.Viewport{}
	b.ResetTimer()
	for i := range b.N {
		if err := session.Edit(func(e *filediff.TextEditor) bool { return typeOrErase(e, i) }); err != nil {
			b.Fatal(err)
		}
		caret := session.Editor.Caret()
		mergeview.Render(session.Model, mergeview.RenderOptions{
			Viewport: &viewport, Layout: 'H', Focus: 3, Width: 160, Height: 45, TabWidth: 4, Edit: true,
			Caret: &caret, ActiveRow: session.Model.RowForLine(3, caret.Cursor.Line),
		})
	}
}

// newSessionOf returns the session of two files.
func newSessionOf(old, updated string) *filediff.EditSession {
	session := filediff.NewFilePairSession("/old/file.go", "/new/file.go")
	// The diff view matched the sides before the editor opens.
	pair := newFilePair(old, updated)
	pair.differ.Match(filediff.LineMatcher{}, pair.old, pair.new)
	session.Refresh(filediff.Reading{
		Old: filediff.Document{Exists: true, Lines: pair.old}, New: filediff.Document{Exists: true, Lines: pair.new}, Differ: pair.differ,
	}, filediff.LineMatcher{})
	return session
}

// BenchmarkLargeFileHighlight is the highlighting of a whole side.
func BenchmarkLargeFileHighlight(b *testing.B) {
	forEachFileSize(b, func(b *testing.B, lines int) {
		b.Helper()
		doc := filediff.NewDocument(strings.Join(sourceLines(lines), "\n") + "\n")
		b.ResetTimer()
		for range b.N {
			adoptWhole(newEditHighlight(highlight.ForFile("file.go", "", nil), doc.Lines, darkTrueColor))
		}
	})
}

// BenchmarkLargeFileWholeFileRows is the diff view with the unchanged lines shown and wrapped.
func BenchmarkLargeFileWholeFileRows(b *testing.B) {
	forEachFileSize(b, func(b *testing.B, lines int) {
		b.Helper()
		old, updated := sourcePair(lines)
		opts := types.FileDiffOptions{Context: filediff.WholeFile, TabWidth: 4, FoldFormat: "%d lines", WrapLines: true}
		b.ResetTimer()
		for range b.N {
			work, done := stoppableWork()
			rows, _ := renderReview("file.go", newFilePair(old, updated), opts, darkTrueColor, 160, 0, work)
			readScreen(rows)
			done()
		}
	})
}

// BenchmarkLargeFileContents is the first screen of a file that is shown by itself.
func BenchmarkLargeFileContents(b *testing.B) {
	forEachFileSize(b, func(b *testing.B, lines int) {
		b.Helper()
		text, _ := sourcePair(lines)
		b.ResetTimer()
		for range b.N {
			work, done := stoppableWork()
			readScreen(newFileContentRows("file.go", []byte(text), darkTrueColor, work))
			done()
		}
	})
}

// BenchmarkLargeFileCommitPage is the time from asking for a commit's page to its first screen, which has the
// diff of the large file that the commit changes.
func BenchmarkLargeFileCommitPage(b *testing.B) {
	forEachFileSize(b, func(b *testing.B, lines int) {
		b.Helper()
		source := newLargeFileSource(lines)
		b.ResetTimer()
		for range b.N {
			page := newTestCommitViewPage(source, 160)
			page.work.stopped = page.closed.Load
			r := bufio.NewReader(&chunkReader{next: page.next, closed: &page.closed})
			for range firstScreen {
				if _, err := r.ReadString('\n'); err != nil {
					b.Fatal(err)
				}
			}
			page.closed.Store(true)
		}
	})
}

// oneLinePair returns two files of one line of 1 MiB, as minified code is, with a small change in the middle.
func oneLinePair() (string, string) {
	line := strings.Repeat("function f(a,b){return a+b*2;} ", (1<<20)/31)
	middle := len(line) / 2
	return line + "\n", line[:middle] + "x" + line[middle:] + "\n"
}

// BenchmarkOneLongLine is a file of one line of 1 MiB in each of the views.
func BenchmarkOneLongLine(b *testing.B) {
	old, updated := oneLinePair()
	for name, wrap := range map[string]bool{"diff": false, "wrapped-diff": true} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			opts := types.FileDiffOptions{Context: 3, TabWidth: 4, FoldFormat: "%d lines", WrapLines: wrap}
			for range b.N {
				work, done := stoppableWork()
				rows, _ := renderReview("file.js", newFilePair(old, updated), opts, darkTrueColor, 160, 0, work)
				readScreen(rows)
				done()
			}
		})
	}
	b.Run("contents", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			work, done := stoppableWork()
			readScreen(newFileContentRows("file.js", []byte(old), darkTrueColor, work))
			done()
		}
	})
	b.Run("editor-key", func(b *testing.B) {
		b.ReportAllocs()
		editor := newEditorOf(old, updated)
		editor.session.ActiveEditor().MoveTo(filediff.Position{Offset: len(old) / 2}, false)
		editor.draw()
		b.ResetTimer()
		for i := range b.N {
			editor.key(i)
		}
	})
	b.Run("merge-key", func(b *testing.B) {
		b.ReportAllocs()
		docs := [4]filediff.Document{filediff.NewDocument(old), filediff.NewDocument(old), filediff.NewDocument(updated), filediff.NewDocument(updated)}
		benchmarkMergeKey(b, docs, filediff.Position{Offset: len(old) / 2})
	})
}

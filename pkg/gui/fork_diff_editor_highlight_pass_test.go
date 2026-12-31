package gui

import (
	"strings"
	"testing"
	"time"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/stretchr/testify/assert"
)

// adoptedBatch is a batch that a pass handed over, and the version of the file that it is for.
type adoptedBatch struct {
	version int
	batch   highlight.Batch
}

// fakeClock runs what the pass schedules when the test says so: timers, background work and the UI
// thread's calls, which are queued in order.
type fakeClock struct {
	timers     []func()
	delays     []time.Duration
	background []func()
	ui         []func()
	adopted    []adoptedBatch
}

func (c *fakeClock) hooks() highlightPassHooks {
	return highlightPassHooks{
		after: func(d time.Duration, f func()) {
			c.delays = append(c.delays, d)
			c.timers = append(c.timers, f)
		},
		background: func(f func()) { c.background = append(c.background, f) },
		onUI:       func(f func()) { c.ui = append(c.ui, f) },
		adopt: func(version int, b highlight.Batch) {
			c.adopted = append(c.adopted, adoptedBatch{version, b})
		},
	}
}

// drain runs the queued UI calls and background jobs until none are left, as the UI thread would.
func (c *fakeClock) drain() {
	for len(c.background) > 0 || len(c.ui) > 0 {
		for len(c.background) > 0 {
			job := c.background[0]
			c.background = c.background[1:]
			job()
		}
		for len(c.ui) > 0 {
			f := c.ui[0]
			c.ui = c.ui[1:]
			f()
		}
	}
}

func snapshotOf(text string) highlightSnapshot {
	return highlightSnapshot{lexer: highlight.ForFile("main.go", "", nil), lines: [][]filediff.Line{nil, filediff.SplitLines(text)}}
}

// TestHighlightPassStartsAfterTheDelayAndAdoptsItsResult: a change starts the pass 300 ms after it, not
// before, and the result of the pass is adopted.
func TestHighlightPassStartsAfterTheDelayAndAdoptsItsResult(t *testing.T) {
	clock := &fakeClock{}
	pass := newHighlightPass(clock.hooks())
	pass.changed(snapshotOf("package main\n"), highlightDelay)
	assert.Equal(t, []time.Duration{300 * time.Millisecond}, clock.delays)
	assert.Empty(t, clock.background, "nothing is tokenised before the delay")

	clock.timers[0]()
	clock.drain()
	assert.Len(t, clock.adopted, 1)
	assert.Equal(t, 1, clock.adopted[0].version)
	assert.Len(t, clock.adopted[0].batch.Lines, 1)
}

// TestHighlightPassStopsForANewText: a change stops the pass for the text before it, wherever that is, and only
// the tokens of the new text are adopted.
func TestHighlightPassStopsForANewText(t *testing.T) {
	clock := &fakeClock{}
	pass := newHighlightPass(clock.hooks())
	pass.changed(snapshotOf("a\n"), 0)
	assert.Len(t, clock.background, 1, "a pass with no delay starts at once")
	// The first text is tokenised, and its tokens are on their way to the UI thread.
	clock.background[0]()
	clock.background = nil
	assert.NotEmpty(t, clock.ui)

	pass.changed(snapshotOf("a\nb\n"), highlightDelay)
	clock.drain()
	assert.Empty(t, clock.adopted, "the tokens are not those of the text now")

	pass.changed(snapshotOf("a\nb\nc\n"), highlightDelay)
	clock.timers[0]()
	assert.Empty(t, clock.background, "the text changed again before the delay was over")

	clock.timers[1]()
	clock.drain()
	assert.Len(t, clock.adopted, 1)
	assert.Len(t, clock.adopted[0].batch.Lines, 3)
}

// TestHighlightPassTokenisesOnlyTheVersionsThatChanged: an edit of one side leaves the tokens of the other.
func TestHighlightPassTokenisesOnlyTheVersionsThatChanged(t *testing.T) {
	clock := &fakeClock{}
	pass := newHighlightPass(clock.hooks())
	snap := highlightSnapshot{lexer: highlight.ForFile("main.go", "", nil), lines: [][]filediff.Line{filediff.SplitLines("a\n"), filediff.SplitLines("b\n")}}
	pass.changed(snap, 0)
	clock.drain()
	assert.Len(t, clock.adopted, 2)

	clock.adopted = nil
	snap.lines = [][]filediff.Line{snap.lines[0], filediff.SplitLines("bc\n")}
	pass.changed(snap, 0)
	clock.drain()
	assert.Len(t, clock.adopted, 1)
	assert.Equal(t, 1, clock.adopted[0].version)
}

// A version that goes away and comes back as the same lines before the delay is over has lost its tokens in
// between, as the reference pane of the merge does in a layout with a combined version.
func TestHighlightPassTokenisesAVersionThatCameBack(t *testing.T) {
	clock := &fakeClock{}
	pass := newHighlightPass(clock.hooks())
	first, second := filediff.SplitLines("a\n"), filediff.SplitLines("b\n")
	for _, between := range [][]filediff.Line{filediff.SplitLines("c\n"), nil} {
		pass.changed(highlightSnapshot{lexer: highlight.ForFile("main.go", "", nil), lines: [][]filediff.Line{first, second}}, 0)
		clock.drain()
		clock.adopted, clock.timers = nil, nil

		pass.changed(highlightSnapshot{lexer: highlight.ForFile("main.go", "", nil), lines: [][]filediff.Line{between, second}}, highlightDelay)
		pass.changed(highlightSnapshot{lexer: highlight.ForFile("main.go", "", nil), lines: [][]filediff.Line{first, second}}, highlightDelay)
		for _, timer := range clock.timers {
			timer()
		}
		clock.drain()
		if assert.Len(t, clock.adopted, 1) {
			assert.Equal(t, 0, clock.adopted[0].version)
		}
	}
}

// TestHighlightPassStopsInTheMiddleOfAFile: closing the editor ends the tokenising that runs.
func TestHighlightPassStopsInTheMiddleOfAFile(t *testing.T) {
	clock := &fakeClock{}
	hooks := clock.hooks()
	pass := newHighlightPass(hooks)
	pass.hooks.onUI = func(func()) { pass.close() }
	pass.changed(snapshotOf(strings.Repeat("var x = 1 + 2 // some code\n", 100_000)), 0)
	started := time.Now()
	clock.background[0]()
	stopped := time.Since(started)

	started = time.Now()
	highlight.ForFile("main.go", "", nil).Tokenise([]rune(strings.Repeat("var x = 1 + 2 // some code\n", 100_000)), 100_000, func() bool { return false }, func(highlight.Batch) bool { return true })
	assert.Less(t, stopped, time.Since(started)/2)
}

// TestHighlightPassStopsWhenTheEditorCloses: after close, a timer or a result does nothing.
func TestHighlightPassStopsWhenTheEditorCloses(t *testing.T) {
	clock := &fakeClock{}
	pass := newHighlightPass(clock.hooks())
	pass.changed(snapshotOf("a\n"), highlightDelay)
	pass.close()
	clock.timers[0]()
	clock.drain()
	assert.Empty(t, clock.background)
	assert.Empty(t, clock.adopted)
}

// TestHighlightingOfAMultiLineCommentIsWholeFileAfterThePass: a line inside a multi-line comment is coloured
// as comment only once the whole file has been tokenised, which is what the pass adopts. Before it, the
// line is tokenised alone, and is not a comment.
func TestHighlightingOfAMultiLineCommentIsWholeFileAfterThePass(t *testing.T) {
	text := "/* start\ninside */\nint x;\n"
	lines := filediff.SplitLines(text)
	h := newEditHighlight(highlight.ForFile("main.c", "", nil), lines, testAppearance())
	h.version = 1

	alone := h.tokensOf(1, lines[1].Text, lines[1].Ending)
	assert.NotEqual(t, chroma.CommentMultiline, alone[0].Type(), "alone, the line is not seen in its comment")

	adoptWhole(h)
	whole := h.tokensOf(1, lines[1].Text, lines[1].Ending)
	assert.Equal(t, chroma.CommentMultiline, whole[0].Type(), "the pass shows the comment's colour")
}

// TestHighlightKeepsTheTokensOfUnchangedLinesWhileTyping: after an edit on another line, the lines it did not
// change keep their tokens, so a multi-line comment is still coloured without another pass.
func TestHighlightKeepsTheTokensOfUnchangedLinesWhileTyping(t *testing.T) {
	text := "/* start\ninside */\nint x;\n"
	lines := filediff.SplitLines(text)
	h := newEditHighlight(highlight.ForFile("main.c", "", nil), lines, testAppearance())
	h.version = 1
	adoptWhole(h)
	before := h.tokensOf(1, lines[1].Text, lines[1].Ending)

	edited := filediff.SplitLines("/* start\ninside */\nint xy;\n")
	h.carry(edited, 2)
	after := h.tokensOf(1, edited[1].Text, edited[1].Ending)
	assert.Equal(t, before, after, "the unchanged line keeps the tokens it had")
	assert.Equal(t, chroma.CommentMultiline, after[0].Type())
}

// TestEditorDrawAndPassUseTheLexerFoundWhenItOpened: a script with no extension is coloured by its first line, both
// when a line is drawn alone and when the pass tokenises the whole file, and typing does not change its language.
func TestEditorDrawAndPassUseTheLexerFoundWhenItOpened(t *testing.T) {
	s := filediff.NewEditSession("deploy", git_commands.ComparisonStagedWorking)
	text := "#!/usr/bin/env python3\n\"\"\"Doc\nstill doc\"\"\"\n"
	s.Show(s.Version(), filediff.Reading{
		Old:     filediff.NewDocument(text),
		New:     filediff.NewDocument(text),
		Index:   git_commands.TreeEntry{Path: "deploy", Mode: "100644", Object: "index-object"},
		Working: git_commands.SideContent{Exists: true, Text: text},
	}, filediff.LineMatcher{})

	clock := &fakeClock{}
	d := &diffEditorState{hooks: clock.hooks()}
	d.pass = newHighlightPass(d.hooks)
	highlights := d.syncHighlights(s, testAppearance())
	python := highlight.ForFile("main.py", "", nil)
	assert.Same(t, python, d.lexer)
	assert.Same(t, python, highlights[filediff.SideNew].lexer, "the draw uses the lexer of the editor")

	// Alone, the second line of the docstring is not in a string; the pass finds that it is.
	lines := s.Document(filediff.SideNew).Lines
	alone := highlights[filediff.SideNew].tokensOf(2, lines[2].Text, lines[2].Ending)
	assert.NotEqual(t, chroma.LiteralStringDouble, alone[0].Type())
	clock.drain()
	for _, a := range clock.adopted {
		highlights[a.version].adopt(a.batch)
	}
	whole := highlights[filediff.SideNew].tokensOf(2, lines[2].Text, lines[2].Ending)
	assert.Equal(t, chroma.LiteralStringDouble, whole[0].Type(), "the pass uses the same lexer as the draw")

	// The language stays as it was when the text changes, so that a typed first line does not change it.
	editor := s.ActiveEditor()
	editor.SelectAll()
	assert.True(t, s.Edit(func(e *filediff.TextEditor) bool { return e.Type("echo\n") }))
	s.ShowEdited()
	d.syncHighlights(s, testAppearance())
	assert.Same(t, python, d.lexer)
}

// testAppearance is the appearance the highlighting tests use.
func testAppearance() fileHighlightAppearance {
	return fileHighlightAppearance{trueColor: true}
}

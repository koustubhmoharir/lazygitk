package gui

import (
	"testing"
	"time"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/stretchr/testify/assert"
)

// fakeClock runs what the pass schedules when the test says so: timers, background work and the UI
// thread's calls, which are queued in order.
type fakeClock struct {
	timers     []func()
	delays     []time.Duration
	background []func()
	ui         []func()
	adopted    [][2]highlightResult
}

func (c *fakeClock) hooks() highlightPassHooks {
	return highlightPassHooks{
		after: func(d time.Duration, f func()) {
			c.delays = append(c.delays, d)
			c.timers = append(c.timers, f)
		},
		background: func(f func()) { c.background = append(c.background, f) },
		onUI:       func(f func()) { c.ui = append(c.ui, f) },
		adopt:      func(results [2]highlightResult) { c.adopted = append(c.adopted, results) },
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

func snapshotOf(content uint64, text string) highlightSnapshot {
	return highlightSnapshot{content: content, path: "main.go", lines: [2][]filediff.Line{nil, filediff.SplitLines(text)}}
}

// TestHighlightPassStartsAfterTheDelayAndAdoptsItsResult: a change starts the pass 300 ms after it, not
// before, and the result of the pass is adopted.
func TestHighlightPassStartsAfterTheDelayAndAdoptsItsResult(t *testing.T) {
	clock := &fakeClock{}
	pass := newHighlightPass(clock.hooks())
	pass.changed(snapshotOf(1, "package main\n"), highlightDelay)
	assert.Equal(t, []time.Duration{300 * time.Millisecond}, clock.delays)
	assert.Empty(t, clock.background, "nothing is tokenised before the delay")

	clock.timers[0]()
	clock.drain()
	assert.Len(t, clock.adopted, 1)
	assert.Equal(t, uint64(1), clock.adopted[0][filediff.SideNew].version)
}

// TestHighlightPassRunsOneAtATime: a change that comes while a pass runs waits for it, and starts its own
// pass once the first has finished, so that two passes never run together.
func TestHighlightPassRunsOneAtATime(t *testing.T) {
	clock := &fakeClock{}
	pass := newHighlightPass(clock.hooks())
	pass.changed(snapshotOf(1, "a\n"), highlightDelay)
	clock.timers[0]()
	assert.Len(t, clock.background, 1)

	pass.changed(snapshotOf(2, "ab\n"), highlightDelay)
	clock.timers[1]()
	assert.Len(t, clock.background, 1, "the second pass waits for the first")

	clock.drain()
	assert.Len(t, clock.adopted, 1, "the first result is stale by now and is dropped")
	assert.Equal(t, uint64(2), clock.adopted[0][filediff.SideNew].version, "the second pass made the result")
}

// TestHighlightPassDropsAStaleResult: a result made for a text that has changed since is not adopted, and
// the pass for the text the editor shows now is run.
func TestHighlightPassDropsAStaleResult(t *testing.T) {
	clock := &fakeClock{}
	pass := newHighlightPass(clock.hooks())
	pass.changed(snapshotOf(1, "a\n"), 0)
	assert.Len(t, clock.background, 1, "a pass with no delay starts at once")

	pass.changed(snapshotOf(2, "ab\n"), highlightDelay)
	clock.drain()
	assert.Empty(t, clock.adopted, "the result for version 1 is not the text now")

	clock.timers[0]()
	clock.drain()
	assert.Len(t, clock.adopted, 1)
	assert.Equal(t, uint64(2), clock.adopted[0][filediff.SideNew].version)
}

// TestHighlightPassStopsWhenTheEditorCloses: after close, a timer or a result does nothing.
func TestHighlightPassStopsWhenTheEditorCloses(t *testing.T) {
	clock := &fakeClock{}
	pass := newHighlightPass(clock.hooks())
	pass.changed(snapshotOf(1, "a\n"), highlightDelay)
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
	h := newEditHighlight("main.c", lines, testAppearance())
	h.version = 1

	alone := h.tokensOf(1, lines[1].Text, lines[1].Ending)
	assert.NotEqual(t, chroma.CommentMultiline, alone[0].Type, "alone, the line is not seen in its comment")

	h.adopt(highlightWhole("main.c", lines, 1))
	whole := h.tokensOf(1, lines[1].Text, lines[1].Ending)
	assert.Equal(t, chroma.CommentMultiline, whole[0].Type, "the pass shows the comment's colour")
}

// TestHighlightKeepsTheTokensOfUnchangedLinesWhileTyping: after an edit on another line, the lines it did not
// change keep their tokens, so a multi-line comment is still coloured without another pass.
func TestHighlightKeepsTheTokensOfUnchangedLinesWhileTyping(t *testing.T) {
	text := "/* start\ninside */\nint x;\n"
	lines := filediff.SplitLines(text)
	h := newEditHighlight("main.c", lines, testAppearance())
	h.version = 1
	h.adopt(highlightWhole("main.c", lines, 1))
	before := h.tokensOf(1, lines[1].Text, lines[1].Ending)

	edited := filediff.SplitLines("/* start\ninside */\nint xy;\n")
	h.carry(edited, 2)
	after := h.tokensOf(1, edited[1].Text, edited[1].Ending)
	assert.Equal(t, before, after, "the unchanged line keeps the tokens it had")
	assert.Equal(t, chroma.CommentMultiline, after[0].Type)
}

// testAppearance is the appearance the highlighting tests use.
func testAppearance() fileHighlightAppearance {
	return fileHighlightAppearance{trueColor: true}
}

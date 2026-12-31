package gui

import (
	"sync/atomic"
	"time"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: the whole-file colouring of the diff editor and the merge editor. Each line is tokenised when it is
// first drawn, so that a line inside a multi-line comment is not coloured as a comment until the whole file
// is read. The pass tokenises the versions of the file as a whole, on goroutines, after the text has been
// still for highlightDelay, and hands over their tokens as they come. A change of the text stops it, and it
// starts again for the new text. The pass has no notion of the UI or of time of its own, so the editor's
// hooks supply them.

// highlightDelay is how long the text must stay unchanged before the pass starts.
const highlightDelay = 300 * time.Millisecond

// highlightSnapshot is the text the pass is for: the file's lexer, and the lines of each version of it that the
// editor shows. The lines are not changed by the editor (see filediff.Edit), so a pass may read them.
type highlightSnapshot struct {
	// lexer is nil for a file that is shown as plain text.
	lexer *highlight.Lexer
	lines [][]filediff.Line
	// raw says that the lines are shown as they are, with their control characters.
	raw bool
}

// highlightPassHooks are the places the pass runs in. after runs a function on the UI thread after a delay,
// background runs a function off the UI thread, onUI runs a function on the UI thread, and adopt takes tokens
// of a version whose text is still the editor's, on the UI thread.
type highlightPassHooks struct {
	after      func(d time.Duration, f func())
	background func(f func())
	onUI       func(f func())
	adopt      func(version int, b highlight.Batch)
}

// passHooks are the hooks of an editor of the gui, which takes the tokens with adopt.
func (gui *Gui) passHooks(adopt func(version int, b highlight.Batch)) highlightPassHooks {
	onUI := func(f func()) {
		gui.g.UpdateBackground(func(*gocui.Gui) error { f(); return nil })
	}
	return highlightPassHooks{
		after:      func(d time.Duration, f func()) { time.AfterFunc(d, utils.SafeFunc(func() { onUI(f) })) },
		background: func(f func()) { go utils.Safe(f) },
		onUI:       onUI,
		adopt:      adopt,
	}
}

// highlightPass is the scheduling of the whole-file colouring. It is used on the UI thread only.
type highlightPass struct {
	hooks highlightPassHooks
	// stop ends what runs, or is due, for the text before the last change.
	stop *atomic.Bool
	// done are the lines of each version whose tokens have all been adopted.
	done   [][]filediff.Line
	closed bool
}

// newHighlightPass returns a pass that nothing has been asked to do yet.
func newHighlightPass(hooks highlightPassHooks) *highlightPass {
	return &highlightPass{hooks: hooks, stop: &atomic.Bool{}}
}

// changed starts a pass for the text the editor shows after the delay, and stops the one for the text before
// it. With no delay the pass starts at once.
func (p *highlightPass) changed(snap highlightSnapshot, delay time.Duration) {
	if p.closed {
		return
	}
	p.stop.Store(true)
	stop := &atomic.Bool{}
	p.stop = stop
	// The editor drops the tokens of the lines that change, so they are needed again if the text goes back to
	// what it was.
	for version, lines := range p.done {
		if version >= len(snap.lines) || !sameSlice(lines, snap.lines[version]) {
			p.done[version] = nil
		}
	}
	if delay <= 0 {
		p.start(snap, stop)
		return
	}
	p.hooks.after(delay, func() {
		if !stop.Load() {
			p.start(snap, stop)
		}
	})
}

// start tokenises the versions of the text, but for those that an edit of another one left as they were.
func (p *highlightPass) start(snap highlightSnapshot, stop *atomic.Bool) {
	lexer := snap.lexer
	if lexer == nil {
		return
	}
	for len(p.done) < len(snap.lines) {
		p.done = append(p.done, nil)
	}
	for version, lines := range snap.lines {
		if len(lines) == 0 || sameSlice(p.done[version], lines) {
			continue
		}
		// What is handed to the UI thread may get there after the text has changed.
		onUI := func(f func()) {
			p.hooks.onUI(func() {
				if !stop.Load() {
					f()
				}
			})
		}
		p.hooks.background(func() {
			syntaxSlots <- struct{}{}
			defer func() { <-syntaxSlots }()
			if stop.Load() {
				return
			}
			complete := lexer.Tokenise(shownRunes(lines, snap.raw), len(lines), stop.Load, func(b highlight.Batch) bool {
				onUI(func() { p.hooks.adopt(version, b) })
				return true
			})
			if complete {
				onUI(func() { p.done[version] = lines })
			}
		})
	}
}

// sameSlice reports whether two texts are the same lines in memory, as those of a version that no edit was
// made to are.
func sameSlice(a, b []filediff.Line) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

// close stops the pass: what runs ends, no pass starts, and no tokens are adopted.
func (p *highlightPass) close() {
	p.closed = true
	p.stop.Store(true)
}

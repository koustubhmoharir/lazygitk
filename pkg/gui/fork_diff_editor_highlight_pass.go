package gui

import (
	"time"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

// Fork: the whole-file colouring of the diff editor. Each line is tokenised when it is first drawn, so
// that a line inside a multi-line comment is not coloured as a comment until the whole file is read. The
// pass tokenises both sides as a whole, on a goroutine, after the text has been still for highlightDelay,
// and its result is adopted only if the text it was made from is still the text the editor shows. It runs
// one at a time: a change that comes while it runs waits for it, and starts its own pass once it has
// finished. The pass has no notion of the UI or of time of its own, so the editor's hooks supply them.

// highlightDelay is how long the text must stay unchanged before the pass starts.
const highlightDelay = 300 * time.Millisecond

// highlightSnapshot is the text the pass is for: the content version it was taken at, the file's path, and
// each side's lines. The lines are not changed by the editor (see filediff.Edit), so a pass may read them.
type highlightSnapshot struct {
	content uint64
	path    string
	lines   [2][]filediff.Line
}

// highlightPassHooks are the places the pass runs in. after runs a function on the UI thread after a delay,
// background runs a function off the UI thread, onUI runs a function on the UI thread, and adopt takes the
// results of a pass whose text is still the editor's, on the UI thread.
type highlightPassHooks struct {
	after      func(d time.Duration, f func())
	background func(f func())
	onUI       func(f func())
	adopt      func(results [2]highlightResult)
}

// highlightPass is the scheduling of the whole-file colouring. It is used on the UI thread only.
type highlightPass struct {
	hooks     highlightPassHooks
	wanted    highlightSnapshot
	hasWanted bool
	// gen counts the changes that scheduled a pass, so that a timer for an older change does nothing.
	gen     uint64
	running bool
	// again is set when a pass was due while one ran, so that the next one starts when that one ends.
	again  bool
	closed bool
}

// newHighlightPass returns a pass that nothing has been asked to do yet.
func newHighlightPass(hooks highlightPassHooks) *highlightPass {
	return &highlightPass{hooks: hooks}
}

// changed records the text the editor shows, and starts a pass for it after the delay. With no delay the
// pass starts at once.
func (p *highlightPass) changed(snap highlightSnapshot, delay time.Duration) {
	if p.closed {
		return
	}
	p.wanted, p.hasWanted = snap, true
	p.gen++
	gen := p.gen
	if delay <= 0 {
		p.fire(gen)
		return
	}
	p.hooks.after(delay, func() { p.fire(gen) })
}

// fire starts a pass, unless the change that scheduled it has been superseded, or a pass is running, in
// which case the pass is due again when that one ends.
func (p *highlightPass) fire(gen uint64) {
	if p.closed || gen != p.gen || !p.hasWanted {
		return
	}
	if p.running {
		p.again = true
		return
	}
	p.start()
}

// start runs a pass for the text that is wanted now.
func (p *highlightPass) start() {
	p.running, p.again = true, false
	snap := p.wanted
	p.hooks.background(func() {
		var results [2]highlightResult
		for s := range snap.lines {
			results[s] = highlightWhole(snap.path, snap.lines[s], snap.content)
		}
		p.hooks.onUI(func() { p.finish(snap.content, results) })
	})
}

// finish takes the result of a pass on the UI thread. It is adopted when its text is the one wanted now,
// and dropped otherwise. A pass that was due while this one ran starts when the text has moved on.
func (p *highlightPass) finish(content uint64, results [2]highlightResult) {
	p.running = false
	if p.closed {
		return
	}
	if p.hasWanted && content == p.wanted.content {
		p.hooks.adopt(results)
	}
	if p.again && p.hasWanted && p.wanted.content != content {
		p.start()
	}
}

// close stops the pass: no pass starts, and a result that arrives is dropped.
func (p *highlightPass) close() {
	p.closed = true
	p.gen++
	p.again = false
}

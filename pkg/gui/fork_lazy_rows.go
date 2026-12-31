package gui

import (
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: the lines of the built-in read views, drawn one at a time. The view reads only as far as it is
// scrolled, so the lines of a large file that nobody looks at are never drawn, and the first ones are there at
// once. A line is drawn with the syntax colours that there are when it is read, and the view asks for the
// lines it shows again until they have their final ones (see fork_syntax.go and gocui's SetFreshLine).

// syntaxGrace is how long the first line waits for the colours of the first screen of lines, so that a file
// that is quickly tokenised, as most are, is shown with its final colours at once.
const syntaxGrace = 60 * time.Millisecond

// firstScreen is the number of lines that the first one waits for.
const firstScreen = 100

// lineColours is how far the colouring of a line is.
type lineColours uint8

const (
	// coloursPlain: the line has no syntax colours.
	coloursPlain lineColours = iota
	// coloursAlone: it was tokenised alone.
	coloursAlone
	// coloursFinal: it has the colours that it will keep.
	coloursFinal
)

// rowSource is what lazyRows are drawn from.
type rowSource struct {
	count int
	// draw returns line i. alone says to colour text that has no tokens yet by its line alone. The reader
	// and the UI thread draw at the same time, so each has a function of its own.
	draw, drawOnUI func(i int, alone bool) string
	// final reports whether what draw returns for a line won't change any more.
	final func(i int) bool
	// wait waits for the colours of the lines before upTo, until late is closed.
	wait func(upTo int, late <-chan struct{})
}

// lazyRows are lines of a view that are drawn when they are read.
type lazyRows struct {
	rowSource
	mutex sync.Mutex
	// colours are those that each line was last drawn with.
	colours []lineColours
}

func newLazyRows(source rowSource) *lazyRows {
	return &lazyRows{rowSource: source, colours: make([]lineColours, source.count)}
}

// line draws line i for the reader.
func (r *lazyRows) line(i int) string {
	if i == 0 {
		late := make(chan struct{})
		timer := time.AfterFunc(syntaxGrace, utils.SafeFunc(func() { close(late) }))
		defer timer.Stop()
		r.wait(min(firstScreen, r.count), late)
	}
	colours := coloursPlain
	// Tokens that come after this are only used one time too many.
	if r.final(i) {
		colours = coloursFinal
	}
	text := r.draw(i, false)
	r.setColours(i, colours)
	return text
}

// fresh is the gocui.FreshLine of the lines.
func (r *lazyRows) fresh(i int) (string, bool) {
	if i < 0 || i >= r.count {
		return "", false
	}
	r.mutex.Lock()
	colours := r.colours[i]
	r.mutex.Unlock()
	switch {
	case colours == coloursFinal:
		return "", false
	case r.final(i):
		colours = coloursFinal
	case colours == coloursAlone:
		return "", false
	default:
		colours = coloursAlone
	}
	text := r.drawOnUI(i, true)
	r.setColours(i, colours)
	return text, true
}

func (r *lazyRows) setColours(i int, colours lineColours) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.colours[i] = colours
}

// reader returns a reader of the lines, each with a line break after it but the last.
func (r *lazyRows) reader() io.Reader {
	return &lazyReader{rows: r}
}

// text returns all the lines, as the reader gives them.
func (r *lazyRows) text() string {
	lines := make([]string, r.count)
	for i := range lines {
		lines[i] = r.line(i)
	}
	return strings.Join(lines, "\n")
}

// lazyReader reads the lines, one with each Read at the most.
type lazyReader struct {
	rows    *lazyRows
	next    int
	pending string
}

func (r *lazyReader) Read(p []byte) (int, error) {
	if r.pending == "" {
		if r.next == r.rows.count {
			return 0, io.EOF
		}
		r.pending = r.rows.line(r.next)
		r.next++
		if r.next < r.rows.count {
			r.pending += "\n"
		}
	}
	n := copy(p, r.pending)
	r.pending = r.pending[n:]
	return n, nil
}

// lazyParts are the lazy rows of a view that has several, each from a line of the view on.
type lazyParts struct {
	mutex sync.Mutex
	first []int
	rows  []*lazyRows
}

// add adds rows below those that the view has.
func (p *lazyParts) add(first int, rows *lazyRows) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.first = append(p.first, first)
	p.rows = append(p.rows, rows)
}

func (p *lazyParts) fresh(line int) (string, bool) {
	p.mutex.Lock()
	i := sort.SearchInts(p.first, line+1) - 1
	var rows *lazyRows
	if i >= 0 {
		rows, line = p.rows[i], line-p.first[i]
	}
	p.mutex.Unlock()
	if rows == nil {
		return "", false
	}
	return rows.fresh(line)
}

// showFreshLines has the view ask for its lines' colours from the first paint of the task on.
func (gui *Gui) showFreshLines(view *gocui.View, taskKey string, fresh gocui.FreshLine) {
	gui.getManager(view).AddPaintHookForNextTask(taskKey, func() { view.SetFreshLine(fresh) }, func() {})
}

// redrawWithSyntax draws the view again after some of its syntax colours have come.
func (gui *Gui) redrawWithSyntax(view *gocui.View) {
	view.Redraw()
	gui.g.UpdateContentOnlyBackground(func(*gocui.Gui) error { return nil })
}

// syntaxWork returns the tokenising that belongs to the render: it ends when the view is asked to show
// something else.
func (gui *Gui) syntaxWork(spec renderSpec) syntaxWork {
	return syntaxWork{stopped: spec.superseded, arrived: func() { gui.redrawWithSyntax(spec.view) }}
}

// superseded reports whether the view has been asked to show something else since the render was made.
func (spec renderSpec) superseded() bool {
	return spec.isSuperseded != nil && spec.isSuperseded()
}

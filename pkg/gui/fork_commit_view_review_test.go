package gui

import (
	"io"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

// pageUnderReview is a rendered page of two files, with its review attached to a view. Its parts
// can be shown one at a time.
type pageUnderReview struct {
	review *pageReview
	view   *gocui.View
	page   *commitViewPage
}

func newPageUnderReview(t *testing.T, layout config.DiffLayout, width int) *pageUnderReview {
	t.Helper()
	source := &fakeCommitViewSource{header: testHeader(), files: []git_commands.ChangedFile{modified("first.txt", 1, 1), modified("second.txt", 1, 1)}}
	source.header.Body = "A message that is long enough for the view to wrap it between two of its words somewhere."
	page := newTestCommitViewPage(source, width)
	page.task.Options.Layout = layout
	view := gocui.NewView("main", 0, 0, width+1, 60, gocui.OutputNormal)
	view.Wrap, view.Highlight = true, true
	view.SetContentWidth(width)
	pane := context.NewMainContext(view, "main", "main", nil)
	gui := &Gui{helpers: &helpers.Helpers{}}
	review := newPageReview(gui, pane, view, "abc", types.SplitDiff(layout, width, true), 0)
	view.ReviewLine = review.decoration
	page.add = review.add
	return &pageUnderReview{review: review, view: view, page: page}
}

// showPart shows the next part of the page.
func (p *pageUnderReview) showPart(t *testing.T) bool {
	t.Helper()
	shown, ok := 0, true
	reader := &chunkReader{closed: &p.page.closed, next: func() (pagePart, bool) {
		if shown++; shown > 1 {
			return pagePart{}, false
		}
		var part pagePart
		part, ok = p.page.next()
		return part, ok
	}}
	_, err := io.Copy(p.view, reader)
	assert.NoError(t, err)
	return ok
}

func (p *pageUnderReview) showAll(t *testing.T) {
	t.Helper()
	for p.showPart(t) {
	}
}

// goTo puts the cursor on the first view line that has the text.
func (p *pageUnderReview) goTo(t *testing.T, text string) int {
	t.Helper()
	for y, line := range p.view.ViewBufferLines() {
		if strings.Contains(line, text) {
			p.view.FocusPoint(0, y, false)
			return y
		}
	}
	t.Fatalf("no line with %q in:\n%s", text, strings.Join(p.view.ViewBufferLines(), "\n"))
	return 0
}

func (p *pageUnderReview) lineUnderCursor() string {
	return p.view.ViewBufferLines()[p.view.SelectedLineIdx()]
}

func (p *pageUnderReview) press(t *testing.T, key gocui.KeyName, mod gocui.Modifier) {
	t.Helper()
	assert.True(t, p.review.key(gocui.NewKey(key, "", mod)))
}

func (p *pageUnderReview) selectedText() string {
	return p.review.current.review.editor().SelectedText()
}

var bothLayouts = []config.DiffLayout{config.DiffLayoutInline, config.DiffLayoutSideBySide}

func TestCommitViewReviewDelegatesToTheFileUnderTheCursor(t *testing.T) {
	for _, layout := range bothLayouts {
		p := newPageUnderReview(t, layout, 80)
		p.showAll(t)
		p.goTo(t, "new of second.txt")
		p.review.Toggle()
		assert.True(t, p.review.Text)
		for range 3 {
			p.press(t, gocui.KeyArrowRight, gocui.ModShift)
		}
		assert.Equal(t, "new", p.selectedText(), layout)
		assert.Equal(t, "second.txt", p.review.current.key.path)

		target := p.review.Target()
		assert.Equal(t, "second.txt", target.Path)
		assert.Equal(t, types.DiffLineInfo{Type: types.DiffLineAdded, NewLine: 1}, target.Line.Info)
		assert.Equal(t, filediff.Position{Line: 0, Offset: 3}, target.Line.Position)
		assert.Equal(t, context.CommitViewEnterFile, p.review.Enter())
	}
}

func TestCommitViewReviewEnterByRow(t *testing.T) {
	p := newPageUnderReview(t, config.DiffLayoutInline, 80)
	p.showAll(t)
	for _, tc := range []struct {
		text string
		want context.CommitViewEnter
	}{
		{"Do a thing", context.CommitViewEnterNothing},
		{"2 files changed", context.CommitViewEnterNothing},
		{"M second.txt  ", context.CommitViewEnterDiff},
		{"M second.txt ──", context.CommitViewEnterFile},
		{"old of second.txt", context.CommitViewEnterFile},
	} {
		p.goTo(t, tc.text)
		assert.Equal(t, tc.want, p.review.Enter(), tc.text)
	}
	p.goTo(t, "old of second.txt")
	assert.Equal(t, types.DiffLineInfo{Type: types.DiffLineDeleted, OldLine: 1}, p.review.Target().Line.Info)
	p.goTo(t, "M second.txt  ")
	assert.Equal(t, "second.txt", p.review.Target().ListPath)
}

func TestCommitViewReviewKeepsTheSelectionWhileFilesAreAdded(t *testing.T) {
	for _, layout := range bothLayouts {
		p := newPageUnderReview(t, layout, 80)
		p.showPart(t)
		p.showPart(t)
		p.goTo(t, "new of first.txt")
		p.review.Toggle()
		p.press(t, gocui.KeyArrowRight, gocui.ModShift)
		p.showAll(t)
		assert.Equal(t, "n", p.selectedText(), layout)
		assert.Contains(t, p.lineUnderCursor(), "new of first.txt")
	}
}

func TestCommitViewReviewSelectionStaysInItsBlock(t *testing.T) {
	for _, layout := range bothLayouts {
		p := newPageUnderReview(t, layout, 80)
		p.showAll(t)
		p.goTo(t, "new of first.txt")
		p.review.Toggle()
		p.press(t, gocui.KeyArrowRight, gocui.ModShift)
		for range 5 {
			p.press(t, gocui.KeyArrowDown, gocui.ModShift)
		}
		assert.Contains(t, p.lineUnderCursor(), "new of first.txt", layout)
		assert.Equal(t, "n", p.selectedText())

		// A click with Shift in another file extends to the end of this one.
		y := p.goTo(t, "new of second.txt")
		x := len("  1 + ") + 3
		if layout == config.DiffLayoutSideBySide {
			x = 70
		}
		p.review.Click(x, y, true, false)
		assert.Contains(t, p.lineUnderCursor(), "new of first.txt")

		// Moving on without Shift leaves the block, and the selection with it.
		p.press(t, gocui.KeyArrowDown, gocui.ModNone)
		assert.Empty(t, p.selectedText())
		assert.False(t, p.review.current.key.diff)
		assert.Equal(t, "second.txt", p.review.current.key.path)
	}
}

func TestCommitViewReviewShiftPageStopsAtTheBlocksEdge(t *testing.T) {
	p := newPageUnderReview(t, config.DiffLayoutInline, 80)
	p.showAll(t)
	p.goTo(t, "Do a thing")
	p.review.Toggle()
	for range 3 {
		p.press(t, gocui.KeyPgdn, gocui.ModShift)
	}
	assert.Contains(t, p.lineUnderCursor(), "M second.txt  ")
	assert.Contains(t, p.selectedText(), "2 files changed")
}

func TestCommitViewReviewTextOutsideFiles(t *testing.T) {
	p := newPageUnderReview(t, config.DiffLayoutInline, 30)
	p.showAll(t)
	// A wrapped line of the message: the caret goes by the words that the view breaks between.
	start := p.goTo(t, "A message")
	p.review.Toggle()
	p.press(t, gocui.KeyArrowDown, gocui.ModNone)
	assert.Equal(t, start+1, p.view.SelectedLineIdx())
	for range 3 {
		p.press(t, gocui.KeyArrowRight, gocui.ModShift)
	}
	second := p.view.ViewBufferLines()[start+1]
	assert.Equal(t, second[:3], p.selectedText())
	selection := p.review.decoration(mustBufferLine(p.view, start+1), 1, p.view.LineWrapping(mustBufferLine(p.view, start+1))).Selection
	assert.Equal(t, gocui.ColumnRange{Start: 0, End: 3}, selection)

	// In Row the view highlights such a line as any selected one.
	p.review.Toggle()
	assert.True(t, p.review.decoration(mustBufferLine(p.view, start), 0, gocui.LineWrapping{}).Plain)
}

func mustBufferLine(view *gocui.View, y int) int {
	line, _ := view.BufferLineForViewLine(y)
	return line
}

func TestCommitViewReviewCopySpans(t *testing.T) {
	for _, layout := range bothLayouts {
		p := newPageUnderReview(t, layout, 80)
		p.showAll(t)
		first := mustBufferLine(p.view, p.goTo(t, "new of first.txt"))
		last := mustBufferLine(p.view, p.goTo(t, "new of second.txt"))
		spans := p.review.CopySpans(first, last)
		assert.Len(t, spans, 3, layout)
		assert.Empty(t, spans[0].Text)
		assert.Equal(t, first, spans[0].First)
		// The heading is copied as shown.
		assert.Regexp(t, "^\nM second.txt ─+\n$", spans[1].Text)
		assert.Empty(t, spans[2].Text)
		assert.Equal(t, last, spans[2].Last)
	}
}

func TestCommitViewReviewPlaceAtAnotherWidth(t *testing.T) {
	for _, layout := range bothLayouts {
		for _, text := range []string{"new of second.txt", "somewhere."} {
			p := newPageUnderReview(t, layout, 90)
			p.showAll(t)
			p.goTo(t, text)
			p.review.Toggle()
			for range 4 {
				p.press(t, gocui.KeyArrowRight, gocui.ModNone)
			}
			p.press(t, gocui.KeyArrowRight, gocui.ModShift)
			selected := p.selectedText()
			caret, ok := p.review.Caret()
			assert.True(t, ok)
			place := p.review.Place().(*pagePlace)

			again := newPageUnderReview(t, layout, 45)
			again.showAll(t)
			again.review.show(place)
			assert.True(t, again.review.Text)
			assert.Equal(t, selected, again.selectedText(), "%v %s", layout, text)
			after, ok := again.review.Caret()
			assert.True(t, ok)
			assert.Equal(t, caret, after)
			assert.Equal(t, p.review.current.key, again.review.current.key)
		}
	}
}

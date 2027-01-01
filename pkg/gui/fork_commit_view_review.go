package gui

import (
	"regexp"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: the review of a commit's page. The page is a run of blocks, each with a diffReview of its
// own: the text above the first file, each file's heading with its notes, and each drawn diff. The
// page hands every operation to the block of the row under the cursor, so that they work as in the
// view of one file. The mode, the side, the column and the sideways scroll are the page's, which
// the blocks' reviews share; a text selection stays in its block.

// pageKey names a block in every rendering of a page: by its file, "" above the first one, and by
// whether it is the file's diff.
type pageKey struct {
	path string
	diff bool
}

// pageBlock is one block of a page. The render's goroutine makes it, and it is the UI thread's once
// added to the page's review.
type pageBlock struct {
	key    pageKey
	review *diffReview
	// file is the file of a heading or a diff.
	file *git_commands.ChangedFile
	// links are the files that the lines of the file list go to, by line of the block, and
	// submodules are those of them that are submodules.
	links      map[int]string
	submodules map[string]bool
	// stops are the occurrences of the text in the block (see occurrenceStops).
	stops []reviewStop
}

var pageRecord = regexp.MustCompile("\x1b\\]1717;[^\x07]*\x07")

// shownText returns a line of the page as it reads on screen.
func shownText(line string) string {
	return utils.Decolorise(pageRecord.ReplaceAllString(line, ""))
}

// newTextReview returns the review of a block of text, given as the lines of the page: rows without
// numbers, the same on both sides.
func newTextReview(state *context.DiffReview, lines []string, width, tab int, wrap bool) *diffReview {
	r := &diffReview{DiffReview: state, plain: true, width: width, tab: max(1, tab), wrap: wrap, lastY: -1}
	text := make([]filediff.Line, len(lines))
	for i, line := range lines {
		text[i] = filediff.Line{Text: shownText(line)}
		r.rows = append(r.rows, reviewRow{Row: filediff.Row{Kind: filediff.RowContext, Old: i, New: i}})
	}
	r.lines = [2][]filediff.Line{text, text}
	for side := range r.buffers {
		r.buffers[side] = make([]int, len(lines))
		for i := range lines {
			r.buffers[side][i] = i
		}
	}
	r.makeEditors()
	return r
}

type pageReview struct {
	*context.DiffReview
	gui  *Gui
	pane *context.MainContext
	view *gocui.View
	// blocks are those shown so far, in page order, without gaps.
	blocks []*pageBlock
	// current is the block that the cursor was last in.
	current *pageBlock
	// limit is how far the widest of the files' columns can be scrolled sideways.
	limit int
	// text is the text whose occurrences the page shows, and stops are those of the blocks added so far,
	// in page order (see fork_commit_view_occurrences.go).
	text  string
	stops []pageStop
}

// pageStop is a stop of a block of a page.
type pageStop struct {
	block *pageBlock
	stop  reviewStop
}

func newPageReview(gui *Gui, pane *context.MainContext, view *gocui.View, identity string, split bool, scroll int) *pageReview {
	p := &pageReview{
		DiffReview: &context.DiffReview{Comparison: identity, Split: split, Scroll: scroll, Side: filediff.SideNew},
		gui:        gui, pane: pane, view: view,
	}
	// Fork: each file of the page has its own language, which is that of its block's rows. A file's
	// note, such as one that is binary, has a block of text with no language, and is passed over.
	p.Language = func(path string) (highlight.FileLanguage, bool) {
		for _, b := range p.blocks {
			if b.review != nil && b.file != nil && b.file.Path == path && b.review.language != (highlight.FileLanguage{}) {
				return b.review.language, true
			}
		}
		return highlight.FileLanguage{}, false
	}
	p.Resize = func(int) {}
	p.Toggle = func() {
		if b := p.sync(); b != nil {
			b.review.toggle()
		}
	}
	p.Block = func() {
		if b := p.sync(); b != nil {
			b.review.block()
		}
	}
	p.Clear = func() bool {
		b := p.sync()
		return b != nil && b.review.clear()
	}
	p.SwitchSide = func() {
		if b := p.sync(); b != nil {
			b.review.switchSide()
		}
	}
	p.Caret = func() (filediff.Caret, bool) {
		if b := p.sync(); b != nil {
			return b.review.caret()
		}
		return filediff.Caret{}, false
	}
	p.Position = func() (filediff.Position, bool) {
		if b := p.sync(); b != nil {
			return b.review.position()
		}
		return filediff.Position{}, false
	}
	p.Restore = func(side filediff.Side, position filediff.Position) {
		if b := p.sync(); b != nil {
			b.review.restore(side, position)
		}
	}
	p.Click = p.click
	p.CopySpans = p.copySpans
	p.Enter = p.enter
	p.Target = p.target
	p.Place = p.place
	p.ListLine = p.listLine
	p.JumpOrigin = p.jumpOrigin
	p.ReturnTo = p.returnTo
	return p
}

// add appends a block whose rows are about to be shown.
func (p *pageReview) add(b *pageBlock) {
	r := b.review
	r.DiffReview = p.DiffReview
	r.gui, r.pane, r.view = p.gui, p.pane, p.view
	r.gutter = p.view.InnerWidth() - r.width
	r.owner, r.scrollLimit = p.moveTo, &p.limit
	p.limit = max(p.limit, r.limit)
	p.blocks = append(p.blocks, b)
	for _, stop := range b.stops {
		p.stops = append(p.stops, pageStop{block: b, stop: stop})
	}
	// Fork: the stops of a page that is not the view's content yet are shown once it is (see
	// installPageReview).
	if len(b.stops) > 0 && p.pane.Review == p.DiffReview {
		p.showOccurrences()
	}
}

func (gui *Gui) installPageReview(view *gocui.View, p *pageReview) {
	old := p.pane.Review
	gui.installReview(view, nil)
	p.Text = p.pane.PreferText
	if old != nil && old != p.DiffReview && old.Comparison == p.Comparison {
		p.Side, p.Column, p.BlockAnchor = old.Side, old.Column, old.BlockAnchor
	}
	p.pane.Review = p.DiffReview
	if place, ok := p.pane.JumpPlace.(*pagePlace); ok && place.identity != p.Comparison {
		p.pane.JumpPlace = nil
	}
	view.ReviewLine, view.ReviewKey, view.ReviewCaret = p.decoration, p.key, p.cursor
	// Fork: the page's occurrences are shown once the page is, and for as long as it is the view's.
	p.showOccurrences()
}

func (p *pageReview) blockAt(buffer int) *pageBlock {
	i, found := slices.BinarySearchFunc(p.blocks, buffer, func(b *pageBlock, line int) int { return b.review.first - line })
	if !found {
		i--
	}
	if i < 0 || buffer >= p.blocks[i].review.first+len(p.blocks[i].review.rows) {
		return nil
	}
	return p.blocks[i]
}

func (p *pageReview) blockAtView(y int) *pageBlock {
	buffer, ok := p.view.BufferLineForViewLine(y)
	if !ok {
		return nil
	}
	return p.blockAt(buffer)
}

// sync returns the block of the row under the cursor.
func (p *pageReview) sync() *pageBlock {
	b := p.blockAtView(p.view.SelectedLineIdx())
	p.enterBlock(b)
	return b
}

// enterBlock makes b the current block. A text selection doesn't reach past its block, so the one
// left behind is dropped.
func (p *pageReview) enterBlock(b *pageBlock) {
	if b == p.current {
		return
	}
	if p.current != nil {
		for _, editor := range p.current.review.editors {
			editor.MoveTo(editor.Caret().Cursor, false)
		}
		p.current.review.pending = nil
	}
	if b != nil {
		b.review.lastY = -1
	}
	p.current = b
}

// moveTo is the reviews' owner. A selection is not extended out of its block.
func (p *pageReview) moveTo(y int, extend bool) *diffReview {
	b := p.blockAtView(y)
	if b == nil || extend && b != p.current {
		return nil
	}
	p.enterBlock(b)
	return b.review
}

func (p *pageReview) decoration(buffer, segment int, wrapping gocui.LineWrapping) gocui.ReviewLine {
	if b := p.blockAt(buffer); b != nil {
		return b.review.decoration(buffer, segment, wrapping)
	}
	return gocui.ReviewLine{Marker: -1, Plain: true}
}

func (p *pageReview) cursor() (int, bool) {
	if b := p.sync(); b != nil {
		return b.review.cursor()
	}
	return 0, false
}

func (p *pageReview) key(key gocui.Key) bool {
	if !p.view.Highlight {
		return false
	}
	b := p.sync()
	if b == nil {
		return false
	}
	// In Row, Ctrl+C copies a range of rows, which may reach across blocks.
	if first, last := p.view.SelectedLineRange(); !p.Text && first != last && reviewKey(key).op == editCopy && p.pane.CopySelection != nil {
		if err := p.pane.CopySelection(); err != nil {
			p.gui.c.ErrorToast(err.Error())
		}
		return true
	}
	return b.review.key(key)
}

func (p *pageReview) click(x, y int, extend, double bool) bool {
	b := p.blockAtView(y)
	if extend && p.Text && p.current != nil && b != p.current {
		// A drag or a Shift+click out of the block extends the selection to its edge.
		b = p.current
		first, _ := p.view.ViewLineForBufferLine(b.review.first)
		last, _ := p.view.LastViewLineForBufferLine(b.review.first + len(b.review.rows) - 1)
		y = min(max(y, first), last)
		p.gui.helpers.DiffLine.ShowSelectionAtLine(p.view, y, false)
	}
	if b == nil {
		return false
	}
	p.enterBlock(b)
	return b.review.click(x, y, extend, double)
}

func (p *pageReview) copySpans(first, last int) []context.CopySpan {
	var spans []context.CopySpan
	for _, b := range p.blocks {
		start := b.review.first
		from, to := max(first, start), min(last, start+len(b.review.rows)-1)
		if from > to {
			continue
		}
		if b.key.diff {
			spans = append(spans, context.CopySpan{First: from, Last: to})
			continue
		}
		var text strings.Builder
		for _, line := range b.review.lines[filediff.SideNew][from-start : to-start+1] {
			text.WriteString(strings.TrimRight(line.Text, " \t"))
			text.WriteString("\n")
		}
		spans = append(spans, context.CopySpan{Text: text.String()})
	}
	return spans
}

// underCursor returns the block of the row under the cursor and the row's line in it.
func (p *pageReview) underCursor() (*pageBlock, int) {
	buffer, ok := p.view.BufferLineForViewLine(p.view.SelectedLineIdx())
	if !ok {
		return nil, 0
	}
	b := p.blockAt(buffer)
	if b == nil {
		return nil, 0
	}
	return b, buffer - b.review.first
}

func (p *pageReview) enter() context.CommitViewEnter {
	b, offset := p.underCursor()
	switch {
	case b == nil:
		return context.CommitViewEnterNothing
	case b.file == nil:
		if b.links[offset] != "" {
			return context.CommitViewEnterDiff
		}
		return context.CommitViewEnterNothing
	// The first line of a heading's block is the blank one above it.
	case !b.key.diff && offset == 0:
		return context.CommitViewEnterNothing
	}
	return context.CommitViewEnterFile
}

func (p *pageReview) target() *context.CommitViewTarget {
	b, offset := p.underCursor()
	switch p.enter() {
	case context.CommitViewEnterNothing:
		return nil
	case context.CommitViewEnterDiff:
		path := b.links[offset]
		return &context.CommitViewTarget{ListPath: path, Submodule: b.submodules[path]}
	case context.CommitViewEnterFile:
	}
	target := &context.CommitViewTarget{
		Path:      b.file.Path,
		Submodule: isSubmoduleChange(*b.file),
		// A stash's untracked files are marked ? (see CommitCommands.StashChangedFiles).
		Untracked: b.file.Status == "?",
	}
	if b.key.diff {
		target.Line = p.sourceLine(b, offset)
	}
	return target
}

func isSubmoduleChange(file git_commands.ChangedFile) bool {
	return file.OldMode == git_commands.GitModeSubmodule || file.NewMode == git_commands.GitModeSubmodule
}

// sourceLine returns the line of a file that the row of its diff shows, on the page's side where
// the row has it. In Text it is the line of the text cursor.
func (p *pageReview) sourceLine(b *pageBlock, offset int) *context.CommitViewLine {
	r := b.review
	var caret *filediff.Position
	if p.Text && p.sync() == b {
		if position, ok := r.position(); ok {
			caret = &position
			if position.Line < len(r.buffers[p.Side]) && r.buffers[p.Side][position.Line] >= 0 {
				offset = r.buffers[p.Side][position.Line]
			}
		}
	}
	row := r.rows[offset]
	line := &context.CommitViewLine{Side: p.Side}
	if row.Kind == filediff.RowFold {
		line.Info = types.DiffLineInfo{Type: types.DiffLineHunkHeader, NewLine: min(row.Hidden.NewEnd+1, len(r.lines[filediff.SideNew]))}
		line.Position.Line = max(line.Info.NewLine-1, 0)
		return line
	}
	if lineOfSide(row.Row, line.Side) < 0 {
		line.Side = 1 - line.Side
	}
	line.Position.Line = lineOfSide(row.Row, line.Side)
	if caret != nil && line.Side == p.Side {
		line.Position = *caret
	}
	switch {
	case row.Kind == filediff.RowContext:
		line.Info = types.DiffLineInfo{Type: types.DiffLineContext, OldLine: row.Old + 1, NewLine: row.New + 1}
	case line.Side == filediff.SideOld:
		line.Info = types.DiffLineInfo{Type: types.DiffLineDeleted, OldLine: row.Old + 1}
	default:
		line.Info = types.DiffLineInfo{Type: types.DiffLineAdded, NewLine: row.New + 1}
	}
	return line
}

// pageRowRef names a row of a page in every rendering of it: by the source line it shows, and
// failing that by where it is in its block.
type pageRowRef struct {
	key             pageKey
	offset, segment int
	side            filediff.Side
	// line is the source line the row shows, or -1.
	line, part int
}

// bufferIn returns the buffer line of the row in the block.
func (ref pageRowRef) bufferIn(r *diffReview) int {
	offset := ref.offset
	if ref.line >= 0 && ref.line < len(r.buffers[ref.side]) && r.buffers[ref.side][ref.line] >= 0 {
		offset = r.buffers[ref.side][ref.line] + ref.part
	}
	return r.first + min(max(offset, 0), len(r.rows)-1)
}

// pagePlace is where a page was left.
type pagePlace struct {
	identity string
	cursor   pageRowRef
	// far is the other end of a range of rows.
	far *pageRowRef
	// screenRow is the line of the view that the cursor was on.
	screenRow, originX int
	selection          types.DiffSelectState
	text               bool
	side               filediff.Side
	column, scroll     int
	blockAnchor        int
	caret              *filediff.Caret
}

func (*pagePlace) IsCommitViewPlace() {}

func (p *pageReview) rowRef(y int) (pageRowRef, bool) {
	buffer, ok := p.view.BufferLineForViewLine(y)
	if !ok {
		return pageRowRef{}, false
	}
	b := p.blockAt(buffer)
	if b == nil {
		return pageRowRef{}, false
	}
	first, _ := p.view.ViewLineForBufferLine(buffer)
	ref := pageRowRef{key: b.key, offset: buffer - b.review.first, segment: y - first, side: p.Side, line: -1}
	if b.key.diff {
		row := b.review.rows[ref.offset]
		if lineOfSide(row.Row, ref.side) < 0 {
			ref.side = 1 - ref.side
		}
		ref.line, ref.part = lineOfSide(row.Row, ref.side), row.segment
	}
	return ref, true
}

func (p *pageReview) place() context.CommitViewPlace {
	y := p.view.SelectedLineIdx()
	cursor, ok := p.rowRef(y)
	if !ok {
		return nil
	}
	place := &pagePlace{
		identity: p.Comparison, cursor: cursor, screenRow: y - p.view.OriginY(), originX: p.view.OriginX(),
		selection: *p.pane.DiffSelectState(), text: p.Text, side: p.Side, column: p.Column, scroll: p.Scroll,
		blockAnchor: p.BlockAnchor,
	}
	if anchor := p.view.RangeSelectStartY(); anchor >= 0 {
		if far, ok := p.rowRef(anchor); ok {
			place.far = &far
		}
	}
	if b := p.blockAtView(y); p.Text && b == p.current {
		if caret, ok := b.review.caret(); ok {
			place.caret = &caret
		}
	}
	return place
}

func (p *pageReview) viewLineOf(ref pageRowRef) (int, bool) {
	i := slices.IndexFunc(p.blocks, func(b *pageBlock) bool { return b.key == ref.key })
	if i < 0 {
		return 0, false
	}
	buffer := ref.bufferIn(p.blocks[i].review)
	first, ok := p.view.ViewLineForBufferLine(buffer)
	if !ok {
		return 0, false
	}
	last, _ := p.view.LastViewLineForBufferLine(buffer)
	return min(first+ref.segment, last), true
}

// listLine returns the view line of the file list's line for the path.
func (p *pageReview) listLine(path string) (int, bool) {
	if len(p.blocks) == 0 {
		return 0, false
	}
	top := p.blocks[0]
	for line, linked := range top.links {
		if linked == path {
			return p.view.ViewLineForBufferLine(top.review.first + line)
		}
	}
	return 0, false
}

// jumpOrigin is place without what is selected.
func (p *pageReview) jumpOrigin() context.CommitViewPlace {
	place, ok := p.place().(*pagePlace)
	if !ok {
		return nil
	}
	place.far, place.selection = nil, types.DiffSelectState{}
	if place.caret != nil {
		place.caret.HasAnchor = false
	}
	return place
}

func (p *pageReview) returnTo(to context.CommitViewPlace) bool {
	place, ok := to.(*pagePlace)
	if !ok || place.identity != p.Comparison {
		return false
	}
	p.show(place)
	return true
}

// show puts the page, rendered again, where it was left.
func (p *pageReview) show(place *pagePlace) {
	p.Text, p.pane.PreferText = place.text, place.text
	p.Side, p.Column, p.BlockAnchor = place.side, place.column, place.blockAnchor
	y, ok := p.viewLineOf(place.cursor)
	if !ok {
		return
	}
	p.view.CancelRangeSelect()
	*p.pane.DiffSelectState() = place.selection
	if place.far != nil {
		if far, ok := p.viewLineOf(*place.far); ok {
			p.view.SetRangeSelectStart(far)
		}
	}
	b := p.blockAtView(y)
	p.enterBlock(b)
	if place.caret != nil && b != nil {
		r := b.review
		editor := r.editor()
		if place.caret.HasAnchor {
			editor.MoveTo(place.caret.Anchor, false)
		}
		editor.MoveTo(place.caret.Cursor, place.caret.HasAnchor)
		// The row that shows the text cursor at this width.
		if line, _, found := r.coords(editor.Caret().Cursor); found {
			y = line
		}
		r.lastY, r.lastSide = y, p.Side
	}
	p.view.SetOriginY(max(0, y-place.screenRow))
	p.view.SetOriginX(place.originX)
	p.view.FocusPoint(0, y, false)
}

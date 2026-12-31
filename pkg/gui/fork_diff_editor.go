package gui

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
)

// Fork: the diff editor's view, which types into a working file's comparison (see context/fork_diff_editor_context.go).
// It is a main-window view that the editor draws itself, from the file's editing session, on the UI thread: each
// key changes the session, and the view is drawn again at once, with only the screen lines that it shows. The
// layout and the drawing of the rows are in fork_file_edit_*.go; the key table is in fork_diff_editor_keys.go, the
// mouse in fork_diff_editor_mouse.go and the colouring in fork_diff_editor_highlight*.go. This file joins them to
// the view and the session, and keeps what the editor holds between keys.

// diffEditorState is what the editor keeps while it is open: the text that a paste is collecting, the column
// that vertical moves keep, whether the next draw brings the caret into view, the last layout, and the colouring
// of the two sides with the pass that completes it. reset drops all of it when the editor loses the focus.
type diffEditorState struct {
	paste         pasteBuffer
	changeRow     int
	hasChangeRow  bool
	blockSelected bool
	blockOrigin   filediff.Position
	changeContent uint64
	changeSide    filediff.Side
	// wantX is the pane column that vertical moves keep; hasWantX is set while it is. Every other action clears it.
	wantX    int
	hasWantX bool
	// reveal is set by an action that moved the caret: the next draw brings the caret into view.
	reveal bool
	// width and height are the size of the view when it was last drawn. A change of either brings the caret into view.
	width, height int
	// top is the screen line that the view started at when it was last drawn. gocui scrolls an editable view to its
	// own text area's cursor when the view changes size, so the draw after that goes on from here.
	top       int
	layout    *editLayout
	layoutKey editLayoutKey
	// highlights are the sides' colouring, carried from one content of the text to the next. highlightKey is
	// the file and the appearance they are for, and lexer is the file's language, found when the editor opened on
	// it, so that typing does not change it. passContent is the content the pass was last asked for, and started
	// is set once it has been.
	highlights   [2]*editHighlight
	highlightKey highlightKey
	lexer        *highlight.Lexer
	counts       [2]lineCounts
	passContent  uint64
	started      bool
	hooks        highlightPassHooks
	pass         *highlightPass
}

// highlightKey is what the colouring of the sides is made for.
type highlightKey struct {
	path       string
	appearance fileHighlightAppearance
}

// editLayoutKey is what the layout is made from: the content of the sides, the view's width, the active side and the
// options. A layout is kept while its key is the same, so that a key that does not change the text does not lay the
// file out again.
type editLayoutKey struct {
	content uint64
	width   int
	active  filediff.Side
	path    string
	opts    diffEditorOptions
}

// diffEditorOptions are the settings the editor lays its rows out with, which the gui reads from the config.
type diffEditorOptions struct {
	layout           config.DiffLayout
	ignoreWhitespace bool
	tabWidth         int
	appearance       fileHighlightAppearance
	notes            diffNotes
}

// diffEditorScreen is the size of the view and the options the editor draws with.
type diffEditorScreen struct {
	width, height int
	opts          diffEditorOptions
}

// reset drops what the editor keeps while it is open: the colouring and its pass, the layout and the column of
// vertical moves. The next draw starts them again. The paste is dropped with them.
func (d *diffEditorState) reset() {
	if d.pass != nil {
		d.pass.close()
	}
	d.pass = newHighlightPass(d.hooks)
	d.highlights = [2]*editHighlight{}
	d.highlightKey = highlightKey{}
	d.lexer = nil
	d.counts = [2]lineCounts{}
	d.layout = nil
	d.started = false
	d.hasWantX = false
	d.reveal = false
	d.paste = pasteBuffer{}
	d.hasChangeRow, d.blockSelected = false, false
}

// layoutFor returns the layout of the session's sides for the screen. It is kept while the content, the width, the
// active side and the options stay the same; otherwise it is made again, and the colouring of the sides is brought up
// to the content, with a pass started for it when the content is new.
func (d *diffEditorState) layoutFor(session *filediff.EditSession, screen diffEditorScreen) *editLayout {
	if d.hasChangeRow && (d.changeContent != session.Content() || d.changeSide != session.Active()) {
		d.hasChangeRow, d.blockSelected = false, false
	}
	if session.BothSidesEditable() {
		// Both sides are edited here, so both are always shown as columns, whatever the diff's layout is.
		screen.opts.layout = config.DiffLayoutSideBySide
	}
	key := editLayoutKey{
		content: session.Content(),
		width:   screen.width,
		active:  session.Active(),
		path:    session.Path(),
		opts:    screen.opts,
	}
	if d.layout != nil && d.layoutKey == key {
		return d.layout
	}
	// Stored row numbers belong to the previous layout.
	d.hasChangeRow, d.blockSelected = false, false
	highlights := d.syncHighlights(session, screen.opts.appearance)
	var sides [2]editSide
	for _, side := range []filediff.Side{filediff.SideOld, filediff.SideNew} {
		doc := session.Document(side)
		sides[side] = editSide{
			lines:     doc.Lines,
			virtual:   session.Editable(side) && filediff.LineCount(doc.Lines) > len(doc.Lines),
			highlight: highlights[side],
			counts:    &d.counts[side],
		}
	}
	d.layout = newEditLayout(editLayoutInput{
		sides:      sides,
		blocks:     session.Match(filediff.LineMatcher{IgnoreWhitespace: screen.opts.ignoreWhitespace}),
		layout:     screen.opts.layout,
		width:      screen.width,
		tabWidth:   screen.opts.tabWidth,
		active:     session.Active(),
		notes:      screen.opts.notes,
		appearance: screen.opts.appearance,
	})
	d.layoutKey = key
	return d.layout
}

// syncHighlights brings each side's colouring to the session's content: a side keeps its tokens for the lines
// that did not change (editHighlight.carry). When the content is new, the pass is asked for it: at once when the
// editor has just opened, and after the usual delay otherwise.
func (d *diffEditorState) syncHighlights(session *filediff.EditSession, appearance fileHighlightAppearance) [2]*editHighlight {
	lines := make([][]filediff.Line, 2)
	for _, side := range []filediff.Side{filediff.SideOld, filediff.SideNew} {
		lines[side] = session.Document(side).Lines
	}
	key := highlightKey{path: session.Path(), appearance: appearance}
	if d.highlightKey != key {
		d.highlights = [2]*editHighlight{}
		d.highlightKey = key
		d.lexer = highlight.ForFile(session.Path(), firstLineOf(lines[filediff.SideNew], lines[filediff.SideOld]))
		d.pass.close()
		d.pass, d.started = newHighlightPass(d.hooks), false
	}
	content := session.Content()
	for _, side := range []filediff.Side{filediff.SideOld, filediff.SideNew} {
		h := d.highlights[side]
		if h == nil {
			h = newEditHighlight(d.lexer, lines[side], appearance)
			d.highlights[side] = h
		}
		if h.version != content {
			h.carry(lines[side], content)
		}
	}
	if !d.started || d.passContent != content {
		delay := highlightDelay
		if !d.started {
			delay = 0
		}
		d.started, d.passContent = true, content
		d.pass.changed(highlightSnapshot{lexer: d.lexer, lines: lines}, delay)
	}
	return d.highlights
}

// adoptHighlight takes the tokens of a pass into the colouring of a side, and draws the editor again when it shows
// a line that they are for.
func (gui *Gui) adoptHighlight(side int, b highlight.Batch) {
	d := &gui.diffEditor
	h := d.highlights[side]
	if h == nil {
		return
	}
	h.adopt(b)
	if d.layout == nil || gui.State.ContextMgr.Current().GetKey() != context.DIFF_EDITOR_CONTEXT_KEY {
		return
	}
	first, last := d.layout.rowAt(d.top), d.layout.rowAt(d.top+d.height)
	for r := first; r <= min(last, d.layout.rowCount()-1); r++ {
		if i := lineOfSide(d.layout.row(r), filediff.Side(side)); i >= b.First && i < b.First+len(b.Lines) {
			gui.drawDiffEditor()
			return
		}
	}
}

// setupDiffEditorView makes the diff editor's view take typed keys. Its lines are drawn with their own
// wrapping, so the view does not wrap them.
func (gui *Gui) setupDiffEditorView() {
	view := gui.Views.DiffEditor
	view.Editable = true
	view.BarCaret = true
	view.Editor = gocui.EditorFunc(gui.diffEditorKeypress)
	view.Wrap = false
}

// connectDiffEditor lets the editor's context draw the editor, and makes a bracketed paste's end finish
// the paste. It also starts the colouring's pass, whose hooks run it on the UI thread and in the background.
// It is called once the contexts exist.
func (gui *Gui) connectDiffEditor() {
	ctx := gui.State.Contexts.DiffEditor
	ctx.SetRedraw(gui.drawDiffEditor)
	ctx.SetOnLeave(gui.diffEditor.reset)
	ctx.SetPointer(diffEditorMouse{gui: gui})
	gui.g.OnPasteEnd = func() error {
		if gui.merge != nil && gui.g.CurrentView() == gui.Views.MergeWorkspace {
			return gui.finishMergePaste()
		}
		return gui.finishDiffEditorPaste()
	}
	gui.diffEditor.hooks = gui.passHooks(gui.adoptHighlight)
	gui.diffEditor.pass = newHighlightPass(gui.diffEditor.hooks)
}

// diffEditorSession returns the session the editor types into, when it can type: the file's rows are
// on screen and its active side has an editor. It is nil otherwise, and the keys are not taken.
func (gui *Gui) diffEditorSession() *filediff.EditSession {
	session := gui.State.Contexts.Files.EditSession()
	if session == nil || !session.CanEdit() || session.ActiveEditor() == nil {
		return nil
	}
	return session
}

// diffEditorScreen returns the size of the view and the options the editor is drawn with.
func (gui *Gui) diffEditorScreen() diffEditorScreen {
	view := gui.Views.DiffEditor
	return diffEditorScreen{width: view.InnerWidth(), height: view.InnerHeight(), opts: gui.diffEditorOptions()}
}

// diffEditorOptions returns the options the editor lays out and colours its rows with.
func (gui *Gui) diffEditorOptions() diffEditorOptions {
	tr := gui.c.Tr
	return diffEditorOptions{
		layout:           gui.stateAccessor.GetBuiltinDiffViewState().Layout(),
		ignoreWhitespace: gui.UserConfig().Git.IgnoreWhitespaceInDiffView,
		tabWidth:         gui.diffEditorSession().DisplayTabWidth(),
		appearance: fileHighlightAppearance{
			lightBackground: gui.terminalHasLightBackground(),
			trueColor:       gui.g.TrueColor(),
		},
		notes: diffNotes{noFinalNewline: tr.DiffNoFinalNewlineNote, carriageReturn: tr.DiffCarriageReturnNote},
	}
}

// diffEditorKeypress is the editor of the diff editor's view: it takes every key that types or edits,
// and declines the rest, which keep their global meaning. While a paste is coming in, every key is
// taken, so that the pasted text reaches the paste buffer and no key acts on it.
func (gui *Gui) diffEditorKeypress(v *gocui.View, key gocui.Key) bool {
	session := gui.diffEditorSession()
	if session == nil {
		return false
	}
	if gui.g.IsPasting {
		if text, ok := pasteTextOf(key); ok {
			gui.diffEditor.paste.add(text)
		}
		return true
	}
	op, ok := classifyEditKey(key)
	if !ok {
		// A key the editor does not use does nothing here, when it is one that the global keys would act on.
		return editorSwallows(key)
	}
	gui.runEditKey(session, op, gui.diffEditorScreen())
	gui.drawDiffEditor()
	return true
}

// runEditKey does what a key asks of the active side's editor. Moves change nothing in the text; the
// other keys change it through the session, which counts each change. Every key brings the caret into
// view at the next draw, and every key but a vertical move drops the column that vertical moves keep.
func (gui *Gui) runEditKey(session *filediff.EditSession, key editKey, screen diffEditorScreen) {
	d := &gui.diffEditor
	editor := session.ActiveEditor()
	d.reveal = true
	if key.op != editPreviousChange && key.op != editNextChange && key.op != editBlock && key.op != editTake {
		d.hasChangeRow, d.blockSelected = false, false
	}
	switch key.op {
	case editPreviousChange, editNextChange, editBlock, editTake:
		gui.runDiffEditorChange(session, key.op, screen)
		return
	case editUp:
		d.moveScreenLines(session, screen, -1, key.extend)
		return
	case editDown:
		d.moveScreenLines(session, screen, 1, key.extend)
		return
	case editPageUp:
		d.moveScreenLines(session, screen, -max(screen.height, 1), key.extend)
		return
	case editPageDown:
		d.moveScreenLines(session, screen, max(screen.height, 1), key.extend)
		return
	default:
		// The other keys are below.
	}
	d.hasWantX = false
	switch key.op {
	case editLeft:
		editor.MoveLeft(key.extend)
	case editRight:
		editor.MoveRight(key.extend)
	case editWordLeft:
		editor.MoveWordLeft(key.extend)
	case editWordRight:
		editor.MoveWordRight(key.extend)
	case editLineStart:
		editor.MoveLineStart(key.extend)
	case editLineEnd:
		editor.MoveLineEnd(key.extend)
	case editDocumentStart:
		editor.MoveDocumentStart(key.extend)
	case editDocumentEnd:
		editor.MoveDocumentEnd(key.extend)
	case editSelectAll:
		editor.SelectAll()
	case editType:
		session.Edit(func(e *filediff.TextEditor) bool { return e.Type(key.text) })
	case editNewLine:
		session.Edit((*filediff.TextEditor).NewLine)
	case editIndent:
		session.Edit((*filediff.TextEditor).Indent)
	case editUnindent:
		session.Edit((*filediff.TextEditor).Unindent)
	case editBackspace:
		session.Edit((*filediff.TextEditor).Backspace)
	case editDelete:
		session.Edit((*filediff.TextEditor).Delete)
	case editBackspaceWord:
		session.Edit((*filediff.TextEditor).DeleteWordLeft)
	case editDeleteWord:
		session.Edit((*filediff.TextEditor).DeleteWordRight)
	case editCopy:
		gui.copyEditorSelection(editor)
	case editCut:
		if gui.copyEditorSelection(editor) {
			session.Edit((*filediff.TextEditor).Cut)
		}
	case editPaste:
		gui.pasteFromClipboard(session)
	case editUndo:
		// The editor's own undo puts back the cursor and selection of the step, which the session's
		// undo for the focused diff does not (it resyncs the cursor to the rows).
		session.Edit((*filediff.TextEditor).Undo)
	case editRedo:
		session.Edit((*filediff.TextEditor).Redo)
	default:
		// The vertical moves are made above, and editNone is no key.
	}
}

// moveScreenLines moves the caret by count screen lines, so that a wrapped line is walked one screen line at a
// time. The column is the one the caret was in when the run of vertical moves began, and is kept from move to move.
func (d *diffEditorState) moveScreenLines(session *filediff.EditSession, screen diffEditorScreen, count int, extend bool) {
	layout := d.layoutFor(session, screen)
	editor := session.ActiveEditor()
	if !d.hasWantX {
		_, x, ok := layout.caretAt(editor.Caret().Cursor)
		if !ok {
			return
		}
		d.wantX, d.hasWantX = x, true
	}
	if p, ok := layout.moveScreen(editor.Caret().Cursor, d.wantX, count); ok {
		editor.MoveTo(p, extend)
	}
}

// copyEditorSelection copies the selected text to the clipboard. It reports whether there was a
// selection to copy, and a failure is shown as an error. Without a selection nothing is copied.
func (gui *Gui) copyEditorSelection(editor *filediff.TextEditor) bool {
	text := editor.SelectedText()
	if text == "" {
		return false
	}
	if err := gui.os.CopyToClipboard(text); err != nil {
		gui.c.ErrorToast(err.Error())
		return false
	}
	return true
}

// pasteFromClipboard makes the clipboard's text one change of the active side.
func (gui *Gui) pasteFromClipboard(session *filediff.EditSession) {
	text, err := gui.os.PasteFromClipboard()
	if err != nil {
		gui.c.ErrorToast(err.Error())
		return
	}
	session.Edit(func(e *filediff.TextEditor) bool { return e.Paste(text) })
}

// finishDiffEditorPaste makes the text that a bracketed paste collected one change of the active side,
// and draws the editor once for it. A paste that changed nothing, or came while the editor was not
// typing, is dropped.
func (gui *Gui) finishDiffEditorPaste() error {
	text := gui.diffEditor.paste.take()
	session := gui.diffEditorSession()
	if text == "" || session == nil {
		return nil
	}
	gui.diffEditor.reveal = true
	session.Edit(func(e *filediff.TextEditor) bool { return e.Paste(text) })
	gui.drawDiffEditor()
	return nil
}

// drawDiffEditor draws the editor's view from the session. The view keeps where it is scrolled to, except
// when an action moved the caret, or the view changed size, or the editor has just opened: then the caret
// is brought into view, and at the open the caret's row is the one the diff had selected. Only the screen
// lines the view shows are drawn. The terminal cursor is put on the caret when the caret is among those
// lines, and hidden otherwise.
func (gui *Gui) drawDiffEditor() {
	session := gui.diffEditorSession()
	view := gui.Views.DiffEditor
	if session == nil || view == nil {
		return
	}
	d := &gui.diffEditor
	screen := gui.diffEditorScreen()
	top := view.OriginY()
	if screen.width != d.width || screen.height != d.height {
		top = d.top
		d.reveal = true
		d.width, d.height = screen.width, screen.height
	}
	layout := d.layoutFor(session, screen)
	caret := session.ActiveEditor().Caret()
	line, x, placed := layout.caretAt(caret.Cursor)
	if d.hasChangeRow && d.changeRow >= 0 && d.changeRow < layout.rowCount() && lineOfSide(layout.row(d.changeRow), session.Active()) < 0 {
		line = layout.starts[d.changeRow]
		x = layout.geometry[session.Active()].x + layout.geometry[session.Active()].prefix
		placed = true
	}

	height := screen.height
	openRow, opening := gui.State.Contexts.DiffEditor.TakeOpenRow()
	switch {
	case placed && opening:
		// The caret starts on the row that the diff had selected, so that the text stays where it was read.
		top = max(line-openRow, 0)
	case placed && d.reveal:
		top = scrollToShow(top, height, line, layout.height())
	}
	d.reveal = false
	top = clampTop(top, height, layout.height())
	d.top = top
	count := min(height, layout.height()-top)
	layout.showBlock = false
	if d.blockSelected {
		for _, block := range layout.blocks {
			first, last := editorChangeRows(layout, block)
			if first >= 0 && d.changeRow >= first && d.changeRow <= last {
				layout.blockFirst, layout.blockLast, layout.showBlock = first, last, true
				break
			}
		}
	}
	lines := layout.frame(top, count, caret)

	header := gui.State.Contexts.DiffEditor.Header(session)
	view.Title = header.Title
	view.Subtitle = header.Subtitle
	view.HeaderPath = header.HeaderPath
	view.Tabs = header.Tabs
	view.TabIndex = header.TabIndex

	view.SetOrigin(view.OriginX(), top)
	view.OverwriteOnlyLines(layout.height(), top, strings.Join(lines, "\n"))
	session.ShowEdited()
	// A cursor outside the view is hidden by gocui, which is what a caret scrolled out of view needs.
	if placed && line >= top && line < top+height {
		view.SetCursor(x, line-top)
	} else {
		view.SetCursor(-1, -1)
	}
}

// rerenderDiffEditorOnResize draws the editor again when its view has changed size while it has the focus, which
// brings the caret into view (see drawDiffEditor). Nothing is drawn when the size is the same.
func (gui *Gui) rerenderDiffEditorOnResize() {
	if gui.State.ContextMgr.CurrentStatic().GetKey() != context.DIFF_EDITOR_CONTEXT_KEY {
		return
	}
	view := gui.Views.DiffEditor
	if view.InnerWidth() == gui.diffEditor.width && view.InnerHeight() == gui.diffEditor.height {
		return
	}
	gui.drawDiffEditor()
}

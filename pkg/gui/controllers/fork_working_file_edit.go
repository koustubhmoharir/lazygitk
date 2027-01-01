package controllers

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: editing a working file in the built-in view. The comparison's session (filediff.EditSession)
// lives in the Files context and is changed on the UI thread only. The keys change the active side
// in memory, as undoable edits, and Ctrl+S writes the side with the save checks of git_commands.
// Leaving the focused view with unsaved sides asks first (workingFileLeave).

// workingFileEditor is the editing of the working file that the built-in view shows. It is made
// for each use, since it holds nothing but the controller common.
type workingFileEditor struct {
	c *ControllerCommon
}

func newWorkingFileEditor(c *ControllerCommon) workingFileEditor {
	return workingFileEditor{c: c}
}

func (e workingFileEditor) files() *context.WorkingTreeContext {
	return e.c.Contexts().Files
}

// session returns the editing of the file the built-in view shows, or nil when there is none.
func (e workingFileEditor) session() *filediff.EditSession {
	return e.files().EditSession()
}

// showsWorkingFileIn reports whether the pane shows a working file's comparison, and so whether the
// editing keys act on it. It is the one question the editing asks of a pane. The Files selection
// says nothing about what a pane shows: a commit's diff can be in the pane while a working file is
// selected in Files.
func showsWorkingFileIn(c *ControllerCommon, pane types.DiffPaneContext) bool {
	// Fork: the diff editor shows a working file's comparison while it is open, with its edits.
	if pane == types.DiffPaneContext(c.Contexts().DiffEditor) {
		return c.Contexts().Files.EditSession() != nil
	}
	main, ok := pane.(*context.MainContext)
	return ok && main == c.Contexts().Normal && main.ShowsWorkingFileComparison() && c.Contexts().Files.EditSession() != nil
}

// shownIn returns the session when the pane shows a working file's comparison, and nil otherwise.
func (e workingFileEditor) shownIn(pane types.DiffPaneContext) *filediff.EditSession {
	if session := e.session(); session != nil && showsWorkingFileIn(e.c, pane) {
		return session
	}
	return nil
}

// editableIn returns the session when the keys may act on the rows on screen: the pane shows the file,
// its sides are loaded, and the rows were drawn from the edits the session holds.
func (e workingFileEditor) editableIn(pane types.DiffPaneContext) *filediff.EditSession {
	if session := e.shownIn(pane); session != nil && session.CanEdit() && session.RowsAreCurrent() {
		return session
	}
	return nil
}

// unavailableIn reports whether the pane shows the working file as Git's diff, which has no rows
// that can be edited. The keys say so as their reason.
func (e workingFileEditor) unavailableIn(pane types.DiffPaneContext) bool {
	session := e.shownIn(pane)
	return session != nil && session.Unavailable()
}

func (e workingFileEditor) takeLines(pane types.DiffPaneContext, first int, last int) error {
	session := e.editableIn(pane)
	if session == nil {
		return nil
	}
	selectedOld, selectedNew := selectedDiffSides(e.c.Helpers().DiffLine.DiffLinesInBufferRange(pane.GetView(), first, last))
	main, ok := pane.(*context.MainContext)
	paired := ok && main.Review != nil && main.Review.Split
	if !session.TakeRows(selectedOld, selectedNew, paired) {
		return nil
	}
	// The reveal is installed before the redraw, which takes its place: the redraw's paint places the
	// selection on the row the action left (see RevealSelectionAfterAction).
	e.c.Helpers().DiffLine.RevealSelectionAfterAction(pane, pane, first, 0, nil)
	e.redrawBlocking()
	return nil
}

// selectedDiffSides returns the old and new lines that the selected diff rows are of, which the
// take works on: a deleted row is an old line, and an added row a new one.
func selectedDiffSides(infos []types.DiffLineInfo) (selectedOld map[int]bool, selectedNew map[int]bool) {
	selectedOld, selectedNew = map[int]bool{}, map[int]bool{}
	for _, info := range infos {
		switch info.Type {
		case types.DiffLineDeleted:
			selectedOld[info.OldLine-1] = true
		case types.DiffLineAdded:
			selectedNew[info.NewLine-1] = true
		case types.DiffLineFileHeader, types.DiffLineHunkHeader, types.DiffLineContext, types.DiffLineOther:
			// Headers and unchanged rows are not lines that a take can change.
		}
	}
	return selectedOld, selectedNew
}

func (e workingFileEditor) undo(pane types.DiffPaneContext) error {
	return e.step(pane, func(session *filediff.EditSession) bool {
		_, ok := session.Undo()
		return ok
	})
}

func (e workingFileEditor) redo(pane types.DiffPaneContext) error {
	return e.step(pane, func(session *filediff.EditSession) bool {
		_, ok := session.Redo()
		return ok
	})
}

func (e workingFileEditor) step(pane types.DiffPaneContext, change func(*filediff.EditSession) bool) error {
	session := e.shownIn(pane)
	if session == nil {
		return gocui.ErrKeybindingNotHandled
	}
	if change(session) {
		e.redrawBlocking()
	}
	return nil
}

func (e workingFileEditor) switchSide(pane types.DiffPaneContext) error {
	session := e.shownIn(pane)
	if session == nil {
		return gocui.ErrKeybindingNotHandled
	}
	session.SwitchActiveToMatch()
	e.redrawBlocking()
	return nil
}

func (e workingFileEditor) save(pane types.DiffPaneContext) error {
	session := e.shownIn(pane)
	if session == nil {
		return gocui.ErrKeybindingNotHandled
	}
	if e.editableIn(pane) == nil || !session.Modified(session.Active()) {
		return nil
	}
	e.saveSide(session, session.Active(), e.redrawBlocking, func() {})
	return nil
}

// saveSide writes a side, and then calls done. When the side changed elsewhere, it asks what to do
// (see askSideChanged); when the write fails, it shows the error and calls keep, with the edits kept.
// A side with no file is asked for one (see saveSideAs).
func (e workingFileEditor) saveSide(session *filediff.EditSession, side filediff.Side, done func(), keep func()) {
	if session.OfFiles() && session.FilePath(side) == "" {
		e.saveSideAs(session, side, "", done, keep)
		return
	}
	e.afterWrite(session, side, e.writeSide(session, side, false), done, keep)
}

// writeSide writes a side to the index or to the working file, with the save checks unless overwrite
// is set, and records the state it was written in on the session.
func (e workingFileEditor) writeSide(session *filediff.EditSession, side filediff.Side, overwrite bool) error {
	doc := session.Document(side)
	content := git_commands.SideContent{Exists: doc.Exists, Text: doc.Content()}
	// A file of a comparison of two needs no repository, and no panel lists it.
	if session.OfFiles() {
		save := git_commands.SaveDiskFile
		comparingDirectories := e.c.Contexts().Status.ComparingDirectories()
		if comparingDirectories {
			// An entry of a compared directory is never written through a link.
			if err := checkDirEntryWritable(e.c, side); err != nil {
				return err
			}
			save = git_commands.SaveDiskFileInPlace
		}
		state, err := save(session.FilePath(side), content, session.DiskState(side), session.CreationMode(side), overwrite)
		if err != nil {
			return err
		}
		session.Saved(side, git_commands.TreeEntry{}, state)
		if comparingDirectories {
			dirEntrySaved(e.c)
		}
		return nil
	}
	git := e.c.Git().WorkingTree
	if session.IsIndexSide(side) {
		entry, err := git.SaveIndexSide(session.Path(), content, session.IndexState(), session.CreationMode(side), overwrite)
		if err != nil {
			return err
		}
		session.Saved(side, entry, git_commands.SideContent{})
	} else {
		state, err := git.SaveWorkingFileSide(session.Path(), content, session.WorkingState(), session.CreationMode(side), overwrite)
		if err != nil {
			return err
		}
		session.Saved(side, git_commands.TreeEntry{}, state)
	}
	e.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES}})
	return nil
}

// afterWrite continues after a write: done when it worked, the question about a side that changed
// elsewhere when it did, and otherwise the error is shown and keep is called.
func (e workingFileEditor) afterWrite(session *filediff.EditSession, side filediff.Side, err error, done func(), keep func()) {
	switch {
	case err == nil:
		done()
	case errors.Is(err, git_commands.ErrSideChanged):
		e.askSideChanged(session, side, done, keep)
	default:
		e.c.ErrorToast(err.Error())
		keep()
	}
}

// askSideChanged asks what to do when saving would overwrite a change made to the side elsewhere:
// overwrite it, reload the side and lose the edits, or cancel and keep editing.
func (e workingFileEditor) askSideChanged(session *filediff.EditSession, side filediff.Side, done func(), keep func()) {
	tr := e.c.Tr
	err := e.c.Menu(types.CreateMenuOptions{
		Title:  tr.WorkingChangedTitle,
		Prompt: fmt.Sprintf(tr.WorkingChangedPrompt, e.sentenceSideName(session, side)),
		Items: []*types.MenuItem{
			{Label: tr.WorkingChangedOverwrite, OnPress: func() error {
				e.afterWrite(session, side, e.writeSide(session, side, true), done, keep)
				return nil
			}},
			{Label: tr.WorkingChangedReload, OnPress: func() error {
				session.Reload(side)
				// The side is read again, as the file is on disk now, by the render that the Files panel makes.
				if session.OfFiles() {
					drawFileComparison(e.c, session, nil, nil, nil)
				} else {
					e.c.Contexts().Files.HandleRenderToMain()
				}
				done()
				return nil
			}},
			{Label: tr.WorkingChangedCancel, OnPress: func() error {
				keep()
				return nil
			}},
		},
		OnCancel: func() error {
			keep()
			return nil
		},
	})
	if err != nil {
		e.c.Log.Error(err)
	}
}

// redraw draws the shown working file again from the session, with its edits. done, when set, is
// called once its rows are on screen, and place, when set, is where the view is put back to.
func (e workingFileEditor) redraw(done func(), place *viewPlace) {
	e.redrawThen(done, place, nil)
}

// redrawThen is redraw, with afterPaint, when set, called with the main view once its rows are on screen.
func (e workingFileEditor) redrawThen(done func(), place *viewPlace, afterPaint func(view *gocui.View)) {
	// Fork: while the diff editor is open, it draws its own lines from the session.
	if e.c.Context().Current().GetKey() == context.DIFF_EDITOR_CONTEXT_KEY {
		e.c.Contexts().DiffEditor.Redraw()
		if done != nil {
			done()
		}
		return
	}
	session := e.session()
	if session == nil {
		if done != nil {
			done()
		}
		return
	}
	if session.OfFiles() {
		drawFileComparison(e.c, session, done, place, afterPaint)
		return
	}
	if ctx := e.c.Contexts().CommitFiles; ctx.Comparison != nil && ctx.GetSelectedFile() != nil && ctx.GetSelectedFile().Path == session.Path() {
		file := ctx.GetSelectedFile()
		drawWorkingFileThen(e.c, session, &models.File{Path: file.Path, PreviousPath: file.PreviousPath}, file.Names(), done, place, afterPaint)
		return
	}
	if node := e.files().GetSelected(); node != nil && node.File != nil && node.File.Path == session.Path() {
		drawWorkingFileThen(e.c, session, node.File, pathsForDiffOf(e.c, node), done, place, afterPaint)
		return
	}
	drawWorkingFileThen(e.c, session, &models.File{Path: session.Path()}, []string{session.Path()}, done, place, afterPaint)
}

// redrawBlocking redraws the file after a key changed its rows, and withholds the input until the new
// rows are on screen, so that no key acts on the rows that are being replaced.
func (e workingFileEditor) redrawBlocking() {
	e.c.GocuiGui().BeginBlockingEvents()
	e.redraw(e.c.GocuiGui().EndBlockingEvents, nil)
}

// sideName names a side of the comparison, as the view's labels do.
func (e workingFileEditor) sideName(session *filediff.EditSession, side filediff.Side) string {
	tr := e.c.Tr
	switch {
	case session.OfFiles():
		return fileSideName(tr, session, side)
	case session.IsIndexSide(side):
		return tr.WorkingSideStaged
	case session.IsWorkingSide(side):
		return tr.WorkingSideWorking
	}
	return tr.WorkingSideCommitted
}

// editedSideName names a side in the middle of a sentence: "the working file", "the staged version",
// or the file's name as fileSideName gives it for a comparison of files.
func (e workingFileEditor) editedSideName(session *filediff.EditSession, side filediff.Side) string {
	tr := e.c.Tr
	switch {
	case session.OfFiles():
		return fileSideName(tr, session, side)
	case session.IsIndexSide(side):
		return tr.WorkingSideStagedVersion
	}
	return tr.WorkingSideWorkingFile
}

// sentenceSideName is editedSideName at the start of a sentence, where the side's name is capitalised.
// A file's name is kept as it is.
func (e workingFileEditor) sentenceSideName(session *filediff.EditSession, side filediff.Side) string {
	name := e.editedSideName(session, side)
	if session.OfFiles() {
		return name
	}
	first, size := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(first)) + name[size:]
}

// unsavedSides returns the sides with unsaved edits, the active side first.
func (e workingFileEditor) unsavedSides(session *filediff.EditSession) []filediff.Side {
	var sides []filediff.Side
	for _, side := range []filediff.Side{session.Active(), 1 - session.Active()} {
		if session.Modified(side) {
			sides = append(sides, side)
		}
	}
	return sides
}

// subtitle returns the view's subtitle with the editing's notes: the side that is edited in Staged
// and Working, the sides with unsaved edits, and what saving them will do to the file.
func (e workingFileEditor) subtitle(session *filediff.EditSession, base string) string {
	tr := e.c.Tr
	note := base
	if session.BothSidesEditable() {
		note = joinSubtitles(note, fmt.Sprintf(tr.WorkingEditingSide, e.sideName(session, session.Active())))
	}
	sides := e.unsavedSides(session)
	unsaved := make([]string, 0, len(sides))
	for _, side := range sides {
		unsaved = append(unsaved, e.sideName(session, side))
		if !session.Document(side).Exists {
			note = joinSubtitles(note, e.removalNote(session, side))
		}
	}
	if len(unsaved) > 0 {
		note = joinSubtitles(note, fmt.Sprintf(tr.WorkingUnsavedSides, strings.Join(unsaved, ", ")))
	}
	return note
}

// removalNote says what saving a side that has no file will do: remove the file from the index, or
// delete it from disk.
func (e workingFileEditor) removalNote(session *filediff.EditSession, side filediff.Side) string {
	if session.IsIndexSide(side) {
		return e.c.Tr.WorkingSaveRemovesFromIndex
	}
	return e.c.Tr.WorkingSaveDeletesFile
}

// joinSubtitles appends a note to a subtitle, after a comma.
func joinSubtitles(base string, note string) string {
	if base == "" {
		return note
	}
	return base + ", " + note
}

// answer is what the user chose for a side with unsaved edits.
type answer int

const (
	answerSave answer = iota
	answerDiscard
)

// answerUnsaved asks, for each side with unsaved edits, whether to save it, discard it or keep
// editing, the active side first. Nothing is done until every side is answered: then the answers
// are carried out in order, and done is called once they all went through. Cancel, or Escape, in
// any of the questions calls keep and does nothing else.
func (e workingFileEditor) answerUnsaved(session *filediff.EditSession, done func(), keep func()) {
	tr := e.c.Tr
	sides := e.unsavedSides(session)
	answers := make([]answer, len(sides))
	var ask func(i int)
	ask = func(i int) {
		if i == len(sides) {
			e.carryOut(session, sides, answers, done, keep)
			return
		}
		err := e.c.Menu(types.CreateMenuOptions{
			Title:  tr.WorkingUnsavedTitle,
			Prompt: fmt.Sprintf(tr.WorkingUnsavedPrompt, e.editedSideName(session, sides[i])),
			Items: []*types.MenuItem{
				{Label: tr.WorkingUnsavedSave, OnPress: func() error {
					answers[i] = answerSave
					ask(i + 1)
					return nil
				}},
				{Label: tr.WorkingUnsavedDiscard, OnPress: func() error {
					answers[i] = answerDiscard
					ask(i + 1)
					return nil
				}},
				{Label: tr.WorkingUnsavedCancel, OnPress: func() error {
					keep()
					return nil
				}},
			},
			OnCancel: func() error {
				keep()
				return nil
			},
		})
		if err != nil {
			e.c.Log.Error(err)
		}
	}
	ask(0)
}

// carryOut does the answers to the leave question: every side answered with a save is saved first,
// and only then are the sides answered with a discard reverted. So a save that fails or is refused
// leaves every side it has not saved yet with its edits, and keep is called so that the editing
// goes on.
func (e workingFileEditor) carryOut(session *filediff.EditSession, sides []filediff.Side, answers []answer, done func(), keep func()) {
	var save func(i int)
	save = func(i int) {
		if i == len(sides) {
			for j, side := range sides {
				if answers[j] == answerDiscard {
					session.Reload(side)
				}
			}
			done()
			return
		}
		if answers[i] != answerSave {
			save(i + 1)
			return
		}
		e.saveSide(session, sides[i], func() { save(i + 1) }, keep)
	}
	save(0)
}

// restoreFocus puts the focus back on the view it was left from. A main view (the focused diff or the
// diff editor) is put back with Files beneath it, as it was when the view was entered. A side panel the
// focus moved to has replaced the stack, so Files is pushed first. When the view has the focus already,
// nothing is pushed: pushing Files would lose its focus and ask about its edits a second time.
func (e workingFileEditor) restoreFocus(focus types.Context) {
	if e.c.Context().Current().GetKey() == focus.GetKey() {
		return
	}
	if focus.GetKey() != e.c.Contexts().Files.GetKey() {
		if session := e.session(); session != nil && session.OfFiles() {
			e.c.Context().Push(e.c.Contexts().Status.ComparisonPane(), types.OnFocusOpts{})
		} else if e.c.Contexts().CommitFiles.Comparison != nil {
			e.c.Context().Push(e.c.Contexts().CommitFiles, types.OnFocusOpts{})
		} else {
			e.c.Context().Push(e.c.Contexts().Files, types.OnFocusOpts{})
		}
	}
	e.c.Context().Push(focus, types.OnFocusOpts{})
}

// workingFileLeave asks before the unsaved edits of a working file are left, which the Files
// context calls before the file or its comparison changes, and the main view calls
// when its focus has moved. One question is open at a time: a leave that comes while it is open
// waits for its answer. Cancel drops the waiting leaves and puts the view back as it was.
type workingFileLeave struct {
	c       *ControllerCommon
	asking  bool
	waiting []func()
	// restoring is set while a Cancel puts the focus and the file back: the renders that the focus
	// moves cause must not ask again.
	restoring bool
}

func newWorkingFileLeave(c *ControllerCommon) *workingFileLeave {
	return &workingFileLeave{c: c}
}

// leaveSnapshot is what a Cancel puts back: the file that the view showed, the view that had the focus
// (the focused diff or the diff editor, or a side panel), and, for the focused diff, the place it had.
type leaveSnapshot struct {
	path  string
	focus types.Context
	place *viewPlace
}

// guard runs then once the unsaved edits of the working file are dealt with, and at once when there
// are none. It is the Files context's leave guard. focus is the view being left, or nil for the focused
// view, which is the one that Cancel gives the focus back to.
func (l *workingFileLeave) guard(focus types.Context, then func()) {
	session := l.c.Contexts().Files.EditSession()
	if session == nil || !session.AnyModified() || l.restoring {
		then()
		return
	}
	if l.asking {
		l.waiting = append(l.waiting, then)
		return
	}
	if focus == nil {
		focus = l.viewLeft()
	}
	l.asking = true
	snap := l.snapshot(session, focus)
	newWorkingFileEditor(l.c).answerUnsaved(session, func() { l.leave(then) }, func() { l.cancel(snap) })
}

// viewLeft is the view of the working file that the focus leaves when no view is named. A leave that the
// Files panel asks about comes after the panel has taken the focus, so the view is the main view that shows
// the file: the diff editor when it is the static view, and otherwise the focused diff.
func (l *workingFileLeave) viewLeft() types.Context {
	current := l.c.Context().Current()
	// The list of a directory comparison is to it what Files is to a working file.
	if current.GetKey() != l.c.Contexts().Files.GetKey() && current.GetKey() != context.DIR_DIFF_CONTEXT_KEY {
		return current
	}
	if l.c.Context().CurrentStatic().GetKey() == context.DIFF_EDITOR_CONTEXT_KEY {
		return l.c.Contexts().DiffEditor
	}
	return l.c.Contexts().Normal
}

// snapshot records the file, the view that is left, and, for the focused diff, the place of its view, as
// a Cancel will put them back.
func (l *workingFileLeave) snapshot(session *filediff.EditSession, focus types.Context) leaveSnapshot {
	snap := leaveSnapshot{path: session.Path(), focus: focus}
	if focus.GetKey() == l.c.Contexts().Normal.GetKey() {
		view := l.c.Contexts().Normal.GetView()
		snap.place = &viewPlace{origin: view.OriginY(), cursor: view.CursorY()}
	}
	return snap
}

// leave runs once every side is saved or discarded: the leave that asked goes on, then the ones that
// waited. Then the panel that has the focus draws its own selection, as it would on entering, since
// the focus may have moved on while the question was open: the working file is drawn again only when
// the main view has the focus.
func (l *workingFileLeave) leave(then func()) {
	l.asking = false
	waiting := l.waiting
	l.waiting = nil
	then()
	for _, next := range waiting {
		next()
	}
	l.drawFocusedPanel()
}

// drawFocusedPanel draws what the focused panel shows, by giving it the focus again. When the main
// view has the focus, the file is rendered by the view that is current, which may no longer be
// the built-in view.
func (l *workingFileLeave) drawFocusedPanel() {
	current := l.c.Context().Current()
	if current.GetKey() == l.c.Contexts().Normal.GetKey() {
		l.c.Context().CurrentSide().HandleRenderToMain()
		return
	}
	current.HandleFocus(types.OnFocusOpts{})
}

// cancel keeps the editing as it was: the file is selected again by its path, the focus is back on
// the main view with Files beneath it, and the view shows the edits where they were. The leaves that
// waited are dropped.
func (l *workingFileLeave) cancel(snap leaveSnapshot) {
	l.asking = false
	l.waiting = nil
	l.restoring = true
	l.reselect(snap.path)
	newWorkingFileEditor(l.c).restoreFocus(snap.focus)
	l.restoring = false
	newWorkingFileEditor(l.c).redraw(nil, snap.place)
}

// reselect selects the file at path in Files, when it is still listed. A file that is no longer
// listed is drawn from the session, which keeps its edits.
func (l *workingFileLeave) reselect(path string) {
	if l.c.Contexts().Status.ComparingDirectories() {
		reselectComparedEntry(l.c)
		return
	}
	// Two files are not in the list.
	if l.c.Contexts().Status.Comparing() {
		return
	}
	if ctx := l.c.Contexts().CommitFiles; ctx.Comparison != nil {
		ctx.SelectPath(path, l.c.UserConfig().Gui.ShowRootItemInFileTree)
		return
	}
	files := l.c.Contexts().Files
	if node := files.GetSelected(); node != nil && node.File != nil && node.File.Path == path {
		return
	}
	// The tree is keyed by the path as it is shown, with the root item above it when that is shown.
	internal := filetree.InternalTreePathForFilePath(path, l.c.UserConfig().Gui.ShowRootItemInFileTree)
	if index, ok := files.GetIndexForPath(internal); ok {
		files.SetSelectedLineIdx(index)
	}
}

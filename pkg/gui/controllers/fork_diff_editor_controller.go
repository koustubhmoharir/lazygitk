package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the keys and the mouse of the diff editor's view that are commands of the view: Escape goes back to the
// focused diff, Ctrl+S saves the side being edited, and F6 switches it in Staged and Working. The other keys type,
// and are taken by the view's editor (see gui/fork_diff_editor_keys.go). Undo and redo are the editor's own keys, so
// that each is handled in one place. Leaving the editor for anything but the focused diff asks about unsaved edits,
// as leaving the focused diff does (see workingFileLeave).

// DiffEditorController holds the view's commands. The editing itself is the working-file editor's, which
// acts on the editor's pane as it does on the focused diff's.
type DiffEditorController struct {
	baseController
	c       *ControllerCommon
	context *context.DiffEditorContext
}

var _ types.IController = &DiffEditorController{}

func NewDiffEditorController(c *ControllerCommon, ctx *context.DiffEditorContext) *DiffEditorController {
	ctx.SetHeader(func(session *filediff.EditSession) types.DiffEditorHeader {
		return diffEditorHeaderOf(c, session)
	})
	return &DiffEditorController{baseController: baseController{}, c: c, context: ctx}
}

// diffEditorHeaderOf returns the title, the subtitle and the tabs that the focused diff shows for the session's
// comparison, with the editing's notes in the subtitle.
func diffEditorHeaderOf(c *ControllerCommon, session *filediff.EditSession) types.DiffEditorHeader {
	base := builtinDiffOptions(c).Subtitle
	if session.OfFiles() {
		return types.DiffEditorHeader{
			Title:    fileComparisonTitle(c.Tr, session),
			Subtitle: newWorkingFileEditor(c).subtitle(session, base),
		}
	}
	title := comparisonLabel(c.Tr, session.Comparison())
	if r := c.Contexts().CommitFiles.Comparison; r != nil {
		title = r.Label()
		if session.AnyModified() {
			title += "*"
		}
	}
	return types.DiffEditorHeader{
		Title:      title,
		Subtitle:   newWorkingFileEditor(c).subtitle(session, base),
		Tabs:       workingDiffHeader(c, session),
		HeaderPath: session.TitlePath(),
		TabIndex:   int(session.Comparison()),
	}
}

func (self *DiffEditorController) Context() types.Context {
	return self.context
}

func (self *DiffEditorController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	tr := self.c.Tr
	return []*types.Binding{
		{
			Keys:            opts.GetKeys(opts.Config.Universal.Return),
			CommandID:       "diff.editor.back",
			Verb:            "return-to-diff",
			Handler:         self.back,
			Description:     tr.BackToDiff,
			DisplayOnScreen: true,
		},
		{
			Keys:            []gocui.Key{gocui.NewKeyStrMod("s", gocui.ModCtrl)},
			CommandID:       "diff.editor.save",
			Verb:            "save-side",
			Handler:         self.save,
			Description:     tr.SaveWorkingSide,
			DisplayOnScreen: true,
		},
		{
			Keys:        []gocui.Key{gocui.NewKeyName(gocui.KeyF6)},
			CommandID:   "diff.editor.switch-side",
			Verb:        "switch-side",
			Handler:     self.switchSide,
			Description: tr.SwitchWorkingSide,
			GetDisabledReason: func() *types.DisabledReason {
				if session := self.c.Contexts().Files.EditSession(); session != nil && !session.CanSwitchSides() {
					return &types.DisabledReason{Text: "Other side is read-only. Press Esc, then F6 to inspect it"}
				}
				return nil
			},
		},
	}
}

// GetMouseKeybindings are the mouse's gestures in the editor: a click places the caret, a double click selects
// the word under it, Shift+click and a drag extend the selection, and the wheel scrolls without moving the caret.
func (self *DiffEditorController) GetMouseKeybindings(opts types.KeybindingsOpts) []*gocui.ViewMouseBinding {
	viewName := self.context.GetViewName()
	wheel := func(sign int) func(gocui.ViewMouseBindingOpts) error {
		return func(gocui.ViewMouseBindingOpts) error {
			if pointer := self.context.Pointer(); pointer != nil {
				return pointer.Scroll(sign * self.c.UserConfig().Gui.ScrollHeight)
			}
			return nil
		}
	}
	return []*gocui.ViewMouseBinding{
		{
			ViewName: viewName,
			Key:      gocui.MouseLeft,
			Handler: func(mouse gocui.ViewMouseBindingOpts) error {
				pointer := self.context.Pointer()
				if pointer == nil {
					return nil
				}
				if mouse.IsDoubleClick {
					return pointer.DoubleClick(mouse.Y, mouse.X)
				}
				return pointer.Press(mouse.Y, mouse.X, false)
			},
		},
		{
			ViewName: viewName,
			Key:      gocui.MouseLeft,
			Modifier: gocui.ModShift,
			Handler: func(mouse gocui.ViewMouseBindingOpts) error {
				if pointer := self.context.Pointer(); pointer != nil {
					return pointer.Press(mouse.Y, mouse.X, true)
				}
				return nil
			},
		},
		{
			// A drag extends the selection from the place the click put the caret.
			ViewName: viewName,
			Key:      gocui.MouseLeft,
			Modifier: gocui.ModMotion,
			Handler: func(mouse gocui.ViewMouseBindingOpts) error {
				if pointer := self.context.Pointer(); pointer != nil {
					return pointer.Press(mouse.Y, mouse.X, true)
				}
				return nil
			},
		},
		{ViewName: viewName, Key: gocui.MouseWheelUp, Handler: wheel(-1)},
		{ViewName: viewName, Key: gocui.MouseWheelDown, Handler: wheel(1)},
	}
}

// GetOnFocusLost drops what the editor keeps while it is open, and asks about unsaved edits when the focus goes
// anywhere but the focused diff of the same file. The question is asked on the UI thread, once the focus has moved,
// and Cancel gives the focus back to the editor. The move to the focused diff never asks.
func (self *DiffEditorController) GetOnFocusLost() func(types.OnFocusLostOpts) {
	return func(opts types.OnFocusLostOpts) {
		self.context.Left()
		forgetCommitViewReturn(self.c, self.c.Contexts().Normal, opts.NewContextKey)
		// See leavesEditedFile.
		if opts.NewContextKey == self.c.Contexts().Normal.GetKey() || !leavesEditedFile(self.c, opts.NewContextKey) {
			return
		}
		self.c.OnUIThread(func() error {
			self.c.Contexts().Files.GuardLeavingFrom(self.context, func() {})
			return nil
		})
	}
}

// back returns to the focused diff, which is drawn again, since the edits are not in what it drew when the editor
// opened. Its selection goes to the row that shows the caret's line, at the screen row the caret is on, so that the
// text stays where it was read. Only one main view is on the focus stack, so pushing the diff replaces the editor,
// and Files stays beneath it as it was.
func (self *DiffEditorController) back() error {
	session := self.c.Contexts().Files.EditSession()
	self.c.Context().Push(self.c.Contexts().Normal, types.OnFocusOpts{})
	if session == nil {
		self.c.Context().CurrentSide().HandleRenderToMain()
		return nil
	}
	line := self.newLineOfCaret(session)
	side, position := session.Active(), session.ActiveEditor().Caret().Cursor
	row := max(self.context.GetView().CursorY(), 0)
	newWorkingFileEditor(self.c).redrawThen(nil, nil, func(view *gocui.View) {
		self.selectDiffLine(view, line, row)
		if review := self.c.Contexts().Normal.Review; review != nil {
			review.Restore(side, position)
		}
	})
	return nil
}

// newLineOfCaret returns the new-side line that the caret's line of the active side corresponds to.
func (self *DiffEditorController) newLineOfCaret(session *filediff.EditSession) int {
	line := session.ActiveEditor().Caret().Cursor.Line
	if session.Active() == filediff.SideNew {
		return line
	}
	newLine, _ := filediff.NewLineFor(session.Blocks(), line, filediff.LineCount(session.Document(filediff.SideNew).Lines))
	return newLine
}

// selectDiffLine selects the row of the diff in view that shows the new-side line, or the nearest row to it, and
// scrolls the view so that the row is on the screen row the caret was on.
func (self *DiffEditorController) selectDiffLine(view *gocui.View, newLine int, row int) {
	bufferLine, ok := self.c.Helpers().DiffLine.NearestDiffLineBufferLine(view, newLine)
	if !ok {
		return
	}
	viewLine, ok := view.ViewLineForBufferLine(bufferLine)
	if !ok {
		return
	}
	view.SetOrigin(view.OriginX(), max(viewLine-row, 0))
	self.c.Helpers().DiffLine.ShowSelectionAtLine(view, viewLine, false)
}

func (self *DiffEditorController) save() error {
	return newWorkingFileEditor(self.c).save(self.context)
}

func (self *DiffEditorController) switchSide() error {
	return newWorkingFileEditor(self.c).switchSide(self.context)
}

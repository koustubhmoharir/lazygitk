package gui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeview"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

const mergeViewName = "forkMerge"

type mergePreferences struct {
	layout      mergeview.Layout
	proportions map[mergeview.Layout][3]int
}

type mergeWorkspace struct {
	review      *context.Comparison
	filter      context.MergeFilter
	merge, path string
	mode        types.ScreenMode
	area        types.ScreenModeArea
	viewport    mergeview.Viewport
	title       string
	set         *mergegit.ReviewSet
	loading     bool

	file                 *mergegit.File
	session              *mergeview.Session
	readers              [4]*filediff.TextEditor
	opt                  mergeview.RenderOptions
	frame                mergeview.Frame
	row, anchor, divider int
	text, edit, refresh  bool
	menu, msg            string

	paste  pasteBuffer
	colors *mergeColors
}

// A nil review set uses unmerged index stages and the working file.
func (gui *Gui) OpenMergeWorkspace(merge, path string) error {
	if merge == "" {
		return gui.FocusMerge(nil, path)
	}
	set, err := mergegit.PrepareReview(merge, "")
	if err != nil {
		return err
	}
	return gui.openMergeMenu(&mergeWorkspace{merge: merge, path: path, set: set}, "final")
}

// Load the blobs and compute the alignment on the preview worker.
// Only install the result on the UI thread if the selection still matches.
func (m *mergeWorkspace) load() (*mergegit.File, *mergeview.Model, error) {
	var f *mergegit.File
	var err error
	if m.set == nil {
		f, err = mergegit.Live(m.path)
	} else {
		f, err = m.set.Load(m.path)
	}
	if err != nil {
		return nil, nil, err
	}
	model, err := mergeview.NewModel(f.Docs, f.Live, f.MarkerSize)
	return f, model, err
}

func (gui *Gui) reviewListing(set *mergegit.ReviewSet) *context.Comparison {
	if r := gui.State.Contexts.CommitFiles.Comparison; set != nil && r != nil && r.Merge == set {
		return r
	}
	return nil
}

func (gui *Gui) PreviewMerge(set *mergegit.ReviewSet, path string) {
	if gui.State.ContextMgr.IsInStack(gui.State.Contexts.MergeWorkspace) {
		return
	}
	var filter context.MergeFilter
	if r := gui.reviewListing(set); r != nil {
		filter = r.MergeFilter
	}
	if m := gui.merge; m != nil && m.path == path && m.set == set && m.filter == filter && (m.loading || m.file != nil && !m.file.Work) {
		return
	}
	gui.moveMainContextToTop(gui.State.Contexts.MergeWorkspace)
	gui.setMainPanes(types.MainPaneOnly)
	m := &mergeWorkspace{set: set, path: path, loading: path != "", filter: filter}
	gui.setMerge(m)
	if path == "" {
		m.msg = "Select a file"
		return
	}
	// A late result must never replace a newer selection or a focused buffer.
	gui.c.OnWorker(func(gocui.Task) error {
		f, model, err := m.load()
		gui.c.OnUIThread(func() error {
			if gui.merge != m {
				return nil
			}
			m.loading = false
			if err != nil {
				m.msg = err.Error()
				return nil
			}
			gui.startMergeFile(m, f, model)
			return nil
		})
		return nil
	})
}

func (gui *Gui) FocusMerge(set *mergegit.ReviewSet, path string) error {
	gui.openMergeFile(set, path, true, func(err error) error { return err })
	return nil
}

// openMergeFile focuses a file of the merge, once it is loaded. Loading reads and matches four whole files, so
// it is done on a worker. Keys typed meanwhile are held back, as they are meant for the file. It is not opened
// when the view was given something else to show by then.
func (gui *Gui) openMergeFile(set *mergegit.ReviewSet, path string, full bool, failed func(error) error) {
	before := gui.merge
	if before.shows(set, path) && before.session != nil {
		gui.focusMerge(full)
		return
	}
	from := gui.State.ContextMgr.Current()
	m := &mergeWorkspace{set: set, path: path}
	gui.g.BeginBlockingEvents()
	gui.c.OnWorker(func(gocui.Task) error {
		f, model, err := m.load()
		gui.c.OnUIThread(func() error {
			defer gui.g.EndBlockingEvents()
			if gui.State.ContextMgr.Current() != from || gui.merge != nil && gui.merge != before && !gui.merge.shows(set, path) {
				return nil
			}
			if err != nil {
				return failed(err)
			}
			gui.startMergeFile(m, f, model)
			gui.setMerge(m)
			gui.focusMerge(full)
			return nil
		})
		return nil
	})
}

func (m *mergeWorkspace) shows(set *mergegit.ReviewSet, path string) bool {
	return m != nil && m.path == path && m.set == set
}

func (gui *Gui) FocusMergePreview() bool {
	if gui.merge == nil {
		return false
	}
	if gui.merge.path != "" {
		gui.openMergeFile(gui.merge.set, gui.merge.path, false, func(err error) error {
			gui.c.ErrorToast(err.Error())
			return nil
		})
	}
	return true
}

func (gui *Gui) focusMerge(full bool) {
	m := gui.merge
	m.mode, m.area = gui.State.GetScreenMode(), gui.State.GetScreenModeArea()
	gui.setMainPanes(types.MainPaneOnly)
	gui.State.ContextMgr.Push(gui.State.Contexts.MergeWorkspace, types.OnFocusOpts{})
	if full {
		gui.State.SetScreenModeInArea(types.SCREEN_FULL, types.SCREEN_AREA_MAIN)
	}
}

// setMerge makes m the merge that is shown, and ends the work for the one before it.
func (gui *Gui) setMerge(m *mergeWorkspace) {
	if old := gui.merge; old != nil && old != m && old.colors != nil {
		old.colors.pass.close()
	}
	gui.merge = m
}

func (gui *Gui) startMergeFile(m *mergeWorkspace, f *mergegit.File, model *mergeview.Model) {
	if gui.mergePrefs.layout == 0 {
		gui.mergePrefs = mergePreferences{'H', map[mergeview.Layout][3]int{}}
	}
	d := f.Docs
	tab := filediff.DisplayTabWidth(gui.UserConfig().Gui.TabWidth, d[0].Lines, d[1].Lines, d[2].Lines, d[3].Lines)
	m.session = mergeview.NewSession(model, tab)
	m.file = f
	m.menu, m.text, m.edit = "", false, false
	m.opt = mergeview.RenderOptions{Viewport: &m.viewport, Focus: 3, Reference: 0, Layout: gui.mergePrefs.layout, TabWidth: tab, Proportions: gui.mergePrefs.proportions, Merge: f.Merge}
	for i := range 3 {
		m.readers[i] = filediff.NewTextEditor(filediff.NewBuffer(d[i]), tab)
	}
	m.readers[3] = m.session.Editor
	m.review = gui.reviewListing(m.set)
	if r := m.review; r != nil {
		m.filter = r.MergeFilter
		if r.FilterLayout != 0 {
			m.layout(r.FilterLayout)
			model = m.session.Model
		}
	}
	m.setColors(fileHighlightAppearance{lightBackground: gui.terminalHasLightBackground(), trueColor: gui.g.TrueColor()}, gui.passHooks(m.adoptColors))
	m.selectRow(0, false)
	if len(model.Conflicts) > 0 {
		m.selectConflict(0)
	} else {
		for i, r := range model.Rows {
			if r.Changed {
				m.selectRow(i, false)
				break
			}
		}
	}
}

func (gui *Gui) exitMerge() {
	m := gui.merge
	if r := gui.State.Contexts.CommitFiles.Comparison; m.refresh && m.set != nil && r != nil && r.Merge == m.set {
		updated := *m.set
		if err := updated.ListFiles(); err != nil {
			gui.c.ErrorToast(err.Error())
		} else {
			m.set.Files = updated.Files
			controllers.RefreshMergeListing(controllers.NewControllerCommon(gui.c, gui), m.set, m.path)
		}
	}
	gui.setMerge(nil)
	gui.g.Cursor = false
	gui.State.SetScreenModeInArea(m.mode, m.area)
	gui.State.ContextMgr.Pop()
	if m.refresh {
		gui.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES}})
	}
}

func mergeVersion(v mergegit.Version) string {
	return strings.TrimSpace(v.Hash[:min(8, len(v.Hash))] + " " + v.Branch)
}

func (m *mergeWorkspace) drawFile(w, h int) string {
	o := &m.opt
	if m.colors != nil {
		m.colors.sync(m.session.Model)
	}
	o.Width, o.Height = w, h
	o.ActiveRow = m.row
	o.SelectionStart, o.SelectionEnd = m.bounds()
	o.Caret = nil
	o.Edit = m.edit

	if m.text || m.edit {
		c := m.readers[o.Focus].Caret()
		o.Caret = &c

	}

	for i, v := range m.file.Versions {
		o.Titles[i] = strings.TrimSpace([]string{"Base", "J", "K", "Final"}[i] + " " + mergeVersion(v))
		if !m.session.Model.Docs[i].Exists {
			o.Titles[i] += " (absent)"
		}
	}
	if m.session.Buffer.Modified() {
		o.Titles[3] += "*"
	}
	ref := o.Reference
	if o.Layout == '7' {
		o.Titles[0] = "Merge " + mergeVersion(m.set.Merge)
		ref = 4
	}
	if o.Layout == '3' {
		ref = 0
	}
	if o.Layout == '5' {
		ref = 1
	}
	if o.Layout == '6' {
		ref = 2
	}
	o.Titles[3] += " vs " + []string{"Base", "J", "K", "", "Merge"}[ref]
	model := m.session.Model
	remaining := 0
	for _, c := range model.Conflicts {
		if c.Unresolved {
			remaining++
		}
	}
	state := "Review"
	if m.file.Live {
		state = fmt.Sprintf("%d unresolved / %d", remaining, len(model.Conflicts))
	}
	if id := model.Rows[m.row].Conflict; id >= 0 {
		state += fmt.Sprintf("   Conflict %d", id+1)
	}
	if m.anchor != m.row {
		state += fmt.Sprintf("   %d rows", o.SelectionEnd-o.SelectionStart)
	}
	m.title = presentation.MergeSafe(m.file.Path) + "   " + state
	m.frame = mergeview.Render(model, *o)
	return m.frame.Text
}

func (m *mergeWorkspace) hints() (string, []bindingInfo) {
	if m.msg != "" {
		return presentation.MergeSafe(m.msg), nil
	}
	if m.edit {
		return "EDIT", []bindingInfo{
			reviewHint("<a-j>", "Take J"),
			reviewHint("<a-k>", "Take K"),
			reviewHint("<a-x>", "Choices"),
			reviewHint("<a-b>", "Block"),
			reviewHint("<a-[>", "Previous"),
			reviewHint("<a-]>", "Next"),
			reviewHint("<c-s>", "Save"),
			reviewHint("<esc>", "Review"),
		}
	}
	mode := "ROW"
	hints := make([]bindingInfo, 0, 12)
	hints = append(hints, reviewHint("<space>", "Text"))
	if m.text {
		mode = "TEXT"
		hints = []bindingInfo{reviewHint("<space>", "Row"), reviewHint("<c-c>", "Copy")}
	} else if m.file.Work && slices.Contains(mergeview.Panes(m.opt.Layout), 3) {
		hints = []bindingInfo{
			reviewHint("x", "Take"),
			reviewHint("b", "Block"),
			reviewHint("c", "Conflict"),
			reviewHint("<enter>", "Edit"),
			reviewHint("<c-s>", "Save"),
			reviewHint("<space>", "Text"),
		}
	}
	return mode, append(hints,
		reviewHint("[", "Previous"),
		reviewHint("]", "Next"),
		reviewHint("<f6>", "Focus"),
		reviewHint("\\", "Layout"),
		reviewHint("r", "Reference"),
		reviewHint("<shift+enter>", "Details"),
		reviewHint("<esc>", "Back"),
	)
}

func (gui *Gui) drawMerge() {
	m, v := gui.merge, gui.Views.MergeWorkspace
	if m == nil || !v.Visible || v.InnerWidth() < 1 || v.InnerHeight() < 1 {
		return
	}
	v.TitlePrefix = gui.focusMainViewJumpLabel
	if m.session == nil {
		v.Title = presentation.MergeSafe(m.path)
		if m.loading {
			v.SetContent("Loading…")
		} else {
			v.SetContent(presentation.MergeSafe(m.msg))
		}
		return
	}
	v.ReviewKey = gui.handleMergeKey
	v.SetOrigin(0, 0)
	v.SetCursor(-1, -1)
	v.SetContent(m.drawFile(v.InnerWidth(), v.InnerHeight()))
	v.Title = m.title
	if gui.g.CurrentView() == v {
		gui.g.Cursor = (m.text || m.edit) && m.frame.HasCursor
		if gui.g.Cursor {
			v.BarCaret = m.edit
			v.SetCursor(m.frame.CursorX, m.frame.CursorY)
		}
	}
}

func (gui *Gui) handleMergeKey(k gocui.Key) bool {
	m := gui.merge
	if m == nil || m.session == nil {
		return false
	}
	if gui.g.IsPasting {
		if s, ok := pasteTextOf(k); ok {
			m.paste.add(s)
		}
		return true
	}
	m.msg = ""
	err := gui.mergeKey(k)
	if err == nil && m.menu != "" && m.menu != "resize" {
		menu := m.menu
		m.menu = ""
		err = gui.openMergeMenu(m, menu)
	}
	if err != nil {
		m.msg = err.Error()
	}
	return true
}

func (gui *Gui) finishMergePaste() error {
	m := gui.merge
	s := m.paste.take()
	if m.edit {
		if err := m.session.Edit(func(e *filediff.TextEditor) bool { return e.Paste(s) }); err != nil {
			m.msg = err.Error()
		}
		m.followCursor()
	}
	return nil
}

func (m *mergeWorkspace) bounds() (int, int) { return min(m.row, m.anchor), max(m.row, m.anchor) + 1 }

func (m *mergeWorkspace) selectRow(i int, extend bool) {
	m.row = max(0, min(i, len(m.session.Model.Rows)-1))
	if !extend {
		m.anchor = m.row
	}
	if m.opt.Focus == 3 || m.text || m.edit {
		m.placeCursor()
	}
}

func (m *mergeWorkspace) placeCursor() {
	s := m.opt.Focus
	line := m.session.Model.Rows[m.row].Line[s]
	if line < 0 && s == 3 {
		line = m.session.Model.FinalLine(m.row)
	}
	if line >= 0 {
		m.readers[s].MoveTo(filediff.Position{Line: line}, false)
	}
}

func (m *mergeWorkspace) followCursor() {
	s := m.opt.Focus
	m.row = m.session.Model.RowForLine(s, m.readers[s].Caret().Cursor.Line)
	m.anchor = m.row
}

func (m *mergeWorkspace) selectConflict(i int) {
	if i < 0 {
		return
	}
	c := m.session.Model.Conflicts[i]
	m.selectRow(c.Start, false)
	m.anchor = c.End - 1
}

func (m *mergeWorkspace) block() {
	rows := m.session.Model.Rows
	if m.row != m.anchor {
		m.anchor = m.row
		return
	}
	id := rows[m.row].Conflict
	if id >= 0 && m.session.Model.Conflicts[id].Unresolved {
		m.selectConflict(id)
		return
	}
	if !rows[m.row].Changed {
		return
	}
	for m.row > 0 && rows[m.row-1].Changed && rows[m.row-1].Conflict == id {
		m.row--
	}
	for m.anchor+1 < len(rows) && rows[m.anchor+1].Changed && rows[m.anchor+1].Conflict == id {
		m.anchor++
	}
	m.placeCursor()
}

func (m *mergeWorkspace) navigate(step int, scope string) {
	m.viewport.Center()
	model := m.session.Model
	if len(model.Conflicts) == 0 {
		scope = "changes"
	}
	i := m.row
	for range model.Rows {
		i = (i + step + len(model.Rows)) % len(model.Rows)
		r := model.Rows[i]
		if scope == "changes" {
			if r.Changed && (i == 0 || !model.Rows[i-1].Changed || model.Rows[i-1].Conflict != r.Conflict) {
				m.selectRow(i, false)
				return
			}
		} else if r.Conflict >= 0 {
			c := model.Conflicts[r.Conflict]
			if i == c.Start && (scope == "all" || c.Unresolved) && r.Conflict != model.Rows[m.row].Conflict {
				m.selectConflict(r.Conflict)
				return
			}
		}
	}
	m.msg = "No other matching region"
}

func (m *mergeWorkspace) focusNext(reverse bool) {
	panes := mergeview.Panes(m.opt.Layout)
	if reverse {
		slices.Reverse(panes)
	}
	i := slices.Index(panes, m.opt.Focus)
	m.opt.Focus = panes[(i+1)%len(panes)]
	if m.text {
		m.placeCursor()
	}
}

func (gui *Gui) allowMergeMouse(view *gocui.View, key gocui.KeyName) bool {
	m := gui.merge
	if m == nil || gui.g.CurrentView() != gui.Views.MergeWorkspace || view == gui.Views.MergeWorkspace {
		return true
	}
	if key != gocui.MouseLeft {
		return false
	}
	ctx, ok := gui.helpers.View.ContextForView(view.Name())
	if !ok || ctx.GetKind() != types.SIDE_CONTEXT {
		return false
	}
	if m.session.Buffer.Modified() {
		if err := gui.openMergeMenu(m, "leave"); err != nil {
			gui.c.ErrorToast(err.Error())
		}
		return false
	}
	gui.exitMerge()
	return true
}

func (gui *Gui) bindMergeMouse() {
	for _, key := range []gocui.KeyName{gocui.MouseLeft, gocui.MouseWheelUp, gocui.MouseWheelDown} {
		for _, mod := range []gocui.Modifier{0, gocui.ModMotion, gocui.ModShift} {
			gui.g.SetViewClickBinding(&gocui.ViewMouseBinding{ViewName: mergeViewName, Key: key, Modifier: mod, Handler: func(ev gocui.ViewMouseBindingOpts) error {
				if gui.merge != nil && gui.merge.session != nil && !gui.helpers.Confirmation.IsPopupPanelFocused() {
					if ev.Key == gocui.MouseLeft && gui.g.CurrentView() != gui.Views.MergeWorkspace {
						gui.focusMerge(false)
					}
					gui.merge.msg = ""
					if err := gui.mergeMouse(ev, mod); err != nil && gui.merge != nil {
						gui.merge.msg = err.Error()
					}
				}
				return nil
			}})
		}
	}
}

func (gui *Gui) mergeMouse(ev gocui.ViewMouseBindingOpts, mod gocui.Modifier) error {
	m := gui.merge
	if m.menu != "" {
		return nil
	}
	if ev.Key != gocui.MouseLeft {
		delta := 3
		if ev.Key == gocui.MouseWheelUp {
			delta = -3
		}
		m.viewport.Scroll(delta)
		return nil
	}
	y, x := ev.Y, ev.X
	if y < 0 || y >= len(m.frame.Hits) || x < 0 || x >= len(m.frame.Hits[y]) {
		return nil
	}
	hit := m.frame.Hits[y][x]
	if mod != gocui.ModMotion {
		m.divider = hit.Divider
	}
	if m.divider != 0 {
		if mod == gocui.ModMotion {
			m.opt.Proportions[m.opt.Layout] = mergeview.Resize(m.opt, m.divider, x, y)
		}
		return nil
	}
	if hit.Pane >= 0 && hit.Row < 0 && !m.edit {
		m.opt.Focus = hit.Pane
		if m.text {
			m.placeCursor()
		}
		return nil
	}
	if hit.Pane < 0 || hit.Row < 0 || hit.Row >= len(m.session.Model.Rows) || hit.Column == -2 {
		return nil
	}
	if m.edit && hit.Pane != 3 {
		return fmt.Errorf("press Esc before inspecting an input")
	}
	m.opt.Focus = hit.Pane
	if (m.edit || m.text) && hit.Column >= 0 {
		if line := m.session.Model.Rows[hit.Row].Line[hit.Pane]; line >= 0 {
			p := filediff.Position{Line: line, Offset: hit.Column}
			e := m.readers[hit.Pane]
			if ev.IsDoubleClick {
				e.SelectWordAt(p)
			} else {
				e.MoveTo(p, mod != 0)
			}
			m.followCursor()
			return nil
		}
	}
	m.selectRow(hit.Row, mod != 0)
	if ev.IsDoubleClick {
		m.selectConflict(m.session.Model.Rows[m.row].Conflict)
	}
	return nil
}

package gui

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeview"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/rivo/uniseg"
)

const mergeViewName = "forkMerge"

type mergePreferences struct {
	layout      mergeview.Layout
	proportions map[mergeview.Layout][3]int
}

type mergeWorkspace struct {
	returnView, merge, path string
	set                     *mergegit.ReviewSet
	list                    *mergeview.Review
	file                    *mergegit.File
	session                 *mergeview.Session
	readers                 [4]*filediff.TextEditor
	opt                     mergeview.RenderOptions
	frame                   mergeview.Frame
	row, anchor, divider    int
	text, edit, refresh     bool
	menu, msg, input        string
	menuRow, menuTop        int
	paste                   pasteBuffer
}

// OpenMergeWorkspace keeps the calling pane on the context stack. The modal
// surface owns input and layout until the user returns to that pane.
func (gui *Gui) OpenMergeWorkspace(merge, path string) error {
	m := &mergeWorkspace{returnView: gui.g.CurrentView().Name(), merge: merge, path: path}
	if gui.mergePrefs.layout == 0 {
		gui.mergePrefs = mergePreferences{'h', map[mergeview.Layout][3]int{}}
	}
	m.opt.Proportions = gui.mergePrefs.proportions
	if merge == "" {
		f, err := mergegit.Live(path)
		if err != nil {
			return err
		}
		if err = gui.startMergeFile(m, f); err != nil {
			return err
		}
	} else {
		set, err := mergegit.PrepareReview(merge, "")
		if err != nil {
			return err
		}
		m.set = set
		m.menu = "final"
	}
	gui.merge = m
	if err := gui.drawMerge(); err != nil {
		gui.merge = nil
		return err
	}
	return nil
}

func (gui *Gui) startMergeFile(m *mergeWorkspace, f *mergegit.File) error {
	model, err := mergeview.NewModel(f.Docs, f.Live, f.MarkerSize)
	if err != nil {
		return err
	}
	d := f.Docs
	tab := filediff.DisplayTabWidth(gui.UserConfig().Gui.TabWidth, d[0].Lines, d[1].Lines, d[2].Lines, d[3].Lines)
	m.session = mergeview.NewSession(model, tab)
	m.file = f
	m.menu, m.text, m.edit = "", false, false
	m.opt = mergeview.RenderOptions{Focus: 3, Reference: 0, Layout: gui.mergePrefs.layout, TabWidth: tab, Proportions: gui.mergePrefs.proportions, Merge: f.Merge}
	for i := range 3 {
		m.readers[i] = filediff.NewTextEditor(filediff.NewBuffer(d[i]), tab)
	}
	m.readers[3] = m.session.Editor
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
	return nil
}

func (gui *Gui) exitMerge() error {
	m := gui.merge
	if m.file != nil && m.list != nil {
		if m.file.Work && m.refresh {
			if err := m.set.ListFiles(); err != nil {
				m.msg = err.Error()
			}
		}
		m.file = nil
		m.session = nil
		m.menu = ""
		return nil
	}
	gui.merge = nil
	gui.g.Cursor = false
	_, err := gui.g.SetCurrentView(m.returnView)
	if v, e := gui.g.View(mergeViewName); e == nil {
		v.Visible = false
		v.ReviewKey = nil
		v.Clear()
	}
	if m.refresh {
		gui.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES}})
	}
	return err
}

func (gui *Gui) openReviewFile(path string) error {
	f, err := gui.merge.set.Load(path)
	if err != nil {
		return err
	}
	return gui.startMergeFile(gui.merge, f)
}

func mergeSafe(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '�'
		}
		return r
	}, s)
}

func mergeVersion(v mergegit.Version) string {
	return strings.TrimSpace(v.Hash[:min(8, len(v.Hash))] + " " + v.Branch)
}

func mergeClip(s string, w int) string {
	g := uniseg.NewGraphemes(mergeSafe(s))
	var b strings.Builder
	for g.Next() {
		w -= g.Width()
		if w < 0 {
			break
		}
		b.WriteString(g.Str())
	}
	return b.String()
}

func (m *mergeWorkspace) drawFile(w, h int) string {
	o := &m.opt
	o.Width, o.Height = w, max(1, h-2)
	o.ActiveRow = m.row
	o.SelectionStart, o.SelectionEnd = m.bounds()
	o.Caret = nil
	o.Edit = m.edit
	mode := "Row"
	if m.text || m.edit {
		c := m.readers[o.Focus].Caret()
		o.Caret = &c
		mode = "Text"
	}
	if m.edit {
		mode = "Edit"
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
	title := fmt.Sprintf(" %s   %s   %s", mode, state, m.file.Path)
	hint := " [ ] Changes   F6 Focus   Space Cursor   r Reference   \\ Layout   Shift+Enter Details   Esc Back"
	if m.file.Work && slices.Contains(mergeview.Panes(o.Layout), 3) {
		hint = " x Take   b Block   c Conflict   [ ] Next/prev   F6 Focus   r Ref   \\ Layout   Enter Edit   Ctrl+S Save   Esc Back"
	}
	if m.text {
		hint = " Space Row   F6 Focus   Ctrl+C Copy   Shift+Enter Details   \\ Layout   Esc Back"
	}
	if m.edit {
		hint = " Alt+J/K Take   Alt+X Choices   Alt+B Block   Alt+[ ] Navigate   Ctrl+S Save   Esc Review"
	}
	if m.msg != "" {
		hint = " " + m.msg
	}
	m.frame = mergeview.Render(model, *o)
	return "\x1b[1m" + mergeClip(title, w) + "\x1b[0m\n" + m.frame.Text + "\n\x1b[1;36m" + mergeClip(hint, w) + "\x1b[0m"
}

func (gui *Gui) drawMerge() error {
	m := gui.merge
	w, h := gui.g.Size()
	if w < 3 || h < 3 {
		return nil
	}
	v, err := gui.g.SetView(mergeViewName, -1, -1, w, h, 0)
	if err != nil && !errors.Is(err, gocui.ErrUnknownView) {
		return err
	}
	v.Frame = false
	v.Wrap = false
	v.Editable = true
	v.Visible = true
	// ReviewKey runs before normal bindings, including printable prefix keys.
	v.ReviewKey = func(k gocui.Key) bool {
		if gui.g.IsPasting {
			if s, ok := pasteTextOf(k); ok {
				m.paste.add(s)
			}
			return true
		}
		m.msg = ""
		if err := gui.mergeKey(k); err != nil {
			if gui.merge == nil {
				gui.c.ErrorToast(err.Error())
			} else {
				m.msg = err.Error()
			}
		}
		return true
	}
	v.SetOrigin(0, 0)
	v.SetCursor(-1, -1)
	var content string
	switch {
	case m.menu != "":
		content = m.drawMenu(w, h)
	case m.file != nil:
		content = m.drawFile(w, h)
	case m.list != nil:
		hint := "Enter Open   Tab Filter   / Glob   Esc Back"
		if m.msg != "" {
			hint = m.msg
		}
		content = m.list.Draw(w, h-1) + "\n" + mergeClip(hint, w)
	}
	v.SetContent(content)
	gui.g.Cursor = m.menu == "" && m.file != nil && (m.text || m.edit) && m.frame.HasCursor
	if gui.g.Cursor {
		v.BarCaret = m.edit
		v.SetCursor(m.frame.CursorX, m.frame.CursorY+1)
	}
	_, _ = gui.g.SetViewOnTop(mergeViewName)
	_, err = gui.g.SetCurrentView(mergeViewName)
	return err
}

func (gui *Gui) finishMergePaste() error {
	m := gui.merge
	s := m.paste.take()
	switch {
	case m.menu == "hash":
		m.input += strings.TrimSpace(s)
	case m.menu != "":
	case m.file == nil && m.list != nil:
		m.list.Paste(s)
	case m.edit:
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

func (gui *Gui) bindMergeMouse() {
	for _, key := range []gocui.KeyName{gocui.MouseLeft, gocui.MouseWheelUp, gocui.MouseWheelDown} {
		for _, mod := range []gocui.Modifier{0, gocui.ModMotion, gocui.ModShift} {
			gui.g.SetViewClickBinding(&gocui.ViewMouseBinding{ViewName: mergeViewName, Key: key, Modifier: mod, Handler: func(ev gocui.ViewMouseBindingOpts) error {
				if gui.merge != nil {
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
		i := ev.Y - m.menuTop
		if ev.Key == gocui.MouseLeft && i >= 0 && i < len(m.choices()) {
			m.menuRow = i
			return gui.mergeMenuKey(gocui.NewKeyName(gocui.KeyEnter))
		}
		return nil
	}
	if ev.Key != gocui.MouseLeft {
		delta := 1
		if ev.Key == gocui.MouseWheelUp {
			delta = -1
		}
		if m.file == nil {
			key := gocui.KeyArrowDown
			if delta < 0 {
				key = gocui.KeyArrowUp
			}
			return gui.mergeKey(gocui.NewKeyName(key))
		}
		m.selectRow(m.row+delta*3, false)
		return nil
	}
	if m.file == nil {
		if path := m.list.Click(ev.Y); path != "" {
			return gui.openReviewFile(path)
		}
		return nil
	}
	y, x := ev.Y-1, ev.X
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

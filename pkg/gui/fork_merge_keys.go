package gui

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeview"
)

func (m *mergeWorkspace) choices() []string {
	switch m.menu {
	case "external":
		return []string{"m   Open external merge tool"}
	case "final":
		return []string{"m   Merge commit", "c   Another commit…", "w   Working tree"}
	case "leave":
		return []string{"c   Cancel", "s   Save and leave", "d   Discard unsaved edits"}
	case "take":
		if m.opt.Layout == '7' {
			return []string{"m   Take original merge", "d   Delete region"}
		}
		items := []string{"j   Take J", "k   Take K", "b   Restore Base", "J   J followed by K", "K   K followed by J", "d   Delete region"}
		if m.opt.Focus != 3 {
			items = append(items, "i   Insert before Final cursor", "a   Insert after Final cursor")
		}
		return items
	case "reference":
		items := []string{"b   Base", "j   J", "k   K"}
		if m.file.Merge != nil {
			items = append(items, "m   Original merge")
		}
		return items
	case "layout":
		items := []string{
			"h   Horizontal    B / J K / F",
			"H   Horizontal    J K / F",
			"v   Vertical      B | J over K | F",
			"V   Vertical      J over K | F",
			"j   Quadrants     B J / K F",
			"k   Quadrants     B K / J F",
			"t   Three inputs  J B K / F",
			"1   Base vs J", "2   Base vs K", "3   Base vs Final",
			"4   J vs K", "5   J vs Final", "6   K vs Final",
		}
		if m.file.Merge != nil {
			items = append(items, "7   Merge vs Final")
		}
		return append(items, "r   Resize", "0   Restore proportions")
	}
	return nil
}

func (m *mergeWorkspace) drawMenu(w, h int) string {
	var lines []string
	switch m.menu {
	case "final", "hash":
		lines = append(lines, "Review merge  "+mergeVersion(m.set.Merge))
		for i, v := range m.set.Versions {
			details := strings.Split(v.Details, "\n")
			subject := ""
			if len(details) > 1 {
				subject = details[1]
			}
			lines = append(lines, []string{"Base  ", "J     ", "K     ", "Merge "}[i]+mergeVersion(v)+"   "+subject)
		}
		lines = append(lines, "", "Choose Final")
		if m.menu == "hash" {
			lines = append(lines, "Commit hash   "+m.input+"▏")
		}
	case "details":
		v := m.file.Versions[m.opt.Focus]
		if m.opt.Layout == '7' && m.opt.Focus == 0 {
			v = m.set.Merge
		}
		for _, line := range strings.Split(v.Details, "\n") {
			line = mergeSafe(line)
			for {
				piece := mergeClip(line, max(2, w-2))
				lines = append(lines, piece)
				if len(piece) >= len(line) || piece == "" {
					break
				}
				line = line[len(piece):]
			}
		}
		if v.Details == "" {
			lines = []string{"No commit for this version"}
		}
		lines = lines[min(m.menuRow, len(lines)-1):]
	case "take":
		a, b := m.bounds()
		lines = append(lines, fmt.Sprintf("Take into Work   %d selected rows", b-a))
		for i := range 3 {
			if m.opt.Layout == '7' && i > 0 {
				break
			}
			n := 0
			for _, row := range m.session.Model.Rows[a:b] {
				if row.Line[i] >= 0 {
					n++
				}
			}
			lines = append(lines, fmt.Sprintf("%4d lines   %s", n, m.opt.Titles[i]))
		}
	case "leave":
		lines = []string{"Leave " + m.file.Path + " with unsaved edits?"}
	case "layout":
		lines = []string{"Choose a layout"}
	case "reference":
		lines = []string{"Compare Final against"}
	case "resize":
		return m.drawFile(w, h)
	}
	choices := m.choices()
	m.menuTop = len(lines)
	for i, s := range choices {
		mark := "  "
		if i == m.menuRow {
			mark = "› "
		}
		lines = append(lines, mark+s)
	}
	start := 0
	if len(choices) > 0 {
		start = max(0, m.menuTop+m.menuRow-h+3)
	}
	m.menuTop -= start
	var b strings.Builder
	for i, s := range lines[start:] {
		if i >= h-2 {
			break
		}
		if i == m.menuTop+m.menuRow && len(choices) > 0 {
			b.WriteString("\x1b[1;30;106m")
		}
		b.WriteString(mergeClip(" "+s, w))
		b.WriteString("\x1b[0m\n")
	}
	hint := "↑↓ Select   Enter Choose   Esc Back"
	if m.msg != "" {
		hint = m.msg
	}
	b.WriteString(mergeClip(" "+hint, w))
	return b.String()
}

func (m *mergeWorkspace) show(name string) {
	m.menu = name
	m.menuRow = 0
}

func (gui *Gui) mergeMenuKey(k gocui.Key) error {
	m := gui.merge
	key, name := k.Str(), k.KeyName()
	if name == gocui.KeyEsc {
		switch m.menu {
		case "final":
			return gui.exitMerge()
		case "hash":
			m.show("final")
		default:
			m.show("")
		}
		return nil
	}
	if m.menu == "resize" {
		o := m.opt
		switch name {
		case gocui.KeyEnter:
			m.show("")
			return nil
		case gocui.KeyTab:
			switch o.Layout {
			case 'H', 'V':
				m.divider = 4 - m.divider
			case 'h', 'v', 't':
				m.divider = m.divider%3 + 1
			case 'j', 'k':
				m.divider = 3 - m.divider
			}
		default:
			p := o.Proportions[o.Layout]
			if p == [3]int{} {
				p = mergeview.DefaultProportions(o.Layout)
			}
			var d int
			switch name {
			case gocui.KeyArrowLeft, gocui.KeyArrowUp:
				d = -3
			case gocui.KeyArrowRight, gocui.KeyArrowDown:
				d = 3
			default:
				return nil
			}
			value := p[m.divider-1] + d
			o.Width, o.Height = 100, 100
			o.Proportions[o.Layout] = mergeview.Resize(o, m.divider, value, value)
		}
		m.msg = fmt.Sprintf("Divider %d   Tab Next   Arrows Resize   Enter Done", m.divider)
		return nil
	}
	if m.menu == "hash" {
		switch name {
		case gocui.KeyEnter:
			return gui.chooseFinal(strings.TrimSpace(m.input))
		case gocui.KeyBackspace:
			if len(m.input) > 0 {
				_, n := utf8.DecodeLastRuneInString(m.input)
				m.input = m.input[:len(m.input)-n]
			}
		default:
			if k.Mod() == 0 {
				m.input += key
			}
		}
		return nil
	}
	choices := m.choices()
	if name == gocui.KeyArrowUp || name == gocui.KeyArrowDown {
		d := 1
		if name == gocui.KeyArrowUp {
			d = -1
		}
		m.menuRow = max(0, m.menuRow+d)
		if len(choices) > 0 {
			m.menuRow = min(m.menuRow, len(choices)-1)
		}
		return nil
	}
	if m.menu == "details" {
		m.show("")
		return nil
	}
	if k.Mod()&(gocui.ModCtrl|gocui.ModAlt) != 0 {
		return nil
	}
	if name == gocui.KeyEnter && len(choices) > 0 {
		key = choices[m.menuRow][:1]
	}
	if !slices.ContainsFunc(choices, func(s string) bool { return s[:1] == key }) {
		return nil
	}
	menu := m.menu
	if menu == "final" {
		switch key {
		case "c":
			m.show("hash")
			m.input = ""
			return nil
		case "w":
			return gui.chooseFinal("Work")
		default:
			return gui.chooseFinal("")
		}
	}
	m.show("")
	switch menu {
	case "external":
		if m.session.Buffer.Modified() {
			return fmt.Errorf("save or discard your edits before opening the external tool")
		}
		if err := gui.exitMerge(); err != nil {
			return err
		}
		return gui.helpers.WorkingTree.OpenMergeTool([]string{m.file.Path})
	case "leave":
		if key == "c" {
			return nil
		}
		if key == "s" {
			if err := m.save(); err != nil {
				return err
			}
		}
		return gui.exitMerge()
	case "take":
		return m.take(key)
	case "reference":
		m.opt.Reference = map[string]int{"b": 0, "j": 1, "k": 2, "m": 4}[key]
	case "layout":
		switch key {
		case "r":
			m.show("resize")
			m.divider = 1
			m.msg = "Divider 1   Tab Next   Arrows Resize   Enter Done"
		case "0":
			delete(m.opt.Proportions, m.opt.Layout)
		default:
			l := mergeview.Layout(key[0])
			if l >= 'A' {
				gui.mergePrefs.layout = l
			}
			m.layout(l)
		}
	}
	return nil
}

func (gui *Gui) chooseFinal(final string) error {
	m := gui.merge
	if m.menu == "hash" && final == "" {
		return fmt.Errorf("enter a commit hash")
	}
	if final != "" || m.set.Versions[3].Hash != m.set.Merge.Hash {
		set, err := mergegit.PrepareReview(m.merge, final)
		if err != nil {
			return err
		}
		m.set = set
	}
	if m.path != "" {
		return gui.openReviewFile(m.path)
	}
	if err := m.set.ListFiles(); err != nil {
		return err
	}
	m.list = mergeview.NewReview(m.set)
	m.show("")
	return nil
}

func (m *mergeWorkspace) layout(l mergeview.Layout) {
	// The optional Merge vs Final pair has different gaps. Give it its own
	// alignment, keeping the same Work buffer, caret and undo history.
	if (l == '7') != (m.opt.Layout == '7') {
		model := m.session.Model
		line := model.FinalLine(m.row)
		docs := m.file.Docs
		if l == '7' {
			for i := range 3 {
				docs[i] = *m.file.Merge
			}
		}
		docs[3] = model.Docs[3]
		m.session.Model, _ = mergeview.NewModel(docs, false, 0)
		m.readers[0] = filediff.NewTextEditor(filediff.NewBuffer(docs[0]), m.opt.TabWidth)
		m.row = m.session.Model.RowForLine(3, line)
		m.anchor = m.row
		m.opt.Focus = 3
	}
	m.opt.Layout = l
	if !slices.Contains(mergeview.Panes(l), m.opt.Focus) {
		m.opt.Focus = mergeview.Panes(l)[0]
		m.placeCursor()
	}
}

func (m *mergeWorkspace) save() error {
	if !m.file.Work {
		return fmt.Errorf("only Work is editable")
	}
	if !m.session.Buffer.Modified() {
		m.msg = "No unsaved changes"
		return nil
	}
	if err := m.file.Save(m.session.Buffer.Document()); err != nil {
		return err
	}
	m.session.Buffer.MarkSaved()
	m.refresh = true
	m.msg = "Saved Work   Stage explicitly in Files"
	return nil
}

func (m *mergeWorkspace) take(key string) error {
	if !m.file.Work || m.text && !m.edit || !slices.Contains(mergeview.Panes(m.opt.Layout), 3) {
		return fmt.Errorf("take changes in Row or Edit on Work")
	}
	a, b := m.bounds()
	s := m.session
	if m.edit {
		start, end, selected := s.Editor.Caret().Range()
		if selected {
			if start.Offset != 0 || end.Offset != 0 {
				return fmt.Errorf("select whole lines to take")
			}
			a = s.Model.RowForLine(3, start.Line)
			b = s.Model.RowForLine(3, end.Line-1) + 1
		}
	}
	id := s.Model.Rows[a].Conflict
	if key == "i" || key == "a" {
		if m.opt.Focus == 3 {
			return fmt.Errorf("focus an input to insert its lines")
		}
		at := s.Editor.Caret().Cursor.Line
		if key == "a" {
			at = min(at+1, len(s.Model.Docs[3].Lines))
		}
		var lines []filediff.Line
		for _, r := range s.Model.Rows[a:b] {
			if i := r.Line[m.opt.Focus]; i >= 0 {
				lines = append(lines, s.Model.Docs[m.opt.Focus].Lines[i])
			}
		}
		if err := s.Insert(at, lines); err != nil {
			return err
		}
		m.opt.Focus = 3
		m.followCursor()
		return nil
	}
	if m.opt.Layout == '7' && key != "m" && key != "d" {
		return fmt.Errorf("use x m to take the original merge")
	}
	sources := map[string][]int{"m": {0}, "j": {1}, "k": {2}, "b": {0}, "J": {1, 2}, "K": {2, 1}, "d": {}}
	if err := s.Take(a, b, sources[key]...); err != nil {
		return err
	}
	m.selectRow(a, false)
	if id >= 0 && m.row != s.Model.Conflicts[id].Start && s.Model.Rows[m.row].Conflict != id {
		m.selectRow(s.Model.Conflicts[id].Start, false)
	}
	return nil
}

func (gui *Gui) mergeKey(k gocui.Key) error {
	m := gui.merge
	if m.menu != "" {
		return gui.mergeMenuKey(k)
	}
	if m.file == nil {
		path, back, err := m.list.Key(k)
		if err != nil {
			return err
		}
		if back {
			return gui.exitMerge()
		}
		if path != "" {
			return gui.openReviewFile(path)
		}
		return nil
	}
	name, key, mod := k.KeyName(), k.Str(), k.Mod()
	if name == gocui.KeyEsc {
		switch {
		case (m.text || m.edit) && m.readers[m.opt.Focus].Selected():
			e := m.readers[m.opt.Focus]
			e.MoveTo(e.Caret().Cursor, false)
		case m.edit:
			m.edit = false
		case m.anchor != m.row:
			m.anchor = m.row
		case m.opt.Layout < 'A':
			m.layout(gui.mergePrefs.layout)
		case m.session.Buffer.Modified():
			m.show("leave")
		default:
			return gui.exitMerge()
		}
		return nil
	}
	if mod&gocui.ModCtrl != 0 {
		switch key {
		case "s":
			return m.save()
		case "z", "y":
			if !m.file.Work || m.text && !m.edit || !slices.Contains(mergeview.Panes(m.opt.Layout), 3) {
				return nil
			}
			if key == "y" || mod&gocui.ModShift != 0 {
				m.session.Redo()
			} else {
				m.session.Undo()
			}
			m.opt.Focus = 3
			m.followCursor()
			id := m.session.Model.Rows[m.row].Conflict
			if id >= 0 && m.session.Model.Conflicts[id].Unresolved {
				m.selectConflict(id)
			}
			return nil
		}
	}
	if mod&gocui.ModAlt != 0 {
		switch key {
		case "[", "]":
			m.navigate(map[string]int{"[": -1, "]": 1}[key], "")
			return nil
		case "b":
			m.block()
			return nil
		case "j", "k":
			return m.take(key)
		case "x":
			if m.file.Work && (!m.text || m.edit) && slices.Contains(mergeview.Panes(m.opt.Layout), 3) {
				m.show("take")
			}
			return nil
		}
	}
	if !m.edit {
		switch name {
		case gocui.KeyF6:
			m.focusNext(mod&gocui.ModShift != 0)
			return nil
		case gocui.KeyEnter:
			if mod&gocui.ModShift != 0 {
				m.show("details")
				return nil
			}
			if m.opt.Focus != 3 || !m.file.Work {
				return fmt.Errorf("only Work is editable")
			}
			if id := m.session.Model.Rows[m.row].Conflict; id >= 0 && m.session.Model.Conflicts[id].Unresolved {
				m.show("take")
				return nil
			}
			m.edit = true
			if !m.text {
				m.placeCursor()
			}
			return nil
		case gocui.KeyTab, gocui.KeyBacktab:
			delta := 1
			if name == gocui.KeyBacktab || mod&gocui.ModShift != 0 {
				delta = -1
			}
			refs := []int{0, 1, 2}
			if m.file.Merge != nil {
				refs = append(refs, 4)
			}
			m.opt.Reference = refs[(slices.Index(refs, m.opt.Reference)+delta+len(refs))%len(refs)]
			return nil
		default: // Row and Text have their own motion keys below.
		}
		if mod == 0 {
			switch key {
			case "\\":
				m.show("layout")
				return nil
			case "r":
				m.show("reference")
				return nil
			case " ":
				m.text = !m.text
				if m.text {
					m.placeCursor()
				}
				return nil
			case "[", "]", "{", "}", "(", ")":
				dir := 1
				if strings.Contains("[{(", key) {
					dir = -1
				}
				scope := ""
				if strings.Contains("{}", key) {
					scope = "all"
				}
				if strings.Contains("()", key) {
					scope = "changes"
				}
				m.navigate(dir, scope)
				return nil
			}
		}
	}
	if m.edit || m.text {
		return gui.mergeTextKey(k)
	}
	if mod&^gocui.ModShift != 0 {
		return nil
	}
	extend := mod&gocui.ModShift != 0 || key == "J" || key == "K"
	switch {
	case name == gocui.KeyArrowDown || key == "j" || key == "J":
		m.selectRow(m.row+1, extend)
	case name == gocui.KeyArrowUp || key == "k" || key == "K":
		m.selectRow(m.row-1, extend)
	case name == gocui.KeyPgdn:
		m.selectRow(m.row+max(1, m.opt.Height/3), extend)
	case name == gocui.KeyPgup:
		m.selectRow(m.row-max(1, m.opt.Height/3), extend)
	case name == gocui.KeyHome:
		m.selectRow(0, extend)
	case name == gocui.KeyEnd:
		m.selectRow(len(m.session.Model.Rows)-1, extend)
	case key == "c":
		m.selectConflict(m.session.Model.Rows[m.row].Conflict)
	case key == "b":
		m.block()
	case key == "d" && m.file.Live:
		m.show("external")
	case key == "x" && m.file.Work && slices.Contains(mergeview.Panes(m.opt.Layout), 3):
		m.show("take")
	}
	return nil
}

func (gui *Gui) mergeTextKey(k gocui.Key) error {
	m := gui.merge
	e := m.readers[m.opt.Focus]
	action, _ := classifyEditKey(k)
	if !m.edit && k.Mod() == 0 {
		if op, ok := map[string]editOp{"j": editDown, "k": editUp, "h": editLeft, "l": editRight}[k.Str()]; ok {
			action.op = op
		}
	}
	extend := action.extend
	switch action.op {
	case editCopy:
		gui.copyEditorSelection(e)
		return nil
	case editSelectAll:
		e.SelectAll()
	case editUp:
		e.MoveLines(-1, extend)
	case editDown:
		e.MoveLines(1, extend)
	case editPageUp:
		e.MoveLines(-max(1, m.opt.Height/3), extend)
	case editPageDown:
		e.MoveLines(max(1, m.opt.Height/3), extend)
	case editLeft:
		e.MoveLeft(extend)
	case editRight:
		e.MoveRight(extend)
	case editWordLeft:
		e.MoveWordLeft(extend)
	case editWordRight:
		e.MoveWordRight(extend)
	case editLineStart:
		e.MoveLineStart(extend)
	case editLineEnd:
		e.MoveLineEnd(extend)
	case editDocumentStart:
		e.MoveDocumentStart(extend)
	case editDocumentEnd:
		e.MoveDocumentEnd(extend)
	default:
		if !m.edit {
			return nil
		}
		var change func(*filediff.TextEditor) bool
		switch action.op {
		case editType:
			change = func(e *filediff.TextEditor) bool { return e.Type(action.text) }
		case editPaste:
			text, err := gui.os.PasteFromClipboard()
			if err != nil {
				return err
			}
			change = func(e *filediff.TextEditor) bool { return e.Paste(text) }
		case editCut:
			if gui.copyEditorSelection(e) {
				change = (*filediff.TextEditor).Cut
			}
		default:
			change = map[editOp]func(*filediff.TextEditor) bool{
				editNewLine: (*filediff.TextEditor).NewLine, editIndent: (*filediff.TextEditor).Indent, editUnindent: (*filediff.TextEditor).Unindent,
				editBackspace: (*filediff.TextEditor).Backspace, editDelete: (*filediff.TextEditor).Delete, editBackspaceWord: (*filediff.TextEditor).DeleteWordLeft, editDeleteWord: (*filediff.TextEditor).DeleteWordRight,
			}[action.op]
		}
		if change == nil {
			return nil
		}
		if err := m.session.Edit(change); err != nil {
			return err
		}
	}
	m.followCursor()
	return nil
}

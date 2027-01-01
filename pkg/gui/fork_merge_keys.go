package gui

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeview"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// mergeChoice is an item of a merge editor menu, with the key that picks it.
type mergeChoice struct{ key, label string }

func (m *mergeWorkspace) choices(tr *i18n.TranslationSet, menu string) []mergeChoice {
	switch menu {
	case "external":
		return []mergeChoice{{"m", tr.MergeChoiceOpenExternal}}
	case "final":
		return []mergeChoice{{"m", tr.MergeChoiceMergeCommit}, {"c", tr.MergeChoiceAnotherCommit}, {"w", tr.MergeChoiceWorkingTree}}
	case "leave":
		return []mergeChoice{{"s", tr.WorkingUnsavedSave}, {"d", tr.WorkingUnsavedDiscard}, {"k", tr.WorkingUnsavedCancel}}
	case "take":
		if m.opt.Layout == '7' {
			return []mergeChoice{{"m", tr.MergeChoiceTakeOriginal}, {"d", tr.MergeChoiceDeleteRegion}}
		}
		// Insert is offered with Final focused as well, where it says which input to focus (see take).
		return []mergeChoice{
			{"j", tr.MergeChoiceTakeJ}, {"k", tr.MergeChoiceTakeK}, {"b", tr.MergeChoiceRestoreBase},
			{"J", tr.MergeChoiceJThenK}, {"K", tr.MergeChoiceKThenJ}, {"d", tr.MergeChoiceDeleteRegion},
			{"i", tr.MergeChoiceInsertBefore}, {"a", tr.MergeChoiceInsertAfter},
		}
	case "reference":
		items := []mergeChoice{{"b", tr.MergeChoiceBase}, {"j", tr.MergeChoiceJ}, {"k", tr.MergeChoiceK}}
		if m.file.Merge != nil {
			items = append(items, mergeChoice{"m", tr.MergeChoiceOriginalMerge})
		}
		return items
	case "layout":
		items := []mergeChoice{
			{"h", tr.MergeLayoutHorizontal}, {"H", tr.MergeLayoutHorizontalJK}, {"v", tr.MergeLayoutVertical},
			{"V", tr.MergeLayoutVerticalJK}, {"j", tr.MergeLayoutQuadrants}, {"k", tr.MergeLayoutQuadrantsK},
			{"t", tr.MergeLayoutThreeInputs},
			{"1", tr.MergeLayoutBaseVsJ}, {"2", tr.MergeLayoutBaseVsK}, {"3", tr.MergeLayoutBaseVsFinal},
			{"4", tr.MergeLayoutJVsK}, {"5", tr.MergeLayoutJVsFinal}, {"6", tr.MergeLayoutKVsFinal},
		}
		if m.file.Merge != nil {
			items = append(items, mergeChoice{"7", tr.MergeLayoutMergeVsFinal})
		}
		return append(items, mergeChoice{"r", tr.MergeLayoutResize}, mergeChoice{"0", tr.MergeLayoutRestoreProportions})
	}
	return nil
}

func (m *mergeWorkspace) finalPrompt(tr *i18n.TranslationSet, width int) string {
	names := []string{tr.MergeVersionBase, tr.MergeVersionJ, tr.MergeVersionK, tr.MergeVersionMerge}
	lines := make([]string, 0, len(m.set.Versions))
	for i, v := range m.set.Versions {
		role := fmt.Sprintf("%-6s", names[i])
		lines = append(lines, presentation.MergePromptRow(role, v, width))
	}
	return strings.Join(lines, "\n")
}

func (gui *Gui) openMergeMenu(m *mergeWorkspace, menu string) error {
	tr := gui.c.Tr
	var lines []string
	title := tr.MergeToolTitle
	selected := ""
	switch menu {
	case "final":
		title = tr.MergeCompareTitle
	case "details":
		v := m.file.Versions[m.opt.Focus]
		if m.opt.Layout == '7' && m.opt.Focus == 0 {
			v = m.set.Merge
		}
		if v.Details == "" {
			v.Details = tr.MergeNoCommit
		}
		details := strings.Split(v.Details, "\n")
		for i := range details {
			details[i] = presentation.MergeSafe(details[i])
		}
		gui.c.Alert(presentation.MergeSafe(mergeVersion(v)), strings.Join(details, "\n"))
		return nil
	case "take":
		a, b := m.bounds()
		title = fmt.Sprintf(tr.MergeTakeTitle, b-a)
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
			lines = append(lines, fmt.Sprintf(tr.MergeTakeLines, n, m.opt.Titles[i]))
		}
	case "leave":
		title = tr.WorkingUnsavedTitle
		lines = []string{fmt.Sprintf(tr.WorkingUnsavedPrompt, promptmark.Path(presentation.MergeSafe(m.file.Path)))}
	case "layout":
		title = tr.MergeLayoutTitle
		selected = string(m.opt.Layout)
	case "reference":
		title = tr.MergeReferenceTitle
		selected = []string{"b", "j", "k", "", "m"}[m.opt.Reference]
	}
	opts := types.CreateMenuOptions{Title: title, Prompt: strings.Join(lines, "\n"), HideCancel: menu == "leave"}

	if menu == "final" {
		opts.PromptForWidth = func(width int) string { return m.finalPrompt(tr, width) }
	}
	if menu == "layout" {
		opts.SideTooltipWidth = 19
	}
	for i, choice := range m.choices(tr, menu) {
		if selected == choice.key {
			opts.InitialIndex = i
		}
		var diagram string
		if menu == "layout" {
			diagram = mergeLayoutDiagram(mergeview.Layout(choice.key[0]))
		}
		opts.Items = append(opts.Items, &types.MenuItem{
			Tooltip: diagram,
			Label:   choice.label,
			Keys:    []gocui.Key{gocui.NewKeyRune(rune(choice.key[0]))},
			OnPress: func() error { return mergeError(tr, gui.applyMergeChoice(m, menu, choice.key)) },
		})
	}
	return gui.c.Menu(opts)
}

func (m *mergeWorkspace) show(name string) { m.menu = name }

func (gui *Gui) resizeMerge(k gocui.Key) error {
	m := gui.merge
	name := k.KeyName()

	o := m.opt
	switch name {
	case gocui.KeyEnter, gocui.KeyEsc:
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
	m.msg = fmt.Sprintf(gui.c.Tr.MergeDividerHint, m.divider)
	return nil
}

func (gui *Gui) applyMergeChoice(m *mergeWorkspace, menu, key string) error {
	tr := gui.c.Tr
	if menu == "final" {
		switch key {
		case "c":
			gui.c.Prompt(types.PromptOpts{Title: tr.MergeCompareCommitTitle, FindSuggestionsFunc: gui.compareCommitSuggestions(m.set.Merge.Hash), HandleClose: func() error { return gui.openMergeMenu(m, "final") }, HandleConfirm: func(value string) error {
				hash, err := mergegit.ResolveCommit(strings.TrimSpace(value))
				if err != nil {
					return mergeError(tr, err)
				}
				return mergeError(tr, gui.chooseFinal(m, hash))
			}})
			return nil
		case "w":
			return gui.chooseFinal(m, "Work")
		default:
			return gui.chooseFinal(m, "")
		}
	}
	switch menu {
	case "external":
		if m.session.Buffer.Modified() {
			return mergeview.Refusal{Reason: mergeview.ExternalWithEdits}
		}
		gui.exitMerge()
		return gui.helpers.WorkingTree.OpenMergeTool([]string{m.file.Path})
	case "leave":
		switch key {
		case "s":
			return gui.saveMerge(m, gui.exitMerge)
		case "d":
			gui.exitMerge()
		}
		return nil
	case "take":
		return m.take(key)
	case "reference":
		m.opt.Reference = map[string]int{"b": 0, "j": 1, "k": 2, "m": 4}[key]
	case "layout":
		switch key {
		case "r":
			m.show("resize")
			m.divider = 1
			m.msg = fmt.Sprintf(tr.MergeDividerHint, m.divider)
		case "0":
			delete(m.opt.Proportions, m.opt.Layout)
		default:
			l := mergeview.Layout(key[0])
			if m.review != nil && m.review.MergeFilter != 0 {
				m.review.RememberLayout(l)
			} else if l >= 'A' {
				gui.mergePrefs.layout = l
			}
			m.layout(l)
		}
	}
	return nil
}

func (gui *Gui) chooseFinal(m *mergeWorkspace, final string) error {
	if final != "" || m.set.Versions[3].Hash != m.set.Merge.Hash {
		set, err := mergegit.PrepareReview(m.merge, final)
		if err != nil {
			return err
		}
		m.set = set
	}
	if m.path != "" {
		return gui.FocusMerge(m.set, m.path)
	}
	return controllers.OpenMergeListing(controllers.NewControllerCommon(gui.c, gui), m.set)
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
	m.viewport.Center()
	if !slices.Contains(mergeview.Panes(l), m.opt.Focus) {
		m.opt.Focus = mergeview.Panes(l)[0]
		m.placeCursor()
	}
}

// saveMerge writes Work, and then calls then. A file that changed on disk is asked about first (see
// askMergeChanged), and then is called only when the edits were written.
func (gui *Gui) saveMerge(m *mergeWorkspace, then func()) error {
	if !m.file.Work {
		return mergeview.Refusal{Reason: mergeview.FinalCommitEdit}
	}
	if !m.session.Buffer.Modified() {
		return mergeview.Refusal{Reason: mergeview.NothingToSave}
	}
	return gui.writeMerge(m, false, then)
}

// writeMerge writes Work. overwrite skips the comparison with the file on disk, which the user chose
// to overwrite. The index is compared either way.
func (gui *Gui) writeMerge(m *mergeWorkspace, overwrite bool, then func()) error {
	doc := m.session.Buffer.Document()
	save := m.file.Save
	if overwrite {
		save = m.file.SaveOverwriting
	}
	err := save(doc)
	var changed mergegit.Refusal
	if errors.As(err, &changed) && changed.Reason == mergegit.WorkingChanged {
		gui.askMergeChanged(m, then)
		return nil
	}
	if err != nil {
		return err
	}
	m.session.Buffer.MarkSaved()
	m.refresh = true
	m.msg = gui.c.Tr.MergeSaved
	then()
	return nil
}

// askMergeChanged asks what to do when the working file changed on disk since it was read, as the
// built-in view does (see askSideChanged in controllers/fork_working_file_edit.go): overwrite it with
// the edits, reload it and lose the edits, or keep editing. Escape keeps editing too.
func (gui *Gui) askMergeChanged(m *mergeWorkspace, then func()) {
	tr := gui.c.Tr
	err := gui.c.Menu(types.CreateMenuOptions{
		Title:  tr.WorkingChangedTitle,
		Prompt: fmt.Sprintf(tr.WorkingChangedPrompt, sentence(tr.WorkingSideWorkingFile)),
		Items: []*types.MenuItem{
			{Label: tr.WorkingChangedOverwrite, OnPress: func() error {
				return mergeError(tr, gui.writeMerge(m, true, then))
			}},
			{Label: tr.WorkingChangedReload, OnPress: func() error {
				gui.reloadMerge(m)
				return nil
			}},
			{Label: tr.WorkingChangedCancel, OnPress: func() error { return nil }},
		},
	})
	if err != nil {
		gui.c.Log.Error(err)
	}
}

// takeRefusal is why changes can't be taken now, or nil when they can.
func (m *mergeWorkspace) takeRefusal() error {
	switch {
	case !m.file.Work:
		return mergeview.Refusal{Reason: mergeview.FinalCommitTake}
	case m.text && !m.edit:
		return mergeview.Refusal{Reason: mergeview.TakeInText}
	case !slices.Contains(mergeview.Panes(m.opt.Layout), 3):
		return mergeview.Refusal{Reason: mergeview.NoFinalPane}
	}
	return nil
}

// showTake opens the menu that takes changes, or says why they can't be taken.
func (m *mergeWorkspace) showTake() error {
	if err := m.takeRefusal(); err != nil {
		return err
	}
	m.show("take")
	return nil
}

func (m *mergeWorkspace) take(key string) error {
	if err := m.takeRefusal(); err != nil {
		return err
	}
	a, b := m.bounds()
	s := m.session
	if m.edit {
		start, end, selected := s.Editor.Caret().Range()
		if selected {
			if start.Offset != 0 || end.Offset != 0 {
				return mergeview.Refusal{Reason: mergeview.PartialLine}
			}
			a = s.Model.RowForLine(3, start.Line)
			b = s.Model.RowForLine(3, end.Line-1) + 1
		}
	}
	id := s.Model.Rows[a].Conflict
	if key == "i" || key == "a" {
		if m.opt.Focus == 3 {
			return mergeview.Refusal{Reason: mergeview.FocusToInsert}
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
		return mergeview.Refusal{Reason: mergeview.OnlyMergeTake}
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
	if m.menu == "resize" {
		return gui.resizeMerge(k)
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
			layout := gui.mergePrefs.layout
			if m.review != nil && m.review.FilterMulti != 0 {
				layout = m.review.FilterMulti
			}
			m.layout(layout)
		case m.session.Buffer.Modified():
			m.show("leave")
		// Fork: a review of a single file has no list to go back to, so leaving it is confirmed.
		case m.set != nil && gui.reviewListing(m.set) == nil:
			controllers.ConfirmLeaveMergeReview(controllers.NewControllerCommon(gui.c, gui), m.set.Merge, gui.exitMerge)
		default:
			gui.exitMerge()
			return nil
		}
		return nil
	}
	if mod&gocui.ModCtrl != 0 {
		switch key {
		case "s":
			return gui.saveMerge(m, func() {})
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
			gui.navigateMerge(m, map[string]int{"[": -1, "]": 1}[key], "")
			return nil
		case "b":
			m.block()
			return nil
		case "j", "k":
			return m.take(key)
		case "x":
			return m.showTake()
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
			if m.opt.Focus != 3 {
				return mergeview.Refusal{Reason: mergeview.OnlyFinalEditable}
			}
			if !m.file.Work {
				return mergeview.Refusal{Reason: mergeview.FinalCommitEdit}
			}
			if id := m.session.Model.Rows[m.row].Conflict; id >= 0 && m.session.Model.Conflicts[id].Unresolved {
				return m.showTake()
			}
			m.edit = true
			if !m.text {
				m.placeCursor()
			}
			return nil
		default: // Row and Text have their own motion keys below. Tab keeps the reference (r chooses it).
		}
		if mod == 0 {
			switch key {
			case "\\":
				m.show("layout")
				return nil
			case "r":
				m.show("reference")
				return nil
			case "x":
				return m.showTake()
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
				gui.navigateMerge(m, dir, scope)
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
	case key == "-" || key == "+" || key == "=":
		return controllers.NewControllerCommon(gui.c, gui).CycleScreenMode(key != "-")
	case key == "c":
		m.selectConflict(m.session.Model.Rows[m.row].Conflict)
	case key == "b":
		m.block()
	case key == "e" && m.file.Live:
		m.show("external")
	}
	return nil
}

func (gui *Gui) mergeTextKey(k gocui.Key) error {
	m := gui.merge
	// Fork: Ctrl+PageUp and Ctrl+PageDown are the tab keys, so they do nothing while only reading
	// (fork_working_file_tabs.go). Editing keeps its paging.
	if !m.edit && k.Mod()&gocui.ModCtrl != 0 && (k.KeyName() == gocui.KeyPgup || k.KeyName() == gocui.KeyPgdn) {
		return nil
	}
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

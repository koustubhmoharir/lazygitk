package gui

import (
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeview"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

func mergeTrial(t *testing.T) *Gui {
	t.Helper()
	f := &mergegit.File{Path: "example.go", Work: true, Live: true}
	for i, s := range []string{"first\nbase\nlast\n", "first\nj\nlast\n", "first\nk\nlast\n", "first\n<<<<<<< J\nj\n=======\nk\n>>>>>>> K\nlast\n"} {
		f.Docs[i] = filediff.NewDocument(s)
	}
	model, err := mergeview.NewModel(f.Docs, true, 7)
	if err != nil {
		t.Fatal(err)
	}
	m := &mergeWorkspace{file: f, session: mergeview.NewSession(model, 4), opt: mergeview.RenderOptions{Focus: 3, Layout: 'h', Proportions: map[mergeview.Layout][3]int{}}}
	for i := range 3 {
		m.readers[i] = filediff.NewTextEditor(filediff.NewBuffer(f.Docs[i]), 4)
	}
	m.readers[3] = m.session.Editor
	m.selectConflict(0)
	return &Gui{merge: m, mergePrefs: mergePreferences{layout: 'h', proportions: m.opt.Proportions}, c: &helpers.HelperCommon{Common: common.NewDummyCommon()}}
}

func TestMergeWorkspaceFocusAndMouse(t *testing.T) {
	gui := mergeTrial(t)
	m := gui.merge
	m.drawFile(gui.c.Tr, 120, 30)
	// Drag the upper horizontal divider, then select J by clicking its text.
	if err := gui.mergeMouse(gocui.ViewMouseBindingOpts{Key: gocui.MouseLeft, X: 25, Y: 7}, 0); err != nil {
		t.Fatal(err)
	}
	if err := gui.mergeMouse(gocui.ViewMouseBindingOpts{Key: gocui.MouseLeft, X: 25, Y: 9}, gocui.ModMotion); err != nil {
		t.Fatal(err)
	}
	if p := m.opt.Proportions['h']; p[0] != 30 {
		t.Fatalf("resize %v", p)
	}
	m.drawFile(gui.c.Tr, 120, 30)
	if err := gui.mergeMouse(gocui.ViewMouseBindingOpts{Key: gocui.MouseLeft, X: 9, Y: 11}, 0); err != nil {
		t.Fatal(err)
	}
	if m.opt.Focus != 1 || m.row != 1 {
		t.Fatalf("focus %d row %d", m.opt.Focus, m.row)
	}
	if err := gui.mergeKey(gocui.NewKeyName(gocui.KeyEnter)); err == nil || m.edit {
		t.Fatal("edited J")
	}
	if err := gui.applyMergeChoice(m, "reference", "k"); err != nil {
		t.Fatal(err)
	}
	for _, k := range []gocui.Key{gocui.NewKeyName(gocui.KeyF6), gocui.NewKeyName(gocui.KeyF6), gocui.NewKeyStrMod("j", gocui.ModAlt), gocui.NewKeyName(gocui.KeyEnter), gocui.NewKeyRune('x')} {
		if err := gui.mergeKey(k); err != nil {
			t.Fatal(err)
		}
	}
	if m.opt.Focus != 3 || m.opt.Reference != 2 || m.row != 1 || !m.edit || m.session.Buffer.Document().Content() != "first\nxj\nlast\n" {
		t.Fatalf("unexpected state %d %d %d %q", m.opt.Focus, m.opt.Reference, m.row, m.session.Buffer.Document().Content())
	}
	if err := gui.mergeKey(gocui.NewKeyStrMod("k", gocui.ModAlt)); err != nil {
		t.Fatal(err)
	}
	if !m.edit || !strings.Contains(m.session.Buffer.Document().Content(), "\nk\n") {
		t.Fatal("Alt+K did not take K in Edit")
	}
}

func TestMergeWorkspaceLayoutsKeepWork(t *testing.T) {
	gui := mergeTrial(t)
	m := gui.merge
	if err := m.take("k"); err != nil {
		t.Fatal(err)
	}
	m.opt.Reference = 1
	for _, layout := range "vVhHjkt123456" {
		if err := gui.mergeKey(gocui.NewKeyRune('\\')); err != nil {
			t.Fatal(err)
		}
		m.menu = ""
		if err := gui.applyMergeChoice(m, "layout", string(layout)); err != nil {
			t.Fatal(err)
		}
		m.drawFile(gui.c.Tr, 100, 35)
		if m.opt.Layout != mergeview.Layout(layout) || m.opt.Reference != 1 || m.row != 1 || !m.session.Buffer.Modified() {
			t.Fatalf("lost state on %c", layout)
		}
	}
	if err := gui.mergeKey(gocui.NewKeyName(gocui.KeyEsc)); err != nil {
		t.Fatal(err)
	}
	if m.opt.Layout != 't' {
		t.Fatal("lost last multi-pane layout")
	}
	if err := gui.mergeKey(gocui.NewKeyName(gocui.KeyEsc)); err != nil {
		t.Fatal(err)
	}
	if m.menu != "leave" {
		t.Fatal("missing unsaved changes guard")
	}
}

func TestMergeUsesDiffPaletteAndKeepsBlankEOFEditable(t *testing.T) {
	gui := mergeTrial(t)
	m := gui.merge
	m.path = m.file.Path
	m.opt.Layout = 'H'
	m.opt.Viewport = &m.viewport
	m.setColors(darkTrueColor, (&fakeClock{}).hooks())
	rendered := m.drawFile(gui.c.Tr, 100, 22)
	removed := forkDiffBackgrounds(darkTrueColor).removed
	if !strings.Contains(rendered, strings.TrimPrefix(removed, "\x1b[")) {
		t.Fatal("inline deletion missing diff background")
	}
	if err := m.take("j"); err != nil {
		t.Fatal(err)
	}
	m.edit = true
	m.session.Editor.MoveTo(filediff.Position{Line: len(m.session.Model.Docs[3].Lines)}, false)
	m.followCursor()
	m.drawFile(gui.c.Tr, 100, 22)
	if !m.frame.HasCursor {
		t.Fatal("missing editable EOF cursor")
	}
}

func TestMergeFinalPromptFitsSubject(t *testing.T) {
	m := &mergeWorkspace{set: &mergegit.ReviewSet{}}
	for i := range m.set.Versions {
		m.set.Versions[i] = mergegit.Version{Hash: "123456789", Branch: "topic", Details: "hash\n" + strings.Repeat("界", 60) + "\nAuthor"}
	}
	for _, width := range []int{32, 64, 88} {
		lines := strings.Split(promptmark.Strip(m.finalPrompt(i18n.EnglishTranslationSet(), width)), "\n")
		if len(lines) != 4 {
			t.Fatal(lines)
		}
		for _, line := range lines {
			if utils.StringWidth(line) > width || !strings.HasSuffix(line, "…") || !strings.Contains(line, "12345678 topic") {
				t.Fatalf("width %d: %q", width, line)
			}
		}
	}
}

func TestMergeTabKeepsReferenceAndResizeMovesDivider(t *testing.T) {
	gui := mergeTrial(t)
	m := gui.merge
	m.drawFile(gui.c.Tr, 120, 30)
	reference := m.opt.Reference
	for _, k := range []gocui.Key{gocui.NewKeyName(gocui.KeyTab), gocui.NewKeyName(gocui.KeyBacktab)} {
		if err := gui.mergeKey(k); err != nil {
			t.Fatal(err)
		}
		if m.opt.Reference != reference {
			t.Fatalf("Tab changed the reference from %d to %d", reference, m.opt.Reference)
		}
	}
	// Reading in Text, Tab changes neither the reference nor the file.
	m.text = true
	before := m.session.Buffer.UndoDepth()
	if err := gui.mergeKey(gocui.NewKeyName(gocui.KeyTab)); err != nil {
		t.Fatal(err)
	}
	if m.opt.Reference != reference || m.session.Buffer.UndoDepth() != before {
		t.Fatal("Tab changed the reference or the text while reading")
	}
	m.text = false
	// r chooses the reference, and Tab still moves between the dividers while resizing.
	m.show("resize")
	m.divider = 1
	if err := gui.mergeKey(gocui.NewKeyName(gocui.KeyTab)); err != nil {
		t.Fatal(err)
	}
	if m.divider != 2 {
		t.Fatalf("Tab in resize selected divider %d, want 2", m.divider)
	}
}

func TestMergeCtrlPageKeysDoNothingWhileReading(t *testing.T) {
	gui := mergeTrial(t)
	m := gui.merge
	m.drawFile(gui.c.Tr, 120, 30)
	m.text = true
	editor := m.readers[m.opt.Focus]
	start := editor.Caret().Cursor
	for _, name := range []gocui.KeyName{gocui.KeyPgup, gocui.KeyPgdn} {
		if err := gui.mergeKey(gocui.NewKey(name, "", gocui.ModCtrl)); err != nil {
			t.Fatal(err)
		}
		if editor.Caret().Cursor != start || m.edit {
			t.Fatalf("Ctrl+%v moved the reading cursor or began an edit", name)
		}
	}
	// Editing keeps paging with them.
	m.edit = true
	if err := gui.mergeKey(gocui.NewKey(gocui.KeyPgdn, "", gocui.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	if editor.Caret().Cursor == start {
		t.Fatal("Ctrl+PageDown did not page while editing")
	}
}

// The tokens of a line with a broken byte are found by their place in the line as it is drawn, and the bytes that
// are edited stay as they are.
func TestMergeColoursOfALineWithBrokenBytes(t *testing.T) {
	const line = "s := \"a\xffb\xe4\xb8\" + 12 // \xff end"
	f := &mergegit.File{Path: "a.go", Work: true}
	for i := range f.Docs {
		f.Docs[i] = filediff.NewDocument(line + "\n")
	}
	model, err := mergeview.NewModel(f.Docs, false, 7)
	if err != nil {
		t.Fatal(err)
	}
	m := &mergeWorkspace{path: "a.go", file: f, session: mergeview.NewSession(model, 4)}
	m.setColors(darkTrueColor, (&fakeClock{}).hooks())
	shown := string([]rune(line))
	for range 2 {
		for offset := range len(line) {
			want := newTokenCursor(m.colors.versions[3].tokensOf(0, line, "\n"))
			if got := m.colors.typeAt(3, 0, offset); got != want.typeAt(len(string([]rune(line[:offset])))) {
				t.Fatalf("%q at %d is %v", line, offset, got)
			}
		}
		if number := m.colors.typeAt(3, 0, strings.Index(line, "12")); number != chroma.LiteralNumberInteger {
			t.Fatalf("the number is %v", number)
		}
	}
	if text := strings.Join(tokensText(m.colors.versions[3].tokensOf(0, line, "\n"), shown), ""); text != shown {
		t.Fatalf("the tokens are of %q", text)
	}
	if got := m.session.Buffer.Document().Content(); got != line+"\n" {
		t.Fatalf("the text became %q", got)
	}
}

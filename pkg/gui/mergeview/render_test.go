package mergeview

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

func TestRenderAlignmentAndSafeText(t *testing.T) {
	m := &Model{Docs: [4]filediff.Document{filediff.NewDocument("base\n"), filediff.NewDocument("abcdefghijk\nnext\n"), filediff.NewDocument("x\ny\n"), filediff.NewDocument("z\nend\n")}, Rows: []Row{{Line: [4]int{0, 0, 0, 0}, Conflict: -1}, {Line: [4]int{-1, 1, 1, 1}, Conflict: -1}}}
	f := Render(m, RenderOptions{Width: 20, Height: 8, Layout: '4', ActiveRow: 0})
	var j, k int = -1, -1
	for y, row := range f.Hits {
		for _, h := range row {
			if h.Row == 1 && h.Pane == 1 && j < 0 {
				j = y
			}
			if h.Row == 1 && h.Pane == 2 && k < 0 {
				k = y
			}
		}
	}
	if j < 0 || j != k {
		t.Fatalf("next row is not aligned: J=%d K=%d", j, k)
	}
	m.Docs[1] = filediff.NewDocument("\x1b[999m\n")
	f = Render(m, RenderOptions{Width: 20, Height: 8, Layout: '4', ActiveRow: -1})
	if strings.Contains(f.Text, "\x1b[999m") {
		t.Fatal("file control sequence reached terminal")
	}
}

func TestRenderLayoutsAndReference(t *testing.T) {
	m, err := NewModel(modelDocs("timeout = 30\n", "timeout = 60\n", "timeout = 40\n", "timeout = 60\n"), false, 7)
	if err != nil {
		t.Fatal(err)
	}
	opt := RenderOptions{Width: 120, Height: 32, Focus: 3, TabWidth: 4, Reference: 1}
	for _, layout := range "hHvVjkt123456" {
		opt.Layout = Layout(layout)
		f := Render(m, opt)
		if len(f.Hits) != 32 {
			t.Fatalf("%c: wrong height", layout)
		}
		seen := map[int]bool{}
		for _, line := range f.Hits {
			for _, hit := range line {
				if hit.Row >= 0 {
					seen[hit.Pane] = true
				}
			}
		}
		for _, p := range Panes(opt.Layout) {
			if !seen[p] {
				t.Fatalf("%c: missing pane %d", layout, p)
			}
		}
		if layout == 'H' || layout == 'V' {
			if !strings.Contains(f.Text, "−") {
				t.Fatal("no inline removals")
			}
		}
	}
	opt.Layout = 'h'
	againstJ := Render(m, opt)
	opt.Reference = 2
	againstK := Render(m, opt)
	if againstJ.Text == againstK.Text {
		t.Fatal("Final highlight did not change")
	}
}

func TestRenderCursorAndGraphemes(t *testing.T) {
	m, _ := NewModel(modelDocs("", "", "", "界\t👩‍💻\n"), false, 0)
	opt := RenderOptions{Width: 80, Height: 16, Layout: '3', Focus: 3, TabWidth: 4, Caret: &filediff.Caret{Cursor: filediff.Position{Offset: 4}}}
	f := Render(m, opt)
	if !f.HasCursor || f.Hits[f.CursorY][f.CursorX].Column != 4 || !strings.Contains(f.Text, "👩‍💻") {
		t.Fatal("lost grapheme position")
	}
	opt.Caret.Cursor = filediff.Position{Line: 1}
	f = Render(m, opt)
	if !f.HasCursor {
		t.Fatal("no EOF cursor")
	}
}

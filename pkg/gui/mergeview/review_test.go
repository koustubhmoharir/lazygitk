package mergeview

import (
	"strings"
	"testing"

	"github.com/rivo/uniseg"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
)

func TestReviewNavigationAndFilters(t *testing.T) {
	r := NewReview(&mergegit.ReviewSet{Files: []mergegit.Entry{
		{Path: "one.go", Status: "MMJ", Both: true},
		{Path: "two.txt", Status: "A-K", Novel: true, Since: true, Remerge: true},
	}})
	draw := r.Draw(100, 10)
	if !strings.Contains(draw, "J K F") || !strings.Contains(draw, "> MMJ one.go") || r.Click(5) != "one.go" {
		t.Fatalf("unexpected view: %q", draw)
	}
	if _, _, err := r.Key(gocui.NewKeyRune('j')); err != nil {
		t.Fatal(err)
	}
	path, back, err := r.Key(gocui.NewKeyName(gocui.KeyEnter))
	if path != "two.txt" || back || err != nil {
		t.Fatalf("selection: %q %v %v", path, back, err)
	}
	for _, tc := range []struct{ name, path string }{{"Both", "one.go"}, {"Novel", "two.txt"}, {"Since", "two.txt"}, {"Remerge", "two.txt"}, {"All", "one.go"}} {
		if _, _, err := r.Key(gocui.NewKeyName(gocui.KeyTab)); err != nil {
			t.Fatal(err)
		}
		draw = r.Draw(100, 10)
		if !strings.Contains(draw, "Filter: "+tc.name) || r.Click(5) != tc.path {
			t.Fatalf("filter %s: %q", tc.name, draw)
		}
	}
	if _, _, err := r.Key(gocui.NewKeyStrMod("j", gocui.ModCtrl)); err != nil {
		t.Fatal(err)
	}
	path, _, _ = r.Key(gocui.NewKeyName(gocui.KeyEnter))
	if path != "one.go" {
		t.Fatal("modified key moved selection")
	}
	_, back, _ = r.Key(gocui.NewKeyName(gocui.KeyEsc))
	if !back {
		t.Fatal("escape did not go back")
	}
}

func TestReviewGlobAndSanitization(t *testing.T) {
	r := NewReview(&mergegit.ReviewSet{Files: []mergegit.Entry{{Path: "a.go", Status: "M-J"}, {Path: "b\x1b.txt", Status: "A-K"}}})
	if strings.Contains(r.Draw(100, 10), "\x1b") {
		t.Fatal("control character passed through")
	}
	if _, _, err := r.Key(gocui.NewKeyRune('/')); err != nil {
		t.Fatal(err)
	}
	r.Paste("*.go")
	if _, _, err := r.Key(gocui.NewKeyName(gocui.KeyEnter)); err != nil {
		t.Fatal(err)
	}
	if s := r.Draw(100, 10); !strings.Contains(s, "a.go") || strings.Contains(s, ".txt") {
		t.Fatalf("glob: %q", s)
	}
	if _, _, err := r.Key(gocui.NewKeyRune('/')); err != nil {
		t.Fatal(err)
	}
	r.Paste("[")
	_, _, err := r.Key(gocui.NewKeyName(gocui.KeyEnter))
	if err == nil || !r.editing {
		t.Fatal("invalid glob must stay editable")
	}
	if _, _, err := r.Key(gocui.NewKeyName(gocui.KeyBackspace)); err != nil {
		t.Fatal(err)
	}
	_, _, err = r.Key(gocui.NewKeyName(gocui.KeyEnter))
	if err != nil {
		t.Fatal(err)
	}
}

func TestReviewGlobDraft(t *testing.T) {
	r := NewReview(&mergegit.ReviewSet{Files: []mergegit.Entry{{Path: "a.go"}, {Path: "b.txt"}}})
	if _, _, err := r.Key(gocui.NewKeyRune('/')); err != nil {
		t.Fatal(err)
	}
	r.Paste("*.go")
	if s := r.Draw(100, 10); !strings.Contains(s, "*.go▏") || !strings.Contains(s, "b.txt") {
		t.Fatalf("draft: %q", s)
	}
	if _, _, err := r.Key(gocui.NewKeyName(gocui.KeyEnter)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.Key(gocui.NewKeyRune('/')); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.Key(gocui.NewKeyName(gocui.KeyArrowLeft)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.Key(gocui.NewKeyStrMod("X", gocui.ModShift)); err != nil {
		t.Fatal(err)
	}
	if s := r.Draw(100, 10); !strings.Contains(s, "*.gX▏o") {
		t.Fatalf("cursor: %q", s)
	}
	if _, _, err := r.Key(gocui.NewKeyName(gocui.KeyEsc)); err != nil {
		t.Fatal(err)
	}
	if s := r.Draw(100, 10); !strings.Contains(s, "a.go") || strings.Contains(s, "b.txt") || strings.Contains(s, "X") {
		t.Fatalf("cancel: %q", s)
	}
	if _, _, err := r.Key(gocui.NewKeyRune('/')); err != nil {
		t.Fatal(err)
	}
	r.Paste("[")
	_, _, err := r.Key(gocui.NewKeyName(gocui.KeyEnter))
	if err == nil {
		t.Fatal("invalid pattern accepted")
	}
	if s := r.Draw(100, 10); !strings.Contains(s, "a.go") || strings.Contains(s, "b.txt") {
		t.Fatalf("committed filter lost: %q", s)
	}
	if _, _, err := r.Key(gocui.NewKeyName(gocui.KeyEsc)); err != nil {
		t.Fatal(err)
	}
}

func TestReviewDisplayWidthAndEmpty(t *testing.T) {
	r := NewReview(&mergegit.ReviewSet{Files: []mergegit.Entry{{Path: "界界界", Status: "MMJ"}}})
	for _, line := range strings.Split(r.Draw(9, 10), "\n") {
		if uniseg.StringWidth(line) > 9 {
			t.Fatalf("line exceeds width: %q", line)
		}
	}
	if _, _, err := r.Key(gocui.NewKeyRune('/')); err != nil {
		t.Fatal(err)
	}
	r.Paste("*.go")
	if _, _, err := r.Key(gocui.NewKeyName(gocui.KeyEnter)); err != nil {
		t.Fatal(err)
	}
	if s := r.Draw(100, 10); !strings.Contains(s, "No matching files") || r.Click(5) != "" {
		t.Fatalf("empty view: %q", s)
	}
}

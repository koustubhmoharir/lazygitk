package gui

import (
	"reflect"
	"testing"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

func TestHintLayoutColumnsAndOverflow(t *testing.T) {
	infos := []bindingInfo{{key: "<c-s>", description: "保存"}, {key: "x", description: "Long action"}}
	more := bindingInfo{key: "?"}
	line := layoutHints("", infos, 14, &more)
	if got := utils.Decolorise(line.text); got != "Ctrl+S 保存  …" {
		t.Fatalf("text: %q", got)
	}
	if len(line.spans) != 2 || line.spans[0].start != 0 || line.spans[0].end != 11 || line.spans[1].start != 13 {
		t.Fatalf("spans: %+v", line.spans)
	}
}

func TestHintKeyLabels(t *testing.T) {
	for input, want := range map[string]string{
		"<enter>":   "Enter",
		"<esc>":     "Esc",
		"<a-x>":     "Alt+X",
		"<s-enter>": "Shift+Enter",
		"<f10>":     "F10", "v f": "v f",
		"<": "<", ">": ">", "-": "-", "+": "+",
		"<ctrl+alt+d>": "Ctrl+Alt+D",
		"<delete>":     "Delete",
	} {
		if got := humanHintKey(input); got != want {
			t.Errorf("%q: got %q want %q", input, got, want)
		}
	}
}

func TestHintAliasesAndNarrowOverflow(t *testing.T) {
	infos := []bindingInfo{{key: "a", aliases: []string{"b"}, description: "One"}, {key: "c", description: "Two"}}
	for _, tc := range []struct {
		width int
		want  string
	}{{1, "…"}, {13, "a One  c Two"}, {16, "a, b One  c Two"}} {
		line := layoutHints("", infos, tc.width, nil)
		if got := utils.Decolorise(line.text); got != tc.want {
			t.Errorf("width %d: %q", tc.width, got)
		}
	}
	line := layoutHints("Review mode", nil, 5, nil)
	if got := utils.Decolorise(line.text); got == "" || utils.StringWidth(got) > 5 {
		t.Errorf("clipped mode: %q", got)
	}
}

func TestHintButtonRGB(t *testing.T) {
	bg := color.Rgb(0x4c, 0x56, 0x6a)
	for _, tc := range []struct {
		got any
		fg  color.RGBColor
	}{{hintKeyStyle.Style, color.Rgb(0xeb, 0xcb, 0x8b)}, {hintLabelStyle.Style, color.Rgb(0xec, 0xef, 0xf4)}} {
		want := color.NewRGBStyle(tc.fg, bg).SetOpts(color.Opts{})
		if !reflect.DeepEqual(tc.got, want) {
			t.Errorf("style: %#v, want %#v", tc.got, want)
		}
	}
}

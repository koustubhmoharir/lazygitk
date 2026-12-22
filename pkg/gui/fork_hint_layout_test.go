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
	line := darkHintPalette.layoutHints("", infos, 14, &more)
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
		line := darkHintPalette.layoutHints("", infos, tc.width, nil)
		if got := utils.Decolorise(line.text); got != tc.want {
			t.Errorf("width %d: %q", tc.width, got)
		}
	}
	line := darkHintPalette.layoutHints("Review mode", nil, 5, nil)
	if got := utils.Decolorise(line.text); got == "" || utils.StringWidth(got) > 5 {
		t.Errorf("clipped mode: %q", got)
	}
}

func TestHintButtonRGB(t *testing.T) {
	for _, tc := range []struct {
		palette        hintPalette
		bg, key, label color.RGBColor
	}{
		{darkHintPalette, color.Rgb(0x34, 0x3c, 0x49), color.Rgb(0xe0, 0xbe, 0x7e), color.Rgb(0xd8, 0xde, 0xe9)},
		{lightHintPalette, color.Rgb(0xde, 0xe4, 0xed), color.Rgb(0x80, 0x50, 0x0b), color.Rgb(0x37, 0x41, 0x51)},
	} {
		for _, pair := range []struct {
			got any
			fg  color.RGBColor
		}{{tc.palette.key.Style, tc.key}, {tc.palette.label.Style, tc.label}} {
			want := color.NewRGBStyle(pair.fg, tc.bg).SetOpts(color.Opts{})
			if !reflect.DeepEqual(pair.got, want) {
				t.Errorf("style: %#v, want %#v", pair.got, want)
			}
		}
	}
}

package gui

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/jesseduffield/lazygit/pkg/gui/mergeview"
)

func TestMergeLayoutDiagram(t *testing.T) {
	ansi := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	for layout, letters := range map[mergeview.Layout]string{'h': "BJKF", 'H': "JKF", 'v': "JBKF", 'V': "JFK", 'j': "BJKF", 'k': "BKJF", 't': "JBKF", '1': "BJ", '2': "BK", '3': "BF", '4': "JK", '5': "JF", '6': "KF", '7': "MF"} {
		t.Run(string(layout), func(t *testing.T) {
			raw := mergeLayoutDiagram(layout)
			diagram := ansi.ReplaceAllString(raw, "")
			var got strings.Builder
			lines := strings.Split(diagram, "\n")
			if len(lines) > 9 {
				t.Fatalf("too many lines: %d", len(lines))
			}
			for _, line := range lines {
				if utf8.RuneCountInString(line) > 25 {
					t.Fatalf("line too wide: %q", line)
				}
				for _, r := range line {
					if strings.ContainsRune("BJKFM", r) {
						got.WriteRune(r)
					}
				}
			}
			if got.String() != letters {
				t.Errorf("letters = %q, want %q", got.String(), letters)
			}
		})
	}
	if got := mergeLayoutDiagram('x'); got != "" {
		t.Errorf("unknown layout = %q", got)
	}
}

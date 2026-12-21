package gui

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gui/mergeview"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
)

// mergeLayoutDiagram depicts the default arrangement, independent of resizing.
func mergeLayoutDiagram(layout mergeview.Layout) string {
	diagrams := map[mergeview.Layout]string{
		'h': "┌───────────┐\n│     B     │\n├─────┬─────┤\n│  J  │  K  │\n├─────┴─────┤\n│     F     │\n└───────────┘",
		'H': "┌─────┬─────┐\n│  J  │  K  │\n│     │     │\n├─────┴─────┤\n│           │\n│     F     │\n└───────────┘",
		'v': "┌───┬───┬───┐\n│   │ J │   │\n│   ├───┤   │\n│ B │ K │ F │\n│   │   │   │\n│   │   │   │\n└───┴───┴───┘",
		'V': "┌─────┬─────┐\n│  J  │     │\n│     │     │\n├─────┤  F  │\n│  K  │     │\n│     │     │\n└─────┴─────┘",
		'j': "┌─────┬─────┐\n│     │     │\n│  B  │  J  │\n├─────┼─────┤\n│     │     │\n│  K  │  F  │\n└─────┴─────┘",
		'k': "┌─────┬─────┐\n│     │     │\n│  B  │  K  │\n├─────┼─────┤\n│     │     │\n│  J  │  F  │\n└─────┴─────┘",
		't': "┌───┬───┬───┐\n│ J │ B │ K │\n│   │   │   │\n├───┴───┴───┤\n│           │\n│     F     │\n└───────────┘",
	}
	pairs := map[mergeview.Layout]string{'1': "BJ", '2': "BK", '3': "BF", '4': "JK", '5': "JF", '6': "KF", '7': "MF"}
	diagram := diagrams[layout]
	if pair, ok := pairs[layout]; ok {
		diagram = "┌─────┬─────┐\n│     │     │\n│     │     │\n│  " + pair[:1] + "  │  " + pair[1:] + "  │\n│     │     │\n│     │     │\n└─────┴─────┘"
	}
	colors := map[rune]style.TextStyle{'B': style.FgCyan, 'J': style.FgGreen, 'K': style.FgYellow, 'F': style.FgMagenta, 'M': style.FgBlue}
	var out strings.Builder
	for _, r := range diagram {
		if color, ok := colors[r]; ok {
			out.WriteString(color.Sprint(string(r)))
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

package filediff

import "strings"

// DisplayTabWidth narrows the default stops only when all indentation on
// both sides consists of tabs. Alignment within the body of a line, blank
// lines and a missing side provide no evidence about indentation.
func DisplayTabWidth(configured int, sides ...[]Line) int {
	if configured != 4 {
		return configured
	}
	tabs := false
	for _, lines := range sides {
		for _, line := range lines {
			body := strings.TrimLeft(line.Text, " \t")
			if body == "" {
				continue
			}
			indent := line.Text[:len(line.Text)-len(body)]
			if strings.Contains(indent, " ") {
				return configured
			}
			tabs = tabs || indent != ""
		}
	}
	if tabs {
		return 2
	}
	return configured
}

// DisplayTabWidth is fixed on entry so typing a space cannot reflow the editor.
func (s *EditSession) DisplayTabWidth() int { return s.tabWidth }

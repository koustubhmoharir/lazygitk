package gui

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
)

// Reuse the diff palette and Chroma formatter. The renderer asks for a
// colour per grapheme, so only format each token type once per file.
func (m *mergeWorkspace) setColors(appearance fileHighlightAppearance) {
	bg := forkDiffBackgrounds(appearance)
	sgr := func(s string) string { return strings.TrimSuffix(strings.TrimPrefix(s, "\x1b["), "m") }
	colors := map[string]string{
		"removed-span": "1;" + sgr(bg.removedWord),
		"changed-span": "1;" + sgr(bg.addedWord), "added": sgr(bg.added), "removed": sgr(bg.removed),
		"changed": "33", "unresolved": "1;33", "inline-removed": "9;" + sgr(bg.removed),
		"missing": "2", "header": "1;36", "header-focus": "1;7;36", "gutter": "2", "gutter-conflict": "33",
		"gutter-active": "7;36", "gutter-focus": "1;7;33", "selection": "7", "separator": "2;36",
	}
	m.opt.Style = func(name string) string { return colors[name] }
	formatter := forkFileHighlightFormatter(appearance.trueColor)
	cache := map[chroma.TokenType]string{}
	var high [4]*editHighlight
	for i, d := range m.session.Model.Docs {
		high[i] = newEditHighlight(m.path, d.Lines, appearance)
	}
	m.opt.Syntax = func(pane, line, offset int) string {
		if line < 0 || line >= len(m.session.Model.Docs[pane].Lines) {
			return ""
		}
		lines := m.session.Model.Docs[pane].Lines
		h := high[pane]
		if len(lines) != len(h.lines) || &lines[0] != &h.lines[0] {
			h.carry(lines, h.version+1)
		}
		if h.plain {
			return ""
		}
		l := lines[line]
		for _, tok := range h.tokensOf(line, l.Text, l.Ending) {
			offset -= len(tok.Value)
			if offset < 0 {
				if code, ok := cache[tok.Type]; ok {
					return code
				}
				tok.Value = "!"
				prefix, _, _ := strings.Cut(formatToken(formatter, h.style, tok), "!")
				code := sgr(strings.ReplaceAll(prefix, "m\x1b[", ";"))
				cache[tok.Type] = code
				return code
			}
		}
		return ""
	}
}

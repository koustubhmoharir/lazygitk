package gui

import (
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeview"
)

// mergeColors is the syntax colouring of the merge editor's four versions, which are tokenised as the diff
// editor's two are.
type mergeColors struct {
	path     string
	versions [4]*editHighlight
	pass     *highlightPass
	started  bool

	// cursor is at the last offset that was asked for, of a line of a pane. The renderer asks for the
	// offsets of a line in order. The tokens count a byte that isn't valid UTF-8 as the character that stands
	// for it, so shown is the offset in the text with those characters.
	cursor                    tokenCursor
	pane, line, offset, shown int
}

// Reuse the diff palette and Chroma formatter. The renderer asks for a
// colour per grapheme, so only format each token type once per file.
func (m *mergeWorkspace) setColors(appearance fileHighlightAppearance, hooks highlightPassHooks) {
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
	style := forkFileHighlightStyle(appearance.lightBackground)
	cache := map[chroma.TokenType]string{}
	c := &mergeColors{path: m.path, pass: newHighlightPass(hooks), pane: -1}
	for i, d := range m.session.Model.Docs {
		c.versions[i] = newEditHighlight(m.path, d.Lines, appearance)
	}
	m.colors = c
	m.opt.Syntax = func(pane, line, offset int) string {
		h := c.versions[pane]
		if h.lexer == nil || line < 0 || line >= len(h.lines) {
			return ""
		}
		typ := c.typeAt(pane, line, offset)
		code, ok := cache[typ]
		if !ok {
			prefix, _, _ := strings.Cut(formatToken(formatter, style, chroma.Token{Type: typ, Value: "!"}), "!")
			code = sgr(strings.ReplaceAll(prefix, "m\x1b[", ";"))
			cache[typ] = code
		}
		return code
	}
}

// typeAt returns the type of the token at a byte offset of a line of a pane.
func (c *mergeColors) typeAt(pane, line, offset int) chroma.TokenType {
	l := c.versions[pane].lines[line]
	if c.pane != pane || c.line != line || offset < c.offset {
		c.cursor = newTokenCursor(c.versions[pane].tokensOf(line, l.Text, l.Ending))
		c.pane, c.line, c.offset, c.shown = pane, line, 0, 0
	}
	for _, r := range l.Text[c.offset:offset] {
		c.shown += utf8.RuneLen(r)
	}
	c.offset = offset
	return c.cursor.typeAt(c.shown)
}

// sync brings the colouring to the text that the model has now.
func (c *mergeColors) sync(model *mergeview.Model) {
	c.pane = -1
	lines := make([][]filediff.Line, len(c.versions))
	changed := false
	for i, h := range c.versions {
		lines[i] = model.Docs[i].Lines
		if !sameSlice(h.lines, lines[i]) {
			h.carry(lines[i], h.version+1)
			changed = true
		}
	}
	if changed || !c.started {
		delay := highlightDelay
		if !c.started {
			delay = 0
		}
		c.started = true
		c.pass.changed(highlightSnapshot{path: c.path, lines: lines, raw: true}, delay)
	}
}

// adoptColors takes tokens of a version. The next layout draws them.
func (m *mergeWorkspace) adoptColors(version int, b highlight.Batch) {
	m.colors.versions[version].adopt(b)
}

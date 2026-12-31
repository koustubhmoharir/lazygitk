package gui

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
)

// Fork: a file's content is highlighted with chroma's lexers and styles, and its lines are
// numbered (see types.FileContentTask).

// fileHighlightAppearance is what the highlighting depends on in the terminal.
type fileHighlightAppearance struct {
	// lightBackground selects the Catppuccin Latte style; otherwise Mocha.
	lightBackground bool
	// trueColor selects a formatter for 24-bit colour; otherwise 256 colours.
	trueColor bool
	// Fork: the languages chosen for files, which come before the detection (see highlight.ForFile). It is a
	// pointer, so that a change of choice is a change of appearance.
	choices *highlight.Choices
}

// newFileContentRows returns the lines of content, numbered, and each coloured with the syntax of the language
// that path names. A path that names no language is shown as plain text, with its line numbers.
func newFileContentRows(path string, content []byte, appearance fileHighlightAppearance, work syntaxWork) *lazyRows {
	rows, _ := newFileContentRowsWithLanguage(path, content, appearance, work)
	return rows
}

// newFileContentRowsWithLanguage is newFileContentRows, which also returns the language that the text is coloured as.
func newFileContentRowsWithLanguage(path string, content []byte, appearance fileHighlightAppearance, work syntaxWork) (*lazyRows, highlight.FileLanguage) {
	lines := filediff.SplitLines(string(content))
	for i, line := range lines {
		// The tokens count each byte that isn't valid UTF-8 as the replacement character that the view shows
		// for it, so the line has it too.
		if !utf8.ValidString(line.Text) {
			lines[i].Text = string([]rune(line.Text))
		}
	}
	formatter := forkFileHighlightFormatter(appearance.trueColor)
	numberStyle := forkLineNumberStyle(appearance.lightBackground)
	width := len(strconv.Itoa(len(lines)))
	lexer, language := highlight.Language(path, firstLineOf(lines), appearance.choices)
	side := newFileSide(lexer, lines, appearance)
	side.syntax.raw = true

	drawer := func() func(i int, alone bool) string {
		escapes := newEscapeMemo()
		return func(i int, alone bool) string {
			var b strings.Builder
			b.WriteString(escapes.format(formatter, numberStyle, chroma.Token{
				Type:  chroma.LineNumbers,
				Value: fmt.Sprintf("%*d", width, i+1),
			}))
			b.WriteString(" ")
			for _, token := range chromaTokens(side.syntax.tokensOf(i, lines[i].Text, alone), lines[i].Text) {
				b.WriteString(escapes.format(formatter, side.style, token))
			}
			return b.String()
		}
	}
	side.syntax.start(len(lines), work.stopped, work.arrived)
	return newLazyRows(rowSource{
		count: len(lines), draw: drawer(), drawOnUI: drawer(), final: side.syntax.has, wait: side.syntax.wait,
	}), language
}

// firstLineOf returns the first line of the first of the sides that has lines, or "" when none does. It is what
// highlight.ForFile reads for a script whose name does not show its language. In a diff the new side comes first,
// so the old side's line is used only when the new side is empty.
func firstLineOf(sides ...[]filediff.Line) string {
	for _, lines := range sides {
		if len(lines) > 0 {
			return lines[0].Text
		}
	}
	return ""
}

// forkFileHighlightStyle is the Catppuccin style for the appearance.
func forkFileHighlightStyle(lightBackground bool) *chroma.Style {
	if lightBackground {
		return styles.Get("catppuccin-latte")
	}
	return styles.Get("catppuccin-mocha")
}

// forkFileHighlightFormatter is the terminal formatter for the appearance: 24-bit colour
// when the screen shows it, 256 colours otherwise.
func forkFileHighlightFormatter(trueColor bool) chroma.Formatter {
	if trueColor {
		return formatters.Get("terminal16m")
	}
	return formatters.Get("terminal256")
}

// The styles of the text that is not a file's are made once for each appearance, since an
// escapeMemo knows a style by its pointer.
var (
	forkLineNumberStyles = stylesByBackground("fork-line-numbers", config.ForkPaletteSubtext)
	forkFaintStyles      = stylesByBackground("fork-faint", config.ForkPaletteFaint)
)

func stylesByBackground(name string, colour func(lightBackground bool) string) map[bool]func() *chroma.Style {
	result := map[bool]func() *chroma.Style{}
	for _, light := range []bool{false, true} {
		result[light] = sync.OnceValue(func() *chroma.Style { return forkLineNumberStyleOf(name, colour(light)) })
	}
	return result
}

// forkLineNumberStyle colours line numbers with the palette's subdued text colour.
func forkLineNumberStyle(lightBackground bool) *chroma.Style {
	return forkLineNumberStyles[lightBackground]()
}

// forkFaintStyle colours what only fills space, such as a column that has no line.
func forkFaintStyle(lightBackground bool) *chroma.Style {
	return forkFaintStyles[lightBackground]()
}

// forkLineNumberStyleOf returns a style that draws the text of line-number tokens in colour.
func forkLineNumberStyleOf(name string, colour string) *chroma.Style {
	return chroma.MustNewStyle(name, chroma.StyleEntries{chroma.LineNumbers: colour})
}

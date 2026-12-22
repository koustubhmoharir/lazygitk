package gui

import (
	"strings"
	"unicode/utf8"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

type (
	hintSpan struct {
		start, end int
		info       bindingInfo
	}
	hintLine struct {
		text  string
		spans []hintSpan
	}
)

var (
	hintBackground = style.NewRGBColor(color.Rgb(0x4C, 0x56, 0x6A))
	hintKeyStyle   = style.New().SetFg(style.NewRGBColor(color.Rgb(0xEB, 0xCB, 0x8B))).SetBg(hintBackground)
	hintLabelStyle = style.New().SetFg(style.NewRGBColor(color.Rgb(0xEC, 0xEF, 0xF4))).SetBg(hintBackground)
)

// Use the configuration parser for modifier aliases and punctuation. The
// original key path stays on the span and never has to be recovered from text.
func humanHintKey(path string) string {
	if !strings.Contains(path, "<") {
		return path
	}
	parts := strings.Split(path, " ")
	for i, part := range parts {
		if len(part) < 3 || part[0] != '<' {
			continue
		}
		key, ok := config.KeyFromLabel(part)
		if !ok || !key.IsSet() {
			continue
		}
		name := config.LabelForKey(key)
		name = strings.TrimSuffix(strings.TrimPrefix(name, "<"), ">")
		words := strings.Split(name, "+")
		for j, word := range words {
			switch word {
			case "minus":
				words[j] = "-"
			case "plus":
				words[j] = "+"
			case "pgup":
				words[j] = "PageUp"
			case "pgdown":
				words[j] = "PageDown"
			default:
				if len(word) > 0 {
					_, n := utf8.DecodeRuneInString(word)
					words[j] = strings.ToUpper(word[:n]) + word[n:]
				}
			}
		}
		parts[i] = strings.Join(words, "+")
	}
	return strings.Join(parts, " ")
}

const hintGap = "  "

// Fit whole actions before spending any remaining columns on aliases.
// Review bars have a mode and a fixed sequence. Ordinary bars can skip a
// long action to show shorter ones, reserving the last column for overflow.
func layoutHints(mode string, infos []bindingInfo, width int, more *bindingInfo) hintLine {
	if width <= 0 {
		return hintLine{}
	}
	used := utils.StringWidth(mode)
	if used > width {
		return hintLine{text: style.FgCyan.Sprint(utils.TruncateWithEllipsis(mode, width))}
	}

	type button struct {
		info  bindingInfo
		key   string
		width int
	}
	buttons := make([]button, 0, len(infos))
	omitted := false
	for i, info := range infos {
		key := humanHintKey(info.key)
		size := utils.StringWidth(key) + 1 + utils.StringWidth(info.description)
		gap := 0
		if used > 0 {
			gap = len(hintGap)
		}
		reserve := 0
		if mode == "" && (omitted || i+1 < len(infos)) {
			reserve = len(hintGap) + 1
		}
		if used+gap+size+reserve > width {
			if mode != "" {
				break
			}
			omitted = true
			continue
		}
		buttons = append(buttons, button{info, key, size})
		used += gap + size
	}
	if omitted {
		used += len(hintGap) + 1
	}
	for i := range buttons {
		b := &buttons[i]
		for _, alias := range b.info.aliases {
			text := ", " + humanHintKey(alias)
			if n := utils.StringWidth(text); used+n <= width {
				b.key += text
				b.width += n
				used += n
			}
		}
	}

	// Record the same display columns we emit, including both halves of
	// wide glyphs and excluding gaps, mode text and transient messages.
	var out strings.Builder
	var spans []hintSpan
	col := 0
	if mode != "" {
		out.WriteString(style.FgCyan.Sprint(mode))
		col = utils.StringWidth(mode)
	}
	gap := func() {
		if col > 0 {
			out.WriteString(hintGap)
			col += len(hintGap)
		}
	}
	for _, b := range buttons {
		gap()
		out.WriteString(hintKeyStyle.Sprint(b.key))
		out.WriteString(hintLabelStyle.Sprint(" " + b.info.description))
		spans = append(spans, hintSpan{col, col + b.width, b.info})
		col += b.width
	}
	if omitted {
		gap()
		if more != nil {
			out.WriteString(hintLabelStyle.Sprint("…"))
			spans = append(spans, hintSpan{col, col + 1, *more})
		} else {
			out.WriteString("…")
		}
	}
	return hintLine{text: out.String(), spans: spans}
}

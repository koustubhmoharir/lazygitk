package gui

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
)

// Fork: a bracketed paste reaches the diff editor one key at a time, between the paste's start and its
// end. pasteBuffer collects the text of those keys, so that the editor makes the whole paste one change
// when the paste ends (see finishDiffEditorPaste).
type pasteBuffer struct {
	text strings.Builder
}

// add appends the text of one key of the paste.
func (p *pasteBuffer) add(text string) {
	p.text.WriteString(text)
}

// take returns the text collected so far, and empties the buffer.
func (p *pasteBuffer) take() string {
	text := p.text.String()
	p.text.Reset()
	return text
}

// pasteTextOf returns the text that a key of a paste stands for: its character, a line break for Enter,
// or a tab. A key with no text in a paste, such as an arrow, is not taken.
func pasteTextOf(key gocui.Key) (string, bool) {
	switch {
	case key.Str() != "" && key.Mod()&^gocui.ModShift == 0:
		return key.Str(), true
	case key.KeyName() == gocui.KeyEnter:
		return "\n", true
	case key.KeyName() == gocui.KeyTab:
		return "\t", true
	}
	return "", false
}

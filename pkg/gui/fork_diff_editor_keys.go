package gui

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
)

// Fork: the keys of the diff editor, as the text rules of pkg/gui/filediff act on them. classifyEditKey
// is the whole key table: it says what a key does, and nothing about the editor, so that the table can
// be tested without a terminal. The keys that are commands of the view (Escape, Ctrl+S, F6) are bound
// on the view's controller and never reach the editor.

// editOp is what a key does to the text in the editor.
type editOp int

const (
	editNone editOp = iota
	editType
	editNewLine
	editIndent
	editUnindent
	editBackspace
	editDelete
	editBackspaceWord
	editDeleteWord
	editLeft
	editRight
	editUp
	editDown
	editWordLeft
	editWordRight
	editLineStart
	editLineEnd
	editDocumentStart
	editDocumentEnd
	editPageUp
	editPageDown
	editSelectAll
	editCopy
	editCut
	editPaste
	editUndo
	editRedo
	editPreviousChange
	editNextChange
	editBlock
	editTake
)

// editKey is a key of the editor: what it does, whether it extends the selection (Shift), and the text
// it types.
type editKey struct {
	op     editOp
	extend bool
	text   string
}

// editorSwallows reports whether a key that the editor does not use is taken anyway, so that it does
// nothing: a Ctrl or Alt combination, and a function key other than F5 (refresh) and F6 (switch side).
// The other keys that the editor does not use keep their global meanings.
func editorSwallows(key gocui.Key) bool {
	if key.Mod()&(gocui.ModCtrl|gocui.ModAlt) != 0 {
		return true
	}
	switch key.KeyName() {
	case gocui.KeyF1, gocui.KeyF2, gocui.KeyF3, gocui.KeyF4, gocui.KeyF7, gocui.KeyF8,
		gocui.KeyF9, gocui.KeyF10, gocui.KeyF11, gocui.KeyF12:
		return true
	default:
		return false
	}
}

// classifyEditKey returns what the editor does with a key, and whether the editor takes the key at all.
// A key that is not taken goes on to the global keys, which must not see Ctrl+C or the typed keys.
func classifyEditKey(key gocui.Key) (editKey, bool) {
	mod := key.Mod()
	shift := mod&gocui.ModShift != 0
	// A key that stands for a character has its text; a named key such as Enter or an arrow has none.
	if key.Str() != "" {
		return classifyRune(key, shift)
	}
	word := mod&(gocui.ModCtrl|gocui.ModAlt) != 0
	return classifyNamed(key.KeyName(), mod, shift, word)
}

// classifyRune returns the action of a key that is a character: a typed character, or a Ctrl or Alt
// letter with its own meaning.
func classifyRune(key gocui.Key, shift bool) (editKey, bool) {
	mod := key.Mod()
	str := key.Str()
	switch {
	case mod&gocui.ModCtrl != 0:
		return classifyCtrlLetter(str, shift)
	case mod&gocui.ModAlt != 0:
		switch str {
		case "b":
			return editKey{op: editBlock}, true
		case "[":
			return editKey{op: editPreviousChange}, true
		case "]":
			return editKey{op: editNextChange}, true
		case "x":
			return editKey{op: editTake}, true
		case "f":
			return editKey{op: editWordRight, extend: shift}, true
		case "d":
			return editKey{op: editDeleteWord}, true
		}
		return editKey{}, false
	}
	return editKey{op: editType, text: str}, true
}

// classifyCtrlLetter returns the action of a Ctrl letter. Ctrl+S is not here: it saves, and is bound on
// the view. Anything without a meaning in the editor is not taken, so that it keeps its global meaning.
func classifyCtrlLetter(letter string, shift bool) (editKey, bool) {
	switch letter {
	case "a":
		return editKey{op: editSelectAll}, true
	case "c":
		return editKey{op: editCopy}, true
	case "x":
		return editKey{op: editCut}, true
	case "v":
		return editKey{op: editPaste}, true
	case "y":
		return editKey{op: editRedo}, true
	case "z":
		if shift {
			return editKey{op: editRedo}, true
		}
		return editKey{op: editUndo}, true
	case "w":
		return editKey{op: editBackspaceWord}, true
	}
	return editKey{}, false
}

// classifyNamed returns the action of a key with a name, such as Enter or an arrow. Its keys are matched
// one by one, since most names mean nothing in the editor.
func classifyNamed(name gocui.KeyName, mod gocui.Modifier, shift bool, word bool) (editKey, bool) {
	ctrl := mod&gocui.ModCtrl != 0
	switch {
	case name == gocui.KeyEnter:
		return editKey{op: editNewLine}, true
	case name == gocui.KeyTab:
		return editKey{op: editIndent}, true
	case name == gocui.KeyBacktab:
		return editKey{op: editUnindent}, true
	case name == gocui.KeyBackspace && word:
		return editKey{op: editBackspaceWord}, true
	case name == gocui.KeyBackspace:
		return editKey{op: editBackspace}, true
	case name == gocui.KeyDelete && word:
		return editKey{op: editDeleteWord}, true
	case name == gocui.KeyDelete:
		return editKey{op: editDelete}, true
	case name == gocui.KeyArrowLeft && word:
		return editKey{op: editWordLeft, extend: shift}, true
	case name == gocui.KeyArrowLeft:
		return editKey{op: editLeft, extend: shift}, true
	case name == gocui.KeyArrowRight && word:
		return editKey{op: editWordRight, extend: shift}, true
	case name == gocui.KeyArrowRight:
		return editKey{op: editRight, extend: shift}, true
	case name == gocui.KeyArrowUp:
		return editKey{op: editUp, extend: shift}, true
	case name == gocui.KeyArrowDown:
		return editKey{op: editDown, extend: shift}, true
	case name == gocui.KeyHome && ctrl:
		return editKey{op: editDocumentStart, extend: shift}, true
	case name == gocui.KeyHome:
		return editKey{op: editLineStart, extend: shift}, true
	case name == gocui.KeyEnd && ctrl:
		return editKey{op: editDocumentEnd, extend: shift}, true
	case name == gocui.KeyEnd:
		return editKey{op: editLineEnd, extend: shift}, true
	case name == gocui.KeyPgup:
		return editKey{op: editPageUp, extend: shift}, true
	case name == gocui.KeyPgdn:
		return editKey{op: editPageDown, extend: shift}, true
	}
	return editKey{}, false
}

package gui

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/stretchr/testify/assert"
)

func TestClassifyEditKeyTypesCharactersAndTheirShifts(t *testing.T) {
	// Letters, digits, punctuation and the keys that are commands elsewhere are all typed here.
	for _, text := range []string{"q", "x", "v", "?", "+", "-", " ", "7", "é", "A"} {
		key, ok := classifyEditKey(gocui.NewKeyRune([]rune(text)[0]))
		assert.True(t, ok, text)
		assert.Equal(t, editType, key.op, text)
		assert.Equal(t, text, key.text, text)
	}
	key, ok := classifyEditKey(gocui.NewKey(gocui.KeyName(0), "A", gocui.ModShift))
	assert.True(t, ok)
	assert.Equal(t, "A", key.text)
}

func TestClassifyEditKeyNamedKeys(t *testing.T) {
	tests := []struct {
		name string
		key  gocui.Key
		want editKey
	}{
		{"enter", gocui.NewKeyName(gocui.KeyEnter), editKey{op: editNewLine}},
		{"tab indents", gocui.NewKeyName(gocui.KeyTab), editKey{op: editIndent}},
		{"shift tab unindents", gocui.NewKeyName(gocui.KeyBacktab), editKey{op: editUnindent}},
		{"backspace", gocui.NewKeyName(gocui.KeyBackspace), editKey{op: editBackspace}},
		{"ctrl backspace", gocui.NewKey(gocui.KeyBackspace, "", gocui.ModCtrl), editKey{op: editBackspaceWord}},
		{"alt backspace", gocui.NewKey(gocui.KeyBackspace, "", gocui.ModAlt), editKey{op: editBackspaceWord}},
		{"delete", gocui.NewKeyName(gocui.KeyDelete), editKey{op: editDelete}},
		{"ctrl delete", gocui.NewKey(gocui.KeyDelete, "", gocui.ModCtrl), editKey{op: editDeleteWord}},
		{"left", gocui.NewKeyName(gocui.KeyArrowLeft), editKey{op: editLeft}},
		{"shift left", gocui.NewKey(gocui.KeyArrowLeft, "", gocui.ModShift), editKey{op: editLeft, extend: true}},
		{"ctrl left", gocui.NewKey(gocui.KeyArrowLeft, "", gocui.ModCtrl), editKey{op: editWordLeft}},
		{"ctrl shift right", gocui.NewKey(gocui.KeyArrowRight, "", gocui.ModCtrl|gocui.ModShift), editKey{op: editWordRight, extend: true}},
		{"alt right", gocui.NewKey(gocui.KeyArrowRight, "", gocui.ModAlt), editKey{op: editWordRight}},
		{"up", gocui.NewKeyName(gocui.KeyArrowUp), editKey{op: editUp}},
		{"shift down", gocui.NewKey(gocui.KeyArrowDown, "", gocui.ModShift), editKey{op: editDown, extend: true}},
		{"home", gocui.NewKeyName(gocui.KeyHome), editKey{op: editLineStart}},
		{"end", gocui.NewKeyName(gocui.KeyEnd), editKey{op: editLineEnd}},
		{"ctrl home", gocui.NewKey(gocui.KeyHome, "", gocui.ModCtrl), editKey{op: editDocumentStart}},
		{"shift ctrl end", gocui.NewKey(gocui.KeyEnd, "", gocui.ModCtrl|gocui.ModShift), editKey{op: editDocumentEnd, extend: true}},
		{"page up", gocui.NewKeyName(gocui.KeyPgup), editKey{op: editPageUp}},
		{"shift page down", gocui.NewKey(gocui.KeyPgdn, "", gocui.ModShift), editKey{op: editPageDown, extend: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, ok := classifyEditKey(tt.key)
			assert.True(t, ok)
			assert.Equal(t, tt.want, key)
		})
	}
}

func TestClassifyEditKeyControlLetters(t *testing.T) {
	tests := []struct {
		letter string
		mod    gocui.Modifier
		want   editOp
	}{
		{"a", gocui.ModCtrl, editSelectAll},
		{"c", gocui.ModCtrl, editCopy},
		{"x", gocui.ModCtrl, editCut},
		{"v", gocui.ModCtrl, editPaste},
		{"z", gocui.ModCtrl, editUndo},
		{"z", gocui.ModCtrl | gocui.ModShift, editRedo},
		{"y", gocui.ModCtrl, editRedo},
		{"w", gocui.ModCtrl, editBackspaceWord},
	}
	for _, tt := range tests {
		key, ok := classifyEditKey(gocui.NewKey(gocui.KeyName(0), tt.letter, tt.mod))
		assert.True(t, ok, tt.letter)
		assert.Equal(t, tt.want, key.op, tt.letter)
	}
}

func TestClassifyEditKeyAltLetters(t *testing.T) {
	tests := map[string]editOp{"d": editDeleteWord, "b": editBlock, "f": editWordRight, "x": editTake, "[": editPreviousChange, "]": editNextChange}
	for letter, want := range tests {
		key, ok := classifyEditKey(gocui.NewKey(gocui.KeyName(0), letter, gocui.ModAlt))
		assert.True(t, ok, letter)
		assert.Equal(t, want, key.op, letter)
	}
}

func TestClassifyEditKeyDeclinesWhatIsNotTheEditors(t *testing.T) {
	// Ctrl+S, Escape and F6 are commands of the view, and Ctrl+Q and the other Ctrl letters have no
	// meaning here. They are not taken, so that their global meaning is kept.
	declined := []gocui.Key{
		gocui.NewKey(gocui.KeyName(0), "s", gocui.ModCtrl),
		gocui.NewKey(gocui.KeyName(0), "q", gocui.ModCtrl),
		gocui.NewKeyName(gocui.KeyEsc),
		gocui.NewKeyName(gocui.KeyF6),
	}
	for _, key := range declined {
		_, ok := classifyEditKey(key)
		assert.False(t, ok)
	}
}

func TestPasteBufferCollectsTheTextOfPasteKeys(t *testing.T) {
	var buffer pasteBuffer
	for _, key := range []gocui.Key{
		gocui.NewKeyRune('a'),
		gocui.NewKeyName(gocui.KeyEnter),
		gocui.NewKeyName(gocui.KeyTab),
		gocui.NewKeyRune('?'),
	} {
		text, ok := pasteTextOf(key)
		assert.True(t, ok)
		buffer.add(text)
	}
	_, ok := pasteTextOf(gocui.NewKeyName(gocui.KeyArrowLeft))
	assert.False(t, ok, "an arrow has no text in a paste")
	assert.Equal(t, "a\n\t?", buffer.take())
	assert.Empty(t, buffer.take(), "taking empties the buffer")
}

// TestEditorSwallowsTheKeysItDoesNotUse: a Ctrl or Alt combination the editor does not use, and a function
// key other than F5 (refresh) and F6 (switch side), is taken and does nothing, so that no global command
// runs while the editor has the focus. Keys that are plain are left to the global keys.
func TestEditorSwallowsTheKeysItDoesNotUse(t *testing.T) {
	swallowed := []gocui.Key{
		gocui.NewKeyStrMod("r", gocui.ModCtrl), // recent repositories elsewhere
		gocui.NewKeyStrMod("g", gocui.ModCtrl),
		gocui.NewKeyStrMod("t", gocui.ModCtrl),
		gocui.NewKeyStrMod("c", gocui.ModAlt),
		gocui.NewKey(gocui.KeyArrowUp, "", gocui.ModCtrl),
		gocui.NewKeyName(gocui.KeyF1),
		gocui.NewKeyName(gocui.KeyF12),
	}
	for _, key := range swallowed {
		assert.True(t, editorSwallows(key), "%v", key)
	}
	for _, key := range []gocui.Key{
		gocui.NewKeyName(gocui.KeyF5),
		gocui.NewKeyName(gocui.KeyF6),
		gocui.NewKeyName(gocui.KeyInsert),
		gocui.NewKeyRune('q'),
	} {
		assert.False(t, editorSwallows(key), "%v", key)
	}
}

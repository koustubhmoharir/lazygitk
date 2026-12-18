package filediff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIndentUnit(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{name: "no indented lines is a tab", content: "a\nb\n", want: "\t"},
		{name: "mostly tabs is a tab", content: "\ta\n\tb\n  c\n", want: "\t"},
		{name: "mostly spaces is spaces of the step", content: "  a\n  b\n    c\n", want: "  "},
		{name: "a step of four", content: "    a\n        b\n", want: "    "},
		{name: "a step of eight", content: "a\n        b\n", want: "        "},
		{name: "a step found in only some lines", content: "a\n  b\n  c\n", want: "  "},
		{name: "spaces with a tie in tabs and spaces is a tab", content: "\ta\n  b\n", want: "\t"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, indentUnit(SplitLines(tt.content)))
		})
	}
}

func TestSpaceStepDefaultsToFour(t *testing.T) {
	assert.Equal(t, 4, spaceStep(SplitLines("a\n\tb\n")))
	assert.Equal(t, 4, spaceStep(nil))
}

func TestIndentRules(t *testing.T) {
	runChangeCases(t, []changeCase{
		{name: "tab inserts one indent", content: "ab", start: at(0, 1), act: func(e *TextEditor) { e.Indent() }, want: "a\tb", cursor: at(0, 2)},
		{name: "tab replaces a selection on one line", content: "abc", start: at(0, 0), act: func(e *TextEditor) {
			selectRange(e, at(0, 0), at(0, 2))
			e.Indent()
		}, want: "\tc", cursor: at(0, 1)},
		{name: "tab indents each selected line", content: "a\nb\n", start: at(0, 0), act: func(e *TextEditor) {
			selectRange(e, at(0, 0), at(1, 1))
			e.Indent()
		}, want: "\ta\n\tb\n", cursor: at(1, 2)},
		{name: "tab in a space file indents by the space step", content: "  a\n  b\n    c\n", start: at(0, 0), act: func(e *TextEditor) {
			selectRange(e, at(0, 0), at(2, 1))
			e.Indent()
		}, want: "    a\n    b\n      c\n", cursor: at(2, 3)},
		{name: "tab leaves selected empty lines empty", content: "a\n\nb\n", start: at(0, 0), act: func(e *TextEditor) {
			selectRange(e, at(0, 0), at(2, 1))
			e.Indent()
		}, want: "\ta\n\n\tb\n", cursor: at(2, 2)},
		{name: "a selection ending at a line start leaves that line out", content: "a\nb", start: at(0, 0), act: func(e *TextEditor) {
			selectRange(e, at(0, 0), at(1, 0))
			e.Indent()
		}, want: "\ta\nb", cursor: at(1, 0)},
		{name: "shift tab removes a tab", content: "\tab", start: at(0, 2), act: func(e *TextEditor) { e.Unindent() }, want: "ab", cursor: at(0, 1)},
		{name: "shift tab removes up to a space step", content: "    a\n  b", start: at(1, 2), act: func(e *TextEditor) { e.Unindent() }, want: "    a\nb", cursor: at(1, 0)},
		{name: "shift tab removes an indent from each selected line", content: "\ta\n\tb\nc", start: at(0, 1), act: func(e *TextEditor) {
			selectRange(e, at(0, 1), at(1, 2))
			e.Unindent()
		}, want: "a\nb\nc", cursor: at(1, 1)},
		{name: "shift tab on an unindented line does nothing", content: "a", start: at(0, 1), act: func(e *TextEditor) { e.Unindent() }, want: "a", cursor: at(0, 1)},
	})
}

func TestIndentKeepsTheSelectionOnItsText(t *testing.T) {
	e := placed("a\nb", at(0, 0))
	selectRange(e, at(0, 0), at(1, 1))
	assert.True(t, e.Indent())
	start, end, ok := e.Caret().Range()
	assert.True(t, ok)
	assert.Equal(t, at(0, 1), start)
	assert.Equal(t, at(1, 2), end)
	assert.Equal(t, "a\n\tb", e.SelectedText())
}

func TestUnindentWithNothingToRemoveIsNotAChange(t *testing.T) {
	e := placed("a\nb", at(0, 0))
	assert.False(t, e.Unindent())
	assert.Equal(t, "a\nb", textOf(e))
}

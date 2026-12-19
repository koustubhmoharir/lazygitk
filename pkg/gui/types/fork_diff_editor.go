package types

// Fork: what the diff editor shows above its text, as the focused diff shows it: the title of the
// comparison, the subtitle with the editing's notes, and the comparisons as tabs.
type DiffEditorHeader struct {
	Title      string
	Subtitle   string
	Tabs       []string
	TabIndex   int
	HeaderPath string
}

// DiffEditorPointer is what the mouse does in the diff editor: the gui does the editing, and the view's
// mouse bindings (in the controllers) say which gesture did it. Lines are screen lines of the editor's
// view, counted from its first screen line, and columns are columns of the view.
type DiffEditorPointer interface {
	// Press puts the caret at the position under the mouse, or extends the selection to it.
	Press(line int, column int, extend bool) error
	// DoubleClick selects the word under the mouse.
	DoubleClick(line int, column int) error
	// Scroll moves the view by lines (negative is up) without moving the caret.
	Scroll(lines int) error
}

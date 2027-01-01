package gocui

// Fork: CursorAtEnd reports whether the cursor is after the last character. A menu's
// filter uses it, so that Delete removes a row only when it would not delete text.
func (self *TextArea) CursorAtEnd() bool {
	return self.atEnd()
}

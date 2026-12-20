package filediff

// UndoDepth lets the merge editor associate conflict boundaries with each
// undo step, including when a run of typing coalesces into one change.
func (b *Buffer) UndoDepth() int { return len(b.undo) }

// TryChange lets a caller validate one editor action before accepting it.
// Joining a run of typing replaces the last undo step in place. Preserve
// that step too, so refusing an edit leaves redo and selection intact.
func (e *TextEditor) TryChange(change func(*TextEditor) bool, validate func(Document) error) error {
	before, buf := *e, *e.buffer
	var last step
	if n := len(buf.undo); n > 0 {
		last = buf.undo[n-1]
	}
	if !change(e) {
		return nil
	}
	if err := validate(e.buffer.Document()); err != nil {
		*e = before
		*e.buffer = buf
		if n := len(buf.undo); n > 0 {
			buf.undo[n-1] = last
		}
		return err
	}
	return nil
}

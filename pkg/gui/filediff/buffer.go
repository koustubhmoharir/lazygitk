package filediff

import "slices"

// Replacement replaces the lines of a document that start at Start: the Removed lines are taken
// out, and the Added lines are put in their place. The Start of a replacement is a position in
// the lines as the replacements before it in the same Edit left them.
type Replacement struct {
	Start   int
	Removed []Line
	Added   []Line
}

// Edit is one change to a document, which Buffer undoes and redoes as a whole. It is made of
// replacements of ranges of lines, applied in order, and of a change to whether the file exists.
// The replacements are kept, not copies of the document, so an undo step holds only what changed.
type Edit struct {
	Replacements []Replacement
	ExistsBefore bool
	ExistsAfter  bool
}

// IsEmpty reports whether the edit changes nothing.
func (e Edit) IsEmpty() bool {
	return len(e.Replacements) == 0 && e.ExistsBefore == e.ExistsAfter
}

// line returns the line where the edit's first change begins, for a cursor to go to.
func (e Edit) line() int {
	if len(e.Replacements) == 0 {
		return 0
	}
	return e.Replacements[0].Start
}

// apply returns the document with the edit made.
func (e Edit) apply(doc Document) Document {
	return Document{Exists: e.ExistsAfter, Lines: applyReplacements(doc.Lines, e.Replacements)}
}

// revert returns the document as it was before the edit. The replacements are undone in
// reverse order, so that each one's Start is the position it was made at.
func (e Edit) revert(doc Document) Document {
	lines := slices.Clone(doc.Lines)
	for i := len(e.Replacements) - 1; i >= 0; i-- {
		r := e.Replacements[i]
		lines = slices.Replace(lines, r.Start, r.Start+len(r.Added), r.Removed...)
	}
	return Document{Exists: e.ExistsBefore, Lines: lines}
}

// Buffer is a Document being edited, with its undo and redo history. Every change is one step,
// so undo and redo take back and make whole changes. Modified compares content with the version
// that was last loaded or saved, so undoing back to it, or editing back to it, is unmodified.
type Buffer struct {
	doc   Document
	saved Document
	undo  []Edit
	redo  []Edit
}

// NewBuffer returns a buffer that edits doc, which counts as saved as it is.
func NewBuffer(doc Document) *Buffer {
	return &Buffer{doc: doc, saved: doc}
}

// Document returns the document as it is being edited.
func (b *Buffer) Document() Document {
	return b.doc
}

// Modified reports whether the document's content differs from the content last loaded or saved.
func (b *Buffer) Modified() bool {
	return !b.doc.Equal(b.saved)
}

// MarkSaved records the current content as saved. The undo history is kept, so a saved change
// can still be undone, which makes the buffer modified again.
func (b *Buffer) MarkSaved() {
	b.saved = b.doc
}

// Apply makes the edit as one change. It drops the steps that were undone, since they can no
// longer be redone. An edit that changes nothing is not a step.
func (b *Buffer) Apply(e Edit) {
	if e.IsEmpty() {
		return
	}
	b.doc = e.apply(b.doc)
	b.undo = append(b.undo, e)
	b.redo = nil
}

// Undo takes back the last change, and returns the line where it was, for a cursor to go to.
// It reports false when there is nothing to undo.
func (b *Buffer) Undo() (line int, ok bool) {
	if len(b.undo) == 0 {
		return 0, false
	}
	e := b.undo[len(b.undo)-1]
	b.undo = b.undo[:len(b.undo)-1]
	b.doc = e.revert(b.doc)
	b.redo = append(b.redo, e)
	return e.line(), true
}

// Redo makes the last undone change again, and returns the line where it was. It reports false
// when there is nothing to redo.
func (b *Buffer) Redo() (line int, ok bool) {
	if len(b.redo) == 0 {
		return 0, false
	}
	e := b.redo[len(b.redo)-1]
	b.redo = b.redo[:len(b.redo)-1]
	b.doc = e.apply(b.doc)
	b.undo = append(b.undo, e)
	return e.line(), true
}

// Discard drops the edits of the document, back to the content last loaded or saved, and the undo
// and redo history with them.
func (b *Buffer) Discard() {
	b.doc = b.saved
	b.undo = nil
	b.redo = nil
}

// CanUndo reports whether there is a change to take back.
func (b *Buffer) CanUndo() bool {
	return len(b.undo) > 0
}

// CanRedo reports whether there is an undone change to make again.
func (b *Buffer) CanRedo() bool {
	return len(b.redo) > 0
}

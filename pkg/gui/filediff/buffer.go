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

// revert returns the document as it was before the edit.
func (e Edit) revert(doc Document) Document {
	inverse := make([]Replacement, len(e.Replacements))
	inOrder := true
	for i, r := range e.Replacements {
		inOrder = inOrder && (i == 0 || r.Start >= e.Replacements[i-1].Start+len(e.Replacements[i-1].Added))
		inverse[i] = Replacement{Start: r.Start, Removed: r.Added, Added: r.Removed}
	}
	if inOrder {
		// Each one is still where it was made, but once those before it are undone it is not.
		moved := 0
		for i := range inverse {
			inverse[i].Start += moved
			moved += len(inverse[i].Added) - len(inverse[i].Removed)
		}
	} else {
		// Undone in reverse order, each one's Start is the position it was made at.
		slices.Reverse(inverse)
	}
	return Document{Exists: e.ExistsBefore, Lines: applyReplacements(doc.Lines, inverse)}
}

// Buffer is a Document being edited, with its undo and redo history. Every change is one step,
// so undo and redo take back and make whole changes. Modified compares content with the version
// that was last loaded or saved, so undoing back to it, or editing back to it, is unmodified.
type Buffer struct {
	doc   Document
	saved Document
	undo  []step
	redo  []step
	// mergeable is whether the last step can take more edits that join it. It is cleared by undo,
	// redo, saving and discarding, so that a change after them starts a step of its own.
	mergeable bool
}

// step is one change in the history: its edit, and the editing state either side of it. The state
// is kept only for a change made with an editor (hasState), since a change made without one, such as
// a take of rows, leaves the editor where it is.
type step struct {
	edit          Edit
	before, after Caret
	hasState      bool
}

// Restored is where an undo or redo put the text. Line is where the change began, and State is the
// editing state the step recorded, when it has one.
type Restored struct {
	Line     int
	State    Caret
	HasState bool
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
// can still be undone, which makes the buffer modified again. The next change starts a new step,
// so that undoing back to the save gives back exactly the saved content.
func (b *Buffer) MarkSaved() {
	b.saved = b.doc
	b.mergeable = false
}

// Apply makes the edit as one change. It drops the steps that were undone, since they can no
// longer be redone. An edit that changes nothing is not a step. A change made this way is never
// joined by the typing that follows it.
func (b *Buffer) Apply(e Edit) {
	b.applyStep(step{edit: e}, false)
}

// ApplyEditing makes an edit of an editor as one change, with the editing state before and after
// it. When joins is set and the last step can still take edits, the edit joins it instead, so that a
// run of typed characters or of backspaces undoes as one step.
func (b *Buffer) ApplyEditing(e Edit, before, after Caret, joins bool) {
	s := step{edit: e, before: before, after: after, hasState: true}
	if joins && b.mergeable && len(b.undo) > 0 {
		b.joinLastStep(s)
		return
	}
	b.applyStep(s, true)
}

// applyStep makes the step's edit, and records the step as the newest one. Mergeable says whether
// the editing that follows may join it.
func (b *Buffer) applyStep(s step, mergeable bool) {
	if s.edit.IsEmpty() {
		return
	}
	b.doc = s.edit.apply(b.doc)
	b.undo = append(b.undo, s)
	b.redo = nil
	b.mergeable = mergeable
}

// joinLastStep makes the edit and merges it into the last step, so that the step undoes both. Both
// edits are single replacements, since the editor makes only those, and the merged one replaces the
// lines from the first change to the last, so it holds only the lines that changed, however many
// edits were joined. When the edits cancel out, the step is dropped, so that the buffer is not
// modified and nothing is left to undo.
func (b *Buffer) joinLastStep(s step) {
	last := &b.undo[len(b.undo)-1]
	if len(last.edit.Replacements) != 1 || len(s.edit.Replacements) != 1 {
		b.applyStep(s, true)
		return
	}
	before := b.doc.Lines
	b.doc = s.edit.apply(b.doc)
	merged := joinReplacements(last.edit.Replacements[0], s.edit.Replacements[0], before, b.doc.Lines)
	joined := Edit{
		Replacements: []Replacement{merged},
		ExistsBefore: last.edit.ExistsBefore,
		ExistsAfter:  s.edit.ExistsAfter,
	}
	if slices.Equal(merged.Removed, merged.Added) && joined.ExistsBefore == joined.ExistsAfter {
		b.undo = b.undo[:len(b.undo)-1]
		b.mergeable = false
		return
	}
	last.edit = joined
	last.after = s.after
}

// joinReplacements returns the single replacement of the lines that the first replacement and then
// the second one change. The lines before and after both are kept, so the replacement is over the
// span from the first start to the last end. Before is the lines between the two edits, and after
// the lines once the second edit is made.
func joinReplacements(first, second Replacement, between, after []Line) Replacement {
	lo := min(first.Start, second.Start)
	hi := max(first.Start+len(first.Added), second.Start+len(second.Removed))
	removed := slices.Concat(
		between[lo:first.Start],
		first.Removed,
		between[first.Start+len(first.Added):hi],
	)
	added := slices.Clone(after[lo : hi-len(second.Removed)+len(second.Added)])
	return Replacement{Start: lo, Removed: removed, Added: added}
}

// Undo takes back the last change, and returns the line where it was, for a cursor to go to.
// It reports false when there is nothing to undo.
func (b *Buffer) Undo() (line int, ok bool) {
	r, ok := b.UndoStep()
	return r.Line, ok
}

// UndoStep takes back the last change, and returns where it was made, with the editing state from
// before it. It reports false when there is nothing to undo.
func (b *Buffer) UndoStep() (Restored, bool) {
	if len(b.undo) == 0 {
		return Restored{}, false
	}
	s := b.undo[len(b.undo)-1]
	b.undo = b.undo[:len(b.undo)-1]
	b.doc = s.edit.revert(b.doc)
	b.redo = append(b.redo, s)
	b.mergeable = false
	return s.restored(s.before), true
}

// Redo makes the last undone change again, and returns the line where it was. It reports false when
// there is nothing to redo.
func (b *Buffer) Redo() (line int, ok bool) {
	r, ok := b.RedoStep()
	return r.Line, ok
}

// RedoStep makes the last undone change again, and returns where it was made, with the editing state
// from after it. It reports false when there is nothing to redo.
func (b *Buffer) RedoStep() (Restored, bool) {
	if len(b.redo) == 0 {
		return Restored{}, false
	}
	s := b.redo[len(b.redo)-1]
	b.redo = b.redo[:len(b.redo)-1]
	b.doc = s.edit.apply(b.doc)
	b.undo = append(b.undo, s)
	b.mergeable = false
	return s.restored(s.after), true
}

// restored describes where the step was made, with the given editing state.
func (s step) restored(state Caret) Restored {
	return Restored{Line: s.edit.line(), State: state, HasState: s.hasState}
}

// Discard drops the edits of the document, back to the content last loaded or saved, and the undo
// and redo history with them.
func (b *Buffer) Discard() {
	b.doc = b.saved
	b.undo = nil
	b.redo = nil
	b.mergeable = false
}

// CanUndo reports whether there is a change to take back.
func (b *Buffer) CanUndo() bool {
	return len(b.undo) > 0
}

// CanRedo reports whether there is an undone change to make again.
func (b *Buffer) CanRedo() bool {
	return len(b.redo) > 0
}

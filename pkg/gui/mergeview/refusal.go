package mergeview

import "fmt"

// Refusal is why the merge editor does not take, insert, edit or save something that the user asked
// for. The text that the user reads is made from it by the gui package (fork_merge_messages.go), so
// this package holds no text.
type Refusal struct {
	Reason Reason
	// Line is the line of the conflict's start marker, for MarkersDamaged.
	Line int
}

// Reason says why the merge editor refuses.
type Reason int

const (
	// MarkersDamaged: the conflict markers at Line are incomplete, or do not match the versions.
	MarkersDamaged Reason = iota + 1
	// MixedConflict: the selected rows are inside a conflict and outside it.
	MixedConflict
	// PartialConflict: a part of an unresolved conflict is selected; the whole conflict is taken.
	PartialConflict
	// EditAcrossConflicts: an edit reaches into a resolved conflict and another region.
	EditAcrossConflicts
	// NoLinesToInsert: the selection has no lines of the input to insert.
	NoLinesToInsert
	// InsertIntoConflict: the lines would go into a conflict that is not taken yet.
	InsertIntoConflict
	// OnlyFinalEditable: Enter was pressed with an input focused.
	OnlyFinalEditable
	// FinalCommitEdit: Final is a commit, so it can't be edited or saved.
	FinalCommitEdit
	// FinalCommitTake: Final is a commit, so nothing can be taken into it.
	FinalCommitTake
	// NoFinalPane: the layout shows no Final pane to take into.
	NoFinalPane
	// TakeInText: the rows are read in Text mode, where lines are not selected for taking.
	TakeInText
	// PartialLine: the selection in Edit starts or ends inside a line.
	PartialLine
	// FocusToInsert: lines are inserted from Final, which has no other lines to insert.
	FocusToInsert
	// OnlyMergeTake: in the merge against Final, only the merge commit's lines can be taken.
	OnlyMergeTake
	// PressEscFirst: an input is clicked while Work is being edited.
	PressEscFirst
	// ExternalWithEdits: the external merge tool is opened while Work has unsaved edits.
	ExternalWithEdits
	// NothingToSave: Save is pressed while Work has no unsaved edits.
	NothingToSave
)

// Reasons lists every reason, for the tests that check that each has its text.
func Reasons() []Reason {
	out := make([]Reason, 0, NothingToSave)
	for r := MarkersDamaged; r <= NothingToSave; r++ {
		out = append(out, r)
	}
	return out
}

func (e Refusal) Error() string {
	return fmt.Sprintf("merge view refused (reason %d, line %d)", e.Reason, e.Line)
}

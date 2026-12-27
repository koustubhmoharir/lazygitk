package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the keys that move between a working file's comparisons in the built-in view. Ctrl+PageDown,
// Ctrl+PageUp, t ] and t [ do it in the focused main view (see gui.stepWorkingFileComparison); t n d does
// it there and in Files. Elsewhere they keep their meaning.

// workingFileComparisonBindings is Files' t n d, which shows the next comparison of the selected file
// in the built-in view.
func (self *FilesController) workingFileComparisonBindings() []*types.Binding {
	return []*types.Binding{
		{
			CommandID:         "diff.working-file.next-comparison",
			Verb:              "next-comparison",
			Handler:           self.nextWorkingComparison,
			GetDisabledReason: self.nextWorkingComparisonDisabledReason,
			Description:       self.c.Tr.NextWorkingComparison,
		},
	}
}

func (self *FilesController) nextWorkingComparison() error {
	self.context().NextComparison()
	return nil
}

// nextWorkingComparisonDisabledReason says the key does nothing where the built-in view doesn't
// show the selected file's comparisons, so that it is inapplicable there rather than an error.
func (self *FilesController) nextWorkingComparisonDisabledReason() *types.DisabledReason {
	if self.context().ShowsBuiltinDiff() {
		return nil
	}
	return &types.DisabledReason{Text: self.c.Tr.NoWorkingComparisonReason, Inapplicable: true}
}

// nextWorkingComparison moves the focused main view to the next comparison of the working file, and
// reports whether it did: only a main view showing the comparisons has tabs for them.
func (self *MainViewController) nextWorkingComparison() bool {
	if len(self.context.GetView().Tabs) == 0 {
		return false
	}
	self.c.Contexts().Files.NextComparison()
	return true
}

// workingFileReadOnlyReason says why the main view can't stage, unstage or discard the selected lines
// when it shows a working file's comparison, where the view changes a side and saves it instead;
// nil otherwise.
func (self *MainViewController) workingFileReadOnlyReason() *types.DisabledReason {
	actions, ok := self.diffSource().(*WorkingTreeDiffActions)
	if !ok {
		return nil
	}
	return actions.builtinReadOnlyReason(self.context)
}

// stagingDisabledReason is the reason the keys that stage, unstage or edit a hunk are off. Over a
// working file's comparison they are read-only, and the menus show them crossed out with the way
// out as the reason. Space belongs to review mode in the built-in view.
func (self *MainViewController) stagingDisabledReason() *types.DisabledReason {
	// A commit's page is read-only, so no line goes into the custom patch from it.
	if self.context.ShowsCommitView() {
		return &types.DisabledReason{Text: self.c.Tr.CommitViewNoPatchReason}
	}
	if ctx := self.c.Contexts().CommitFiles; ctx != nil && ctx.Comparison != nil {
		return &types.DisabledReason{Text: "Unavailable in a revision comparison"}
	}
	if reason := self.textReviewDisabledReason(); reason != nil {
		return reason
	}
	if reason := self.workingFileReadOnlyReason(); reason != nil {
		reason.SilentAsSingleKey = true
		return reason
	}
	return self.diffSelectionDisabledReason()
}

// workingFileEditBindings also owns F6 for compatibility with existing key
// overrides. Review can focus either side of any built-in text comparison.
// Only a working file has an edit target, switched in Staged vs Working.
func (self *MainViewController) workingFileEditBindings() []*types.Binding {
	tr := self.c.Tr
	return []*types.Binding{
		self.openDiffEditorBinding(),
		{
			CommandID:         "diff.working-file.undo",
			Verb:              "undo-edit",
			Handler:           self.undoWorkingFileEdit,
			Description:       tr.UndoWorkingEdit,
			DescriptionFunc:   self.undoWorkingFileEditDescription,
			GetDisabledReason: self.undoWorkingFileEditDisabledReason,
		},
		{
			CommandID:         "diff.working-file.redo",
			Verb:              "redo-edit",
			Handler:           self.redoWorkingFileEdit,
			Description:       tr.RedoWorkingEdit,
			DescriptionFunc:   self.redoWorkingFileEditDescription,
			GetDisabledReason: self.redoWorkingFileEditDisabledReason,
		},
		{
			CommandID:         "diff.working-file.save",
			Verb:              "save-side",
			Handler:           self.saveWorkingFileSide,
			Description:       tr.SaveWorkingSide,
			GetDisabledReason: self.saveWorkingFileSideDisabledReason,
		},
		{
			CommandID:         "diff.working-file.switch-side",
			Verb:              "switch-side",
			Handler:           self.switchWorkingFileSide,
			Description:       "Switch review side",
			GetDisabledReason: self.switchWorkingFileSideDisabledReason,
		},
	}
}

func (self *MainViewController) undoWorkingFileEdit() error {
	return newWorkingFileEditor(self.c).undo(self.context)
}

func (self *MainViewController) redoWorkingFileEdit() error {
	return newWorkingFileEditor(self.c).redo(self.context)
}

// undoWorkingFileEditDescription names z u as the undo of the edits where the pane shows a working
// file, and as the reflog undo, its other meaning, everywhere else.
func (self *MainViewController) undoWorkingFileEditDescription() string {
	if showsWorkingFileIn(self.c, self.context) {
		return self.c.Tr.UndoWorkingEdit
	}
	return self.c.Tr.UndoReflog
}

func (self *MainViewController) redoWorkingFileEditDescription() string {
	if showsWorkingFileIn(self.c, self.context) {
		return self.c.Tr.RedoWorkingEdit
	}
	return self.c.Tr.RedoReflog
}

// undoWorkingFileEditDisabledReason says why there is nothing to take back, where the pane shows a
// working file. Elsewhere the key is not disabled: it has its other meaning.
func (self *MainViewController) undoWorkingFileEditDisabledReason() *types.DisabledReason {
	if reason := self.textReviewDisabledReason(); reason != nil {
		return reason
	}
	editor := newWorkingFileEditor(self.c)
	session := editor.shownIn(self.context)
	if session == nil {
		return nil
	}
	if editor.unavailableIn(self.context) {
		return &types.DisabledReason{Text: self.c.Tr.WorkingEditUnavailable}
	}
	if !session.CanUndo() {
		return &types.DisabledReason{Text: fmt.Sprintf(self.c.Tr.WorkingNothingToUndo, self.activeSideName(session))}
	}
	return nil
}

func (self *MainViewController) redoWorkingFileEditDisabledReason() *types.DisabledReason {
	if reason := self.textReviewDisabledReason(); reason != nil {
		return reason
	}
	editor := newWorkingFileEditor(self.c)
	session := editor.shownIn(self.context)
	if session == nil {
		return nil
	}
	if editor.unavailableIn(self.context) {
		return &types.DisabledReason{Text: self.c.Tr.WorkingEditUnavailable}
	}
	if !session.CanRedo() {
		return &types.DisabledReason{Text: fmt.Sprintf(self.c.Tr.WorkingNothingToRedo, self.activeSideName(session))}
	}
	return nil
}

// activeSideName names the side that the edit keys act on, for the reasons they give.
func (self *MainViewController) activeSideName(session *filediff.EditSession) string {
	return newWorkingFileEditor(self.c).sideName(session, session.Active())
}

func (self *MainViewController) saveWorkingFileSide() error {
	return newWorkingFileEditor(self.c).save(self.context)
}

// saveWorkingFileSideDisabledReason says why Ctrl+S does nothing: the file can't be edited, or the
// side has nothing to save. Elsewhere the key keeps its other meaning.
func (self *MainViewController) saveWorkingFileSideDisabledReason() *types.DisabledReason {
	editor := newWorkingFileEditor(self.c)
	session := editor.shownIn(self.context)
	if session == nil {
		return nil
	}
	if editor.unavailableIn(self.context) {
		return &types.DisabledReason{Text: self.c.Tr.WorkingEditUnavailable}
	}
	if !session.Modified(session.Active()) {
		return &types.DisabledReason{Text: fmt.Sprintf(self.c.Tr.WorkingNothingToSave, self.activeSideName(session))}
	}
	return nil
}

func (self *MainViewController) switchWorkingFileSide() error {
	// Review focus follows the same rules as clicking a column. A committed
	// side can be inspected without making it the target of a working edit.
	if review := self.context.Review; review != nil {
		review.SwitchSide()
		self.syncReviewSide()
		return nil
	}
	// A comparison with no differences can still have unsaved sides.
	return newWorkingFileEditor(self.c).switchSide(self.context)
}

func (self *MainViewController) switchWorkingFileSideDisabledReason() *types.DisabledReason {
	if self.context.Review != nil {
		return nil
	}
	editor := newWorkingFileEditor(self.c)
	session := editor.shownIn(self.context)
	if session == nil {
		return &types.DisabledReason{Inapplicable: true}
	}
	if editor.unavailableIn(self.context) {
		return &types.DisabledReason{Text: self.c.Tr.WorkingEditUnavailable}
	}
	if !session.CanSwitchSides() {
		return &types.DisabledReason{Inapplicable: true}
	}
	return nil
}

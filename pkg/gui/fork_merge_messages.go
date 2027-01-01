package gui

import (
	"errors"
	"fmt"
	"unicode"
	"unicode/utf8"

	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeview"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/i18n"
)

// Fork: the merge editor's refusals are errors of the packages mergegit and mergeview, which hold no
// text. This file is the only place that turns them into the words the user reads. An error that is
// not a refusal (a Git or operating system error, or a bug in lazygitk) keeps its own text.

// mergeMessage is the text of an error of the merge editor for the user.
func mergeMessage(tr *i18n.TranslationSet, err error) string {
	var g mergegit.Refusal
	if errors.As(err, &g) {
		return mergegitMessage(tr, g)
	}
	var v mergeview.Refusal
	if errors.As(err, &v) {
		return mergeviewMessage(tr, v)
	}
	return err.Error()
}

// mergeError is err as an error whose text is the message for the user, for the callers that show an
// error as it is. It is nil for no error.
func mergeError(tr *i18n.TranslationSet, err error) error {
	if err == nil {
		return nil
	}
	return errors.New(mergeMessage(tr, err))
}

func mergegitMessage(tr *i18n.TranslationSet, e mergegit.Refusal) string {
	path := presentation.MergeSafe(e.Path)
	switch e.Reason {
	case mergegit.NoConflicts:
		return fmt.Sprintf(tr.MergeNoConflicts, path)
	case mergegit.Binary:
		return fmt.Sprintf(tr.MergeBinary, path)
	case mergegit.Symlink:
		return fmt.Sprintf(tr.MergeSymlink, path)
	case mergegit.SymlinkInConflict:
		return fmt.Sprintf(tr.MergeSymlinkInConflict, path)
	case mergegit.Submodule:
		return fmt.Sprintf(tr.MergeSubmodule, path)
	case mergegit.SubmoduleInConflict:
		return fmt.Sprintf(tr.MergeSubmoduleInConflict, path)
	case mergegit.NotRegular:
		return fmt.Sprintf(tr.MergeNotRegular, path)
	case mergegit.FolderNotInRepo:
		return fmt.Sprintf(tr.MergeFolderNotInRepo, presentation.MergeSafe(e.Folder), path)
	case mergegit.NotHash:
		return tr.MergeNotHash
	case mergegit.NoSuchCommit:
		return fmt.Sprintf(tr.MergeNoSuchCommit, path)
	case mergegit.NotMerge:
		return tr.MergeNotMerge
	case mergegit.TooManyParents:
		return fmt.Sprintf(tr.MergeTooManyParents, e.Count)
	case mergegit.NoCommonHistory:
		return tr.MergeNoCommonHistory
	case mergegit.MergeBases:
		return fmt.Sprintf(tr.MergeMergeBases, e.Count)
	case mergegit.ReadOnly:
		return tr.MergeFinalCommitEdit
	case mergegit.WorkingChanged:
		return fmt.Sprintf(tr.WorkingChangedPrompt, sentence(tr.WorkingSideWorkingFile))
	case mergegit.IndexStaged:
		return fmt.Sprintf(tr.MergeIndexStaged, path)
	case mergegit.IndexRemoved:
		return fmt.Sprintf(tr.MergeIndexRemoved, path)
	case mergegit.IndexChanged:
		return fmt.Sprintf(tr.MergeIndexChanged, path)
	}
	return e.Error()
}

func mergeviewMessage(tr *i18n.TranslationSet, e mergeview.Refusal) string {
	switch e.Reason {
	case mergeview.MarkersDamaged:
		return fmt.Sprintf(tr.MergeMarkersDamaged, e.Line)
	case mergeview.MixedConflict:
		return tr.MergeMixedConflict
	case mergeview.PartialConflict:
		return tr.MergePartialConflict
	case mergeview.EditAcrossConflicts:
		return tr.MergeEditAcrossConflicts
	case mergeview.NoLinesToInsert:
		return tr.MergeNoLinesToInsert
	case mergeview.InsertIntoConflict:
		return tr.MergeInsertIntoConflict
	case mergeview.OnlyFinalEditable:
		return tr.MergeOnlyFinalEditable
	case mergeview.FinalCommitEdit:
		return tr.MergeFinalCommitEdit
	case mergeview.FinalCommitTake:
		return tr.MergeFinalCommitTake
	case mergeview.NoFinalPane:
		return tr.MergeNoFinalPane
	case mergeview.TakeInText:
		return tr.MergeTakeInText
	case mergeview.PartialLine:
		return tr.MergePartialLine
	case mergeview.FocusToInsert:
		return tr.MergeFocusToInsert
	case mergeview.OnlyMergeTake:
		return tr.MergeOnlyMergeTake
	case mergeview.PressEscFirst:
		return tr.MergePressEscFirst
	case mergeview.ExternalWithEdits:
		return tr.MergeExternalWithEdits
	case mergeview.NothingToSave:
		return fmt.Sprintf(tr.WorkingNothingToSave, sentence(tr.WorkingSideWorkingFile))
	}
	return e.Error()
}

// sentence capitalises the first letter of a phrase that starts a sentence.
func sentence(s string) string {
	first, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(first)) + s[size:]
}

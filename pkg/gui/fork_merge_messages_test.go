package gui

import (
	"fmt"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeview"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/stretchr/testify/assert"
)

// TestMergeMessagesOfEveryReason checks the text that the user reads for each refusal of the merge
// editor, and that no reason is left without one.
func TestMergeMessagesOfEveryReason(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	const path = "dir/file.go"
	const folder = "dir"
	wantGit := map[mergegit.Reason]string{
		mergegit.NoConflicts:         "dir/file.go has no conflicts.",
		mergegit.Binary:              "dir/file.go is a binary file, so the merge editor can't show it.",
		mergegit.Symlink:             "dir/file.go is a symbolic link in at least one version, so it can't be merged line by line.",
		mergegit.SymlinkInConflict:   "dir/file.go is a symbolic link in at least one version, so it can't be merged line by line. Press x in Files to take one side's version.",
		mergegit.Submodule:           "dir/file.go is a submodule.",
		mergegit.SubmoduleInConflict: "dir/file.go is a submodule. Press x in Files to choose which commit to use.",
		mergegit.NotRegular:          "dir/file.go is not a regular file, so the merge editor can't show it.",
		mergegit.FolderNotInRepo:     "dir is not a directory inside the repository, so dir/file.go can't be opened.",
		mergegit.NotHash:             "Enter a commit hash, branch or tag.",
		mergegit.NoSuchCommit:        "\"dir/file.go\" is not a commit, branch or tag in this repository.",
		mergegit.NotMerge:            "This is not a merge commit.",
		mergegit.TooManyParents:      "Only merges with two parents are supported by this program. This merge commit has 4 parents.",
		mergegit.NoCommonHistory:     "The two parents of this merge have no common history, so it can't be reviewed.",
		mergegit.MergeBases:          "Only merges with one merge base are supported by this program. This merge has 2 merge bases.",
		mergegit.ReadOnly:            "Final is a commit here, so it can't be edited.",
		mergegit.WorkingChanged:      "The working file has changed since you started editing.",
		mergegit.IndexStaged:         "Not saved: dir/file.go was staged outside this editor, so Git no longer lists it as conflicted.",
		mergegit.IndexRemoved:        "Not saved: dir/file.go was removed from the index outside this editor.",
		mergegit.IndexChanged:        "Not saved: the base, current or incoming version of dir/file.go in the index is no longer the one you opened.",
	}
	wantView := map[mergeview.Reason]string{
		mergeview.MarkersDamaged:      "The conflict markers at line 7 are incomplete or damaged.",
		mergeview.MixedConflict:       "The selection includes lines inside and outside a conflict. Select one or the other.",
		mergeview.PartialConflict:     "Select the whole conflict. Once it is resolved, you can take single lines.",
		mergeview.EditAcrossConflicts: "This edit reaches into another conflict. Edit one at a time.",
		mergeview.NoLinesToInsert:     "There are no lines to insert.",
		mergeview.InsertIntoConflict:  "Take J, K or Base first, then insert lines.",
		mergeview.OnlyFinalEditable:   "Only Final can be edited.",
		mergeview.FinalCommitEdit:     "Final is a commit here, so it can't be edited.",
		mergeview.FinalCommitTake:     "Final is a commit here, so it can't be changed.",
		mergeview.NoFinalPane:         "This layout doesn't show Final. Choose another layout with \\ to take changes.",
		mergeview.TakeInText:          "Press Space to go back to selecting rows, then take changes.",
		mergeview.PartialLine:         "Select whole lines to take changes.",
		mergeview.FocusToInsert:       "Focus J, K or Base to insert lines from it.",
		mergeview.OnlyMergeTake:       "Only the merge commit's lines can be taken here (x m).",
		mergeview.PressEscFirst:       "Press Esc to stop editing first.",
		mergeview.ExternalWithEdits:   "Save or discard your edits before you open the merge tool.",
		mergeview.NothingToSave:       "The working file has no unsaved changes.",
	}

	// Every reason is in the table, so that a new one is not left out.
	assert.Len(t, wantGit, len(mergegit.Reasons()))
	assert.Len(t, wantView, len(mergeview.Reasons()))

	for _, reason := range mergegit.Reasons() {
		var err error = mergegit.Refusal{Reason: reason, Path: path, Folder: folder, Count: 4}
		if reason == mergegit.MergeBases {
			err = mergegit.Refusal{Reason: reason, Path: path, Folder: folder, Count: 2}
		}
		assert.Equal(t, wantGit[reason], mergeMessage(tr, err), "reason %d", reason)
	}
	for _, reason := range mergeview.Reasons() {
		err := mergeview.Refusal{Reason: reason, Line: 7}
		assert.Equal(t, wantView[reason], mergeMessage(tr, err), "reason %d", reason)
	}
}

func TestMergeMessageOfAnotherErrorIsItsOwnText(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	err := fmt.Errorf("git status: fatal: not a repository")
	assert.Equal(t, err.Error(), mergeMessage(tr, err))
	assert.Equal(t, "Bug in lazygitk: something (file.go:1)", mergeMessage(tr, fmt.Errorf("Bug in lazygitk: something (file.go:1)")))
}

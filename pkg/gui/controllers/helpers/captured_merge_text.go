package helpers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// The question, the counts and the reasons of the captured merge. They read the
// flow, and change nothing.

// mergeNames returns the source and the current branch as the menu names them.
func (flow *capturedMergeFlow) mergeNames() (source, head string) {
	target := flow.review.Target()
	return promptmark.RefAs(target.SourceRef(), ShortBranchName(target.SourceRef())), promptmark.Branch(ShortBranchName(target.HeadRef()))
}

// mergePrompt asks the question and says how the source differs from the
// current branch. A tracking merge keeps its own prompt, which says the same.
func (flow *capturedMergeFlow) mergePrompt() string {
	c := flow.repository.c
	var text string
	if flow.trackingComparison != nil {
		target := flow.review.Target()
		text = TrackingPrompt(c.Tr, ShortBranchName(target.HeadRef()), target.HeadOID(), target.SourceRef(), target.SourceOID(), *flow.trackingComparison)
	} else {
		source, head := flow.mergeNames()
		text = fmt.Sprintf(c.Tr.BranchActionMergeQuestion, source, head) + "\n\n" + mergeCountLine(c.Tr, source, head, flow.review.CanFastForward(), flow.review.SourceOnlyCount())
	}
	args := flow.review.Arguments()
	if len(args) > 0 {
		quoted := make([]string, len(args))
		for i, arg := range args {
			quoted[i] = fmt.Sprintf("%q", arg)
		}
		text += fmt.Sprintf(c.Tr.BranchActionMergeOptions, strings.Join(quoted, " "))
	}
	return text
}

// mergeCountLine says what the merge brings in: the commits the source has
// that the current branch lacks. A fast-forward moves the current branch by them.
func mergeCountLine(tr *i18n.TranslationSet, source, head string, fastForward bool, count int) string {
	if fastForward {
		if count == 1 {
			return fmt.Sprintf(tr.BranchActionMergeFastForwardOne, head)
		}
		return fmt.Sprintf(tr.BranchActionMergeFastForward, head, count)
	}
	if count == 1 {
		return fmt.Sprintf(tr.BranchActionMergeDivergedOne, source, head)
	}
	return fmt.Sprintf(tr.BranchActionMergeDiverged, source, count, head)
}

// mergeFastForwardRefusal says why a fast-forward is not possible: the current
// branch has commits that the source lacks, so it can't move forward.
func mergeFastForwardRefusal(tr *i18n.TranslationSet, head, source string, count int) string {
	if count == 1 {
		return fmt.Sprintf(tr.BranchActionMergeFastForwardRefusedOne, head, source)
	}
	return fmt.Sprintf(tr.BranchActionMergeFastForwardRefused, head, count, source)
}

// refusal says in the user's words why a merge could not be prepared or started.
func (flow *capturedMergeFlow) refusal(err error) error {
	c := flow.repository.c
	var reserved git_commands.BranchReservedError
	switch {
	case errors.As(err, &reserved):
		return errors.New(BranchReservationText(c, "merge", reserved.Name, reserved.Reservation))
	case errors.Is(err, git_commands.ErrSquashStagedChanges):
		return errors.New(c.Tr.SquashMergeStagedDisabled)
	}
	return err
}

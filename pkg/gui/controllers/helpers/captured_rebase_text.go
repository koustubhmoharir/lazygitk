package helpers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// The counts, the reasons and the lines of a rebase, shared by the captured
// rebase and the rebase onto a selected commit. They change nothing.

// RebaseCountLine says how many commits the rebase replays. When there are none,
// head has no commits of its own, so it moves to target. A pushed line follows
// when the tracking branch already has some of them.
func RebaseCountLine(tr *i18n.TranslationSet, head, target string, counts git_commands.RebasedCommits) string {
	var line string
	switch counts.Count {
	case 0:
		line = fmt.Sprintf(tr.BranchActionRebaseNoOwnCommits, head, target)
	case 1:
		line = tr.BranchActionRebaseCountOne
	default:
		line = fmt.Sprintf(tr.BranchActionRebaseCount, counts.Count)
	}
	if pushed := RebasePushedLine(tr, counts); pushed != "" {
		line += " " + pushed
	}
	return line
}

// RebasePushedLine says that some replayed commits are already on the tracking
// branch, so a rebase of them needs a force push. It is empty when none are.
func RebasePushedLine(tr *i18n.TranslationSet, counts git_commands.RebasedCommits) string {
	remote := promptmark.RemoteBranch(counts.Tracking)
	switch {
	case counts.Published == 0:
		return ""
	case counts.Published == 1 && counts.Count == 1:
		return fmt.Sprintf(tr.BranchActionRebasePublishedOne, remote)
	case counts.Published == counts.Count:
		return fmt.Sprintf(tr.BranchActionRebasePublished, remote)
	case counts.Published == 1:
		return fmt.Sprintf(tr.BranchActionRebasePublishedOneOf, remote)
	default:
		return fmt.Sprintf(tr.BranchActionRebasePublishedSome, counts.Published, remote)
	}
}

// rebaseMarkedBaseLine says which commits a rebase from the marked base replays.
func rebaseMarkedBaseLine(tr *i18n.TranslationSet, base string, counts git_commands.RebasedCommits) string {
	hash := promptmark.Hash(utils.ShortHash(base))
	var line string
	switch counts.Count {
	case 0:
		line = fmt.Sprintf(tr.BranchActionRebaseMarkedBaseNone, hash)
	case 1:
		line = fmt.Sprintf(tr.BranchActionRebaseMarkedBaseOne, hash)
	default:
		line = fmt.Sprintf(tr.BranchActionRebaseMarkedBase, counts.Count, hash)
	}
	if pushed := RebasePushedLine(tr, counts); pushed != "" {
		line += " " + pushed
	}
	return line
}

// RebaseMergeLine says what happens to the merge commits among the replayed
// ones. An ordinary rebase leaves them out; preserving merges redoes them.
func RebaseMergeLine(tr *i18n.TranslationSet, preserveMerges bool, merges int) string {
	switch {
	case merges == 0:
		return ""
	case preserveMerges && merges == 1:
		return tr.SelectedRebaseMergeRedoneOne
	case preserveMerges:
		return fmt.Sprintf(tr.SelectedRebaseMergeRedone, merges)
	case merges == 1:
		return tr.SelectedRebaseMergeLeftOutOne
	default:
		return fmt.Sprintf(tr.SelectedRebaseMergeLeftOut, merges)
	}
}

// RebaseRefusal names a reserved branch, as the other branch actions do.
func RebaseRefusal(c *HelperCommon, err error) error {
	var reserved git_commands.BranchReservedError
	if errors.As(err, &reserved) {
		return errors.New(BranchReservationText(c, "rebase", reserved.Name, reserved.Reservation))
	}
	return err
}

// SelectedRebasePrompt is the confirmation of a rebase onto a selected commit.
// Rebasing onto a commit that HEAD already contains rewrites nothing, unless
// merge commits are left out, so such a rebase says only that.
func SelectedRebasePrompt(tr *i18n.TranslationSet, head, target string, plan git_commands.SelectedCommitRebasePlan) string {
	question := fmt.Sprintf(tr.BranchActionRebaseQuestion, promptmark.Branch(head), target)
	if plan.Contained() && (plan.PreserveMerges() || plan.MergeCommits() == 0) {
		return question + "\n\n" + fmt.Sprintf(tr.BranchActionRebaseNothingChanged, promptmark.Branch(head), target)
	}
	var paragraphs []string
	// Leaving out a merge can keep every other commit as it is; then only the merge line is true.
	if plan.Rebased().Count > 0 || plan.MergeCommits() == 0 {
		paragraphs = append(paragraphs, RebaseCountLine(tr, promptmark.Branch(head), target, plan.Rebased()))
	}
	if merges := RebaseMergeLine(tr, plan.PreserveMerges(), plan.MergeCommits()); merges != "" {
		paragraphs = append(paragraphs, merges)
	}
	return question + "\n\n" + strings.Join(paragraphs, "\n\n")
}

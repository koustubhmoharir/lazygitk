package helpers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// Fork: the question of a reset of the current HEAD (docs-master/fork/Guide.md).
// The paragraphs are: the question, what the reset does to the commit HEAD is at,
// what happens to the index and working tree, and the operation it ends. These
// functions only build text, from facts that the flow read on a worker, so that
// every combination can be tested.

// resetWording is what a reset of HEAD to a target says.
type resetWording struct {
	// Mode is "soft", "mixed" or "hard". The menu's prompt has no mode: "".
	Mode string
	// Current is the short name of the current branch; "" when HEAD is detached.
	Current string
	// Unborn says that the current branch has no commit yet.
	Unborn bool
	// SourceName and SourceRef name a branch or tag source; both are "" for a commit.
	SourceName, SourceRef string
	// Target and Head are the commit labels of the target and of HEAD; Head is ""
	// when unborn.
	Target, Head string
	// Same says that the target is the commit HEAD is at.
	Same bool
	// Unreachable counts the commits that the reset leaves on no branch.
	Unreachable int
	// TrackedChanges and StagedChanges say what the working tree and index hold.
	TrackedChanges, StagedChanges bool
	// Overwrite says that untracked or ignored files are at risk, which the question names.
	Overwrite bool
	// Ends is the operation the reset ends: "merge", "cherry-pick", "revert" or "".
	Ends string
}

// resetQuestion is the question without its overwrite choice and question mark.
// The source comes before the target in the named forms.
func resetQuestion(tr *i18n.TranslationSet, w resetWording) string {
	named := w.SourceRef != ""
	switch {
	case w.Unborn && named:
		return fmt.Sprintf(tr.ResetQuestionUnbornNamed, promptmark.Branch(w.Current), promptmark.RefAs(w.SourceRef, w.SourceName), w.Target)
	case w.Unborn:
		return fmt.Sprintf(tr.ResetQuestionUnborn, promptmark.Branch(w.Current), w.Target)
	case w.Current == "" && named:
		return fmt.Sprintf(tr.ResetQuestionDetachedNamed, promptmark.RefAs(w.SourceRef, w.SourceName), w.Target)
	case w.Current == "":
		return fmt.Sprintf(tr.ResetQuestionDetached, w.Target)
	case named:
		return fmt.Sprintf(tr.ResetQuestionNamed, promptmark.Branch(w.Current), promptmark.RefAs(w.SourceRef, w.SourceName), w.Target)
	default:
		return fmt.Sprintf(tr.ResetQuestion, promptmark.Branch(w.Current), w.Target)
	}
}

// resetAskedQuestion is the paragraph of the question with the overwrite choice, ending in "?".
func resetAskedQuestion(tr *i18n.TranslationSet, w resetWording) string {
	suffix := ""
	if w.Overwrite {
		suffix = tr.ResetOverwriteSuffix
	}
	return resetQuestion(tr, w) + suffix + "?"
}

// resetSameQuestion is the question for a target that HEAD is already at, and
// whether anything would be reset at all. A hard reset discards the tracked
// changes, a mixed one unstages them; otherwise the operation's end is the reason.
func resetSameQuestion(tr *i18n.TranslationSet, w resetWording) (question string, anything bool) {
	switch {
	case w.Mode == "hard" && w.TrackedChanges && w.Overwrite:
		return tr.ResetDiscardTrackedOverwrite, true
	case w.Mode == "hard" && w.TrackedChanges:
		return tr.ResetDiscardTracked, true
	case w.Mode == "mixed" && w.StagedChanges:
		return tr.ResetUnstageAll, true
	case w.Ends != "":
		return resetAskedQuestion(tr, w), true
	}
	return resetAskedQuestion(tr, w), false
}

// resetPrompt is the prompt of a reset that is asked about, with its mode.
func resetPrompt(tr *i18n.TranslationSet, w resetWording) string {
	if w.Same {
		question, _ := resetSameQuestion(tr, w)
		return JoinParagraphs(question, overwriteExplanation(tr, w), resetEnds(tr, w.Ends, false))
	}
	return JoinParagraphs(resetAskedQuestion(tr, w), overwriteExplanation(tr, w),
		resetCurrentLine(tr, w), resetEffect(tr, w), resetEnds(tr, w.Ends, false))
}

// resetMenuPrompt is the prompt of the reset menu: the question, what the commit
// is, and what a mixed or hard reset ends. The modes' effects are in the tooltips.
func resetMenuPrompt(tr *i18n.TranslationSet, w resetWording) string {
	w.Overwrite = false
	return JoinParagraphs(resetAskedQuestion(tr, w), resetCurrentLine(tr, w), resetEnds(tr, w.Ends, true))
}

func overwriteExplanation(tr *i18n.TranslationSet, w resetWording) string {
	if !w.Overwrite {
		return ""
	}
	return tr.ResetIgnoredPrompt
}

// resetCurrentLine says where the current branch, or HEAD, is now, and how many
// commits a reset would make unreachable. It is "" when HEAD does not move.
func resetCurrentLine(tr *i18n.TranslationSet, w resetWording) string {
	if w.Unborn || w.Same {
		return ""
	}
	var line string
	if w.Current == "" {
		line = fmt.Sprintf(tr.ResetHeadAt, w.Head)
	} else {
		line = fmt.Sprintf(tr.ResetCurrentAt, promptmark.Branch(w.Current), w.Head)
	}
	if unreachable := resetUnreachableLine(tr, w); unreachable != "" {
		line += " " + unreachable
	}
	return line
}

// resetUnreachableLine is "" when no commit would become unreachable. HEAD's own
// commits are counted as the branch's are; a detached HEAD has no branch to say so.
func resetUnreachableLine(tr *i18n.TranslationSet, w resetWording) string {
	if w.Current != "" {
		return MoveUnreachableLine(tr, w.Unreachable)
	}
	switch {
	case w.Unreachable == 0:
		return ""
	case w.Unreachable == 1:
		return fmt.Sprintf(tr.BranchActionDeleteUnreachableOne, 1)
	default:
		return fmt.Sprintf(tr.BranchActionDeleteUnreachableMany, w.Unreachable)
	}
}

// resetEffect says what the mode does to the index and working tree.
func resetEffect(tr *i18n.TranslationSet, w resetWording) string {
	switch w.Mode {
	case "soft":
		return tr.ResetEffectSoft
	case "mixed":
		return tr.ResetEffectMixed
	case "hard":
		if w.TrackedChanges {
			return tr.ResetEffectHard + " " + tr.ResetLosesTracked
		}
		return tr.ResetEffectHard
	}
	return ""
}

// resetEnds says which operation is ended. In the menu the sentence names the
// mixed and hard resets, which are the ones that end a merge in progress.
func resetEnds(tr *i18n.TranslationSet, ends string, menu bool) string {
	switch ends {
	case "merge":
		if menu {
			return tr.ResetMenuEndsMerge
		}
		return tr.ResetEndsMerge
	case "cherry-pick":
		if menu {
			return tr.ResetMenuEndsCherryPick
		}
		return tr.ResetEndsCherryPick
	case "revert":
		if menu {
			return tr.ResetMenuEndsRevert
		}
		return tr.ResetEndsRevert
	}
	return ""
}

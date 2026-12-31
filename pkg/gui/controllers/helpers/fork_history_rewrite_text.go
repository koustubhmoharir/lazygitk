package helpers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/i18n"
)

// The questions of the commands that rewrite history from the Commits pane. The
// pushed line is the one of a rebase, so that a drop, an amend and a rebase say
// the same about published commits.

// RewrittenText says which commits after the changed ones are rebased, and how many
// of the rewritten commits are already published. several is set when more than one
// commit is changed, which the sentence names as "them". It is "" when nothing is
// rewritten.
func RewrittenText(tr *i18n.TranslationSet, counts git_commands.RewrittenCommits, several bool) string {
	var parts []string
	if sentence := rewrittenSentence(tr, counts.Others, several); sentence != "" {
		parts = append(parts, sentence)
	}
	if pushed := RebasePushedLine(tr, counts.Pushed()); pushed != "" {
		parts = append(parts, pushed)
	}
	return strings.Join(parts, " ")
}

func rewrittenSentence(tr *i18n.TranslationSet, others int, several bool) string {
	switch {
	case others == 0:
		return ""
	case several && others == 1:
		return tr.HistoryRewrittenOneAfterThem
	case several:
		return fmt.Sprintf(tr.HistoryRewrittenManyAfterThem, others)
	case others == 1:
		return tr.HistoryRewrittenOneAfterIt
	default:
		return fmt.Sprintf(tr.HistoryRewrittenManyAfterIt, others)
	}
}

// DropOptions describes what dropping the captured commits removes.
type DropOptions struct {
	// Label names the commit when one is dropped. It is a CommitLabel.
	Label string
	// Count is the number of dropped commits.
	Count int
	// Several is set for more than one commit, and for a collapsed row.
	Several bool
	// Merge is set when the dropped commit is a merge.
	Merge bool
	// Merged describes the commits that the merge brought in. Only a merge has them.
	Merged git_commands.MergedCommits
	// MergedTip is the CommitLabel of the merged line's tip, "" when there is none.
	MergedTip string
	// Rewritten is what dropping the commits rewrites.
	Rewritten git_commands.RewrittenCommits
}

// DropPrompt is the question of a drop: the commits, then what else leaves or is
// rewritten.
func DropPrompt(tr *i18n.TranslationSet, opts DropOptions) string {
	var question string
	switch {
	case opts.Merge:
		question = fmt.Sprintf(tr.DropMergePrompt, opts.Label)
	case opts.Several:
		question = fmt.Sprintf(tr.DropCommitsPrompt, opts.Count)
	default:
		question = fmt.Sprintf(tr.DropOnePrompt, opts.Label)
	}
	rewritten := RewrittenText(tr, opts.Rewritten, opts.Several)
	if !opts.Merge {
		if rewritten == "" {
			return question
		}
		return question + "\n\n" + rewritten
	}
	// The merged commits and the rewritten ones are one paragraph: the merge's
	// consequences are told together.
	var paragraph string
	if opts.Merged.Leaving > 0 {
		paragraph = mergedSentence(tr, opts.Merged, opts.MergedTip)
	}
	if rewritten != "" {
		if paragraph != "" {
			paragraph += " "
		}
		paragraph += rewritten
	}
	if paragraph == "" {
		return question
	}
	return question + "\n\n" + paragraph
}

// mergedSentence says which commits a dropped merge takes out of the branch. When
// all of them leave, the tip is named if there is one, which is not so for an octopus
// merge. When only some leave, the sentence counts them and names no tip.
func mergedSentence(tr *i18n.TranslationSet, merged git_commands.MergedCommits, tip string) string {
	switch {
	case merged.Leaving < merged.Count && merged.Leaving == 1:
		return fmt.Sprintf(tr.DropMergedSomeOne, merged.Count)
	case merged.Leaving < merged.Count:
		return fmt.Sprintf(tr.DropMergedSomeMany, merged.Leaving, merged.Count)
	case merged.Count == 1 && tip != "":
		return fmt.Sprintf(tr.DropMergedOneWithTip, tip)
	case merged.Count == 1:
		return tr.DropMergedOne
	case tip != "":
		return fmt.Sprintf(tr.DropMergedManyWithTip, merged.Count, tip)
	default:
		return fmt.Sprintf(tr.DropMergedMany, merged.Count)
	}
}

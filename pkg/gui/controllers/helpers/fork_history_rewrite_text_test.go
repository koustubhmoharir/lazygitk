package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

func TestMoveUnreachableLinePlurals(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	for _, tc := range []struct {
		count int
		want  string
	}{
		{0, ""},
		{1, "1 of its commits would become unreachable from any branch."},
		{2, "2 of its commits would become unreachable from any branch."},
		{12, "12 of its commits would become unreachable from any branch."},
	} {
		assert.Equal(t, tc.want, promptmark.Strip(MoveUnreachableLine(tr, tc.count)), "count %d", tc.count)
	}
}

func TestRewrittenTextPlurals(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	for _, tc := range []struct {
		name    string
		counts  git_commands.RewrittenCommits
		several bool
		want    string
	}{
		{name: "nothing rewritten", counts: git_commands.RewrittenCommits{Count: 1}, want: ""},
		{name: "one after it", counts: git_commands.RewrittenCommits{Others: 1, Count: 2}, want: "The commit after it will be rebased."},
		{name: "several after it", counts: git_commands.RewrittenCommits{Others: 4, Count: 5}, want: "The 4 commits after it will be rebased."},
		{name: "one after them", counts: git_commands.RewrittenCommits{Others: 1, Count: 3}, several: true, want: "The commit after them will be rebased."},
		{name: "several after them", counts: git_commands.RewrittenCommits{Others: 4, Count: 6}, several: true, want: "The 4 commits after them will be rebased."},
		{
			name:   "pushed beside rebased",
			counts: git_commands.RewrittenCommits{Others: 4, Count: 5, Published: 2, Tracking: "origin/main"},
			want:   "The 4 commits after it will be rebased. 2 of these commits are already on origin/main, so you will have to force push.",
		},
		{
			name:   "pushed without rebase",
			counts: git_commands.RewrittenCommits{Count: 1, Published: 1, Tracking: "origin/main"},
			want:   "This commit is already on origin/main, so you will have to force push.",
		},
		{
			name:    "all published, several dropped",
			counts:  git_commands.RewrittenCommits{Others: 1, Count: 3, Published: 3, Tracking: "origin/main"},
			several: true,
			want:    "The commit after them will be rebased. These commits are already on origin/main, so you will have to force push.",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, promptmark.Strip(RewrittenText(tr, tc.counts, tc.several)))
		})
	}
}

func TestDropPromptForms(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	label := `1a2b3c4d "Subject"`
	tip := `9f8e7d6c "Subject"`
	for _, tc := range []struct {
		name string
		opts DropOptions
		want string
	}{
		{name: "one commit", opts: DropOptions{Label: label, Count: 1}, want: `Drop 1a2b3c4d "Subject"?`},
		{name: "several commits", opts: DropOptions{Count: 3, Several: true}, want: "Drop 3 commits?"},
		{name: "two commits", opts: DropOptions{Count: 2, Several: true}, want: "Drop 2 commits?"},
		{
			name: "several with rebase",
			opts: DropOptions{Count: 2, Several: true, Rewritten: git_commands.RewrittenCommits{Others: 1, Count: 3}},
			want: "Drop 2 commits?\n\nThe commit after them will be rebased.",
		},
		{
			name: "one with pushed commits",
			opts: DropOptions{Label: label, Count: 1, Rewritten: git_commands.RewrittenCommits{Others: 2, Count: 3, Published: 2, Tracking: "origin/x"}},
			want: `Drop 1a2b3c4d "Subject"?` + "\n\nThe 2 commits after it will be rebased. 2 of these commits are already on origin/x, so you will have to force push.",
		},
		{name: "merge without merged commits", opts: DropOptions{Label: label, Count: 1, Merge: true}, want: `Drop the merge 1a2b3c4d "Subject"?`},
		{name: "merge with one merged commit", opts: DropOptions{Label: label, Count: 1, Merge: true, Merged: git_commands.MergedCommits{Count: 1, Leaving: 1, Tip: "x"}, MergedTip: tip},
			want: `Drop the merge 1a2b3c4d "Subject"?` + "\n\n" + `The commit it merged, 9f8e7d6c "Subject", will also leave this branch.`},
		{name: "merge with several merged commits", opts: DropOptions{Label: label, Count: 1, Merge: true, Merged: git_commands.MergedCommits{Count: 5, Leaving: 5, Tip: "x"}, MergedTip: tip},
			want: `Drop the merge 1a2b3c4d "Subject"?` + "\n\n" + `The 5 commits it merged, up to 9f8e7d6c "Subject", will also leave this branch.`},
		{name: "octopus merge names no tip", opts: DropOptions{Label: label, Count: 1, Merge: true, Merged: git_commands.MergedCommits{Count: 5, Leaving: 5}},
			want: `Drop the merge 1a2b3c4d "Subject"?` + "\n\n" + "The 5 commits it merged will also leave this branch."},
		{name: "octopus merge with one merged commit", opts: DropOptions{Label: label, Count: 1, Merge: true, Merged: git_commands.MergedCommits{Count: 1, Leaving: 1}},
			want: `Drop the merge 1a2b3c4d "Subject"?` + "\n\n" + "The commit it merged will also leave this branch."},
		{
			name: "merge with merged commits and rebase",
			opts: DropOptions{Label: label, Count: 1, Merge: true, Merged: git_commands.MergedCommits{Count: 5, Leaving: 5, Tip: "x"}, MergedTip: tip,
				Rewritten: git_commands.RewrittenCommits{Others: 4, Count: 5}},
			want: `Drop the merge 1a2b3c4d "Subject"?` + "\n\n" + `The 5 commits it merged, up to 9f8e7d6c "Subject", will also leave this branch. The 4 commits after it will be rebased.`,
		},
		{name: "merge whose merged commits all stay", opts: DropOptions{Label: label, Count: 1, Merge: true, Merged: git_commands.MergedCommits{Count: 3, Leaving: 0, Tip: "x"}, MergedTip: tip},
			want: `Drop the merge 1a2b3c4d "Subject"?`},
		{name: "merge with some merged commits leaving", opts: DropOptions{Label: label, Count: 1, Merge: true, Merged: git_commands.MergedCommits{Count: 5, Leaving: 2, Tip: "x"}, MergedTip: tip},
			want: `Drop the merge 1a2b3c4d "Subject"?` + "\n\n" + "2 of the 5 commits it merged will also leave this branch."},
		{name: "merge with one of several merged commits leaving", opts: DropOptions{Label: label, Count: 1, Merge: true, Merged: git_commands.MergedCommits{Count: 5, Leaving: 1, Tip: "x"}, MergedTip: tip},
			want: `Drop the merge 1a2b3c4d "Subject"?` + "\n\n" + "1 of the 5 commits it merged will also leave this branch."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, promptmark.Strip(DropPrompt(tr, tc.opts)))
		})
	}
}

package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

func TestRebaseCountLineSingularAndPlural(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	for _, tc := range []struct {
		name   string
		counts git_commands.RebasedCommits
		want   string
	}{
		{"no commits of its own", git_commands.RebasedCommits{Count: 0}, "x has no commits of its own, so it will move to main."},
		{"one commit", git_commands.RebasedCommits{Count: 1}, "1 commit will be rebased."},
		{"several commits", git_commands.RebasedCommits{Count: 4}, "4 commits will be rebased."},
		{"one pushed commit", git_commands.RebasedCommits{Count: 1, Published: 1, Tracking: "origin/x"}, "1 commit will be rebased. This commit is already on origin/x, so you will have to force push."},
		{"all pushed", git_commands.RebasedCommits{Count: 3, Published: 3, Tracking: "origin/x"}, "3 commits will be rebased. These commits are already on origin/x, so you will have to force push."},
		{"one of several pushed", git_commands.RebasedCommits{Count: 3, Published: 1, Tracking: "origin/x"}, "3 commits will be rebased. 1 of these commits is already on origin/x, so you will have to force push."},
		{"some of several pushed", git_commands.RebasedCommits{Count: 4, Published: 2, Tracking: "origin/x"}, "4 commits will be rebased. 2 of these commits are already on origin/x, so you will have to force push."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, promptmark.Strip(RebaseCountLine(tr, "x", "main", tc.counts)))
		})
	}
}

func TestRebasePushedLineIsEmptyWithoutPushedCommits(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	assert.Equal(t, "", RebasePushedLine(tr, git_commands.RebasedCommits{Count: 2, Tracking: "origin/x"}))
}

func TestRebaseMarkedBaseLineSingularAndPlural(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	base := "1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d"
	for _, tc := range []struct {
		name   string
		counts git_commands.RebasedCommits
		want   string
	}{
		{"none", git_commands.RebasedCommits{Count: 0}, "No commits after the marked base 1a2b3c4d will be rebased."},
		{"one", git_commands.RebasedCommits{Count: 1}, "Only the commit after the marked base 1a2b3c4d will be rebased."},
		{"two", git_commands.RebasedCommits{Count: 2}, "Only the 2 commits after the marked base 1a2b3c4d will be rebased."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, promptmark.Strip(rebaseMarkedBaseLine(tr, base, tc.counts)))
		})
	}
}

func TestRebaseMergeLineSingularAndPlural(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	assert.Equal(t, "", RebaseMergeLine(tr, false, 0))
	assert.Equal(t, "", RebaseMergeLine(tr, true, 0))
	assert.Equal(t, "Its 1 merge commit will be left out. Changes made by hand in it will be lost.", RebaseMergeLine(tr, false, 1))
	assert.Equal(t, "Its 2 merge commits will be left out. Changes made by hand in them will be lost.", RebaseMergeLine(tr, false, 2))
	assert.Equal(t, "Its 1 merge will be done again. Conflicts may have to be resolved again.", RebaseMergeLine(tr, true, 1))
	assert.Equal(t, "Its 2 merges will be done again. Conflicts may have to be resolved again.", RebaseMergeLine(tr, true, 2))
}

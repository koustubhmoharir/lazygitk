package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

func TestRestoreQuestion(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	plan := func(action git_commands.RestoreAction, source, destination string, lost bool) *git_commands.FileRestore {
		return &git_commands.FileRestore{Action: action, SourcePath: source, Destination: destination, UnstagedLost: lost}
	}
	stagedPaths := func(paths ...string) func(string) bool {
		return func(path string) bool {
			for _, p := range paths {
				if p == path {
					return true
				}
			}
			return false
		}
	}
	noneStaged := stagedPaths()

	scenarios := []struct {
		name   string
		plans  []*git_commands.FileRestore
		staged func(string) bool
		title  string
		want   string
	}{
		{
			name:   "one file, nothing lost",
			plans:  []*git_commands.FileRestore{plan(git_commands.RestoreReplace, "a.txt", "a.txt", false)},
			staged: noneStaged,
			title:  "Restore this file?",
			want:   "From: abc1234 Subject\n\nReplace a.txt",
		},
		{
			name:   "one file, unstaged changes lost",
			plans:  []*git_commands.FileRestore{plan(git_commands.RestoreDelete, "a.txt", "a.txt", true)},
			staged: noneStaged,
			title:  "Restore this file?",
			want:   "From: abc1234 Subject\n\nDelete a.txt\n\n" + "Unstaged changes in it will be lost.",
		},
		{
			name: "several files with every kind of action, a rename, losses and staged changes",
			plans: []*git_commands.FileRestore{
				plan(git_commands.RestoreReplace, "a.txt", "a.txt", true),
				plan(git_commands.RestoreDelete, "b.txt", "b.txt", false),
				plan(git_commands.RestoreCreate, "c.txt", "c.txt", false),
				plan(git_commands.RestoreAbsent, "d.txt", "d.txt", false),
				plan(git_commands.RestoreReplace, "old.txt", "new.txt", false),
			},
			staged: stagedPaths("b.txt"),
			title:  "Restore these files?",
			want: "From: abc1234 Subject\n\n" +
				"Replace a.txt\nDelete b.txt\nCreate c.txt\nd.txt is already absent\nReplace new.txt from old.txt\n\n" +
				"Unstaged changes in them will be lost." + " Staged changes stay staged.",
		},
		{
			name: "several files, staged changes and no losses",
			plans: []*git_commands.FileRestore{
				plan(git_commands.RestoreReplace, "a.txt", "a.txt", false),
				plan(git_commands.RestoreCreate, "b.txt", "b.txt", false),
			},
			staged: stagedPaths("a.txt"),
			title:  "Restore these files?",
			want:   "From: abc1234 Subject\n\nReplace a.txt\nCreate b.txt\n\nStaged changes stay staged.",
		},
		{
			name:   "a file that is already absent, with nothing to lose",
			plans:  []*git_commands.FileRestore{plan(git_commands.RestoreAbsent, "a.txt", "a.txt", false)},
			staged: noneStaged,
			title:  "Restore this file?",
			want:   "From: abc1234 Subject\n\na.txt is already absent",
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			title, prompt := restoreQuestion(tr, "abc1234 Subject", s.plans, s.staged)
			assert.Equal(t, s.title, title)
			assert.Equal(t, s.want, promptmark.Strip(prompt))
			assert.Contains(t, prompt, promptmark.Label("From:"))
		})
	}
}

func TestPullRequestCopiedToast(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	assert.Equal(t, "Copied the pull request's URL", pullRequestCopiedToast(tr, true))
	assert.Equal(t, "Copied the URL that creates a pull request", pullRequestCopiedToast(tr, false))
}

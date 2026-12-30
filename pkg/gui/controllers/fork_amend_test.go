package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stefanhaller/git-todo-parser/todo"
	"github.com/stretchr/testify/assert"
)

func TestAmendRefusal(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	tests := []struct {
		name         string
		state        models.WorkingTreeState
		hasUnmerged  bool
		expectedText string
	}{
		{
			name:         "merge",
			state:        models.WorkingTreeState{Merging: true},
			expectedText: "A commit can't be amended during a merge. Continue or abort the merge first.",
		},
		{
			name:         "cherry-pick stopped on its pick",
			state:        models.WorkingTreeState{CherryPicking: true},
			expectedText: "A commit can't be amended during a cherry-pick. Continue or abort the cherry-pick first.",
		},
		{
			name:  "cherry-pick sequence paused after a committed pick is allowed",
			state: models.WorkingTreeState{CherryPicking: true, SequencePaused: true},
		},
		{
			name:         "unmerged files during a rebase",
			state:        models.WorkingTreeState{Rebasing: true},
			hasUnmerged:  true,
			expectedText: "Some files still have conflicts. Resolve and stage them before you amend.",
		},
		{
			name:         "merge reason goes before unmerged files",
			state:        models.WorkingTreeState{Merging: true},
			hasUnmerged:  true,
			expectedText: "A commit can't be amended during a merge. Continue or abort the merge first.",
		},
		{
			name:  "rebase conflict with everything staged",
			state: models.WorkingTreeState{Rebasing: true},
		},
		{
			name:  "revert conflict with everything staged",
			state: models.WorkingTreeState{Reverting: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := amendRefusal(tr, tt.state, tt.hasUnmerged)
			if tt.expectedText == "" {
				assert.Nil(t, reason)
			} else {
				assert.NotNil(t, reason)
				assert.Equal(t, tt.expectedText, reason.Text)
			}
		})
	}
}

func TestAmendConflictKindOf(t *testing.T) {
	const onto = "1111111111111111111111111111111111111111"
	const head = "2222222222222222222222222222222222222222"
	tests := []struct {
		name     string
		action   todo.TodoCommand
		onto     string
		expected amendConflictKind
	}{
		{"pick", todo.Pick, "", amendConflictRebase},
		{"pick on another commit than onto", todo.Pick, onto, amendConflictRebase},
		{"first pick, HEAD is onto", todo.Pick, head, amendConflictRebaseOnto},
		{"squash", todo.Squash, head, amendConflictSquash},
		{"fixup", todo.Fixup, head, amendConflictSquash},
		{"revert", todo.Revert, head, amendConflictRevert},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row := &models.Commit{Action: tt.action}
			assert.Equal(t, tt.expected, amendConflictKindOf(row, tt.onto, head))
		})
	}
}

func TestAmendConflictPrompt(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	conflicted := `h1234567 "fix the parser"`
	conflictedHash := "h1234567"
	head := `h7654321 "add tests"`

	tests := []struct {
		name     string
		kind     amendConflictKind
		expected string
	}{
		{
			name: "rebase",
			kind: amendConflictRebase,
			expected: "The rebase stopped at a conflict in " + conflicted + ".\n\n" +
				"Continuing will commit your resolution as that commit.\n\n" +
				"Amending will squash it into the previous commit, " + head + ". " +
				"The message and author of h1234567 will be lost. You can still continue the rebase afterwards.",
		},
		{
			name: "first pick of a rebase, onto HEAD",
			kind: amendConflictRebaseOnto,
			expected: "The rebase stopped at a conflict in " + conflicted + ".\n\n" +
				"Continuing will commit your resolution as that commit.\n\n" +
				"Amending will squash it into " + head + ", which is not one of the commits being rebased. " +
				"Your branch will get a changed copy of that commit instead of the original. " +
				"The message and author of h1234567 will be lost. You can still continue the rebase afterwards.",
		},
		{
			name: "squash",
			kind: amendConflictSquash,
			expected: "The rebase stopped at a conflict while squashing " + conflicted + " into " + head + ".\n\n" +
				"Continuing will squash your resolution into it and combine the messages as the rebase asks.\n\n" +
				"Amending will squash it too, but keep only the message of the previous commit. " +
				"You can still continue the rebase afterwards.",
		},
		{
			name: "revert",
			kind: amendConflictRevert,
			expected: "The revert of " + conflicted + " stopped at a conflict.\n\n" +
				"Continuing will commit your resolution as its own commit.\n\n" +
				"Amending will squash it into the previous commit, " + head + ", so the revert will have no commit of its own.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prompt := amendConflictPrompt(tr, tt.kind, conflicted, promptmark.Hash(conflictedHash), head)
			assert.Equal(t, tt.expected, promptmark.Strip(prompt))
		})
	}
}

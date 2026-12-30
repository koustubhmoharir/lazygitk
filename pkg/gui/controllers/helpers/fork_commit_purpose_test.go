package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/stretchr/testify/assert"
)

func TestNothingStagedQuestion(t *testing.T) {
	c := &HelperCommon{Common: common.NewDummyCommon()}
	helper := &WorkingTreeHelper{c: c}

	assert.Equal(t, "Nothing is staged. Stage all changes, including untracked files, and commit them?",
		helper.nothingStagedQuestion(CommitPurpose{}))

	amend := CommitPurpose{Amend: &AmendPurpose{Commit: `h1234567 "fix"`}}
	assert.Equal(t, `Nothing is staged. Stage all changes, including untracked files, and amend h1234567 "fix" with them?`,
		helper.nothingStagedQuestion(amend))

	amend.Amend.Note = "It is already on origin/main, so you will have to force push."
	assert.Equal(t, `Nothing is staged. Stage all changes, including untracked files, and amend h1234567 "fix" with them?`+
		"\n\nIt is already on origin/main, so you will have to force push.",
		helper.nothingStagedQuestion(amend))
}

func TestNothingStagedNestedRepositoryError(t *testing.T) {
	c := &HelperCommon{Common: common.NewDummyCommon()}
	helper := &WorkingTreeHelper{c: c}
	repository := &models.File{Path: "nested", DirectoryKind: models.NestedRepository}
	worktree := &models.File{Path: "wt", IsWorktree: true, DirectoryKind: models.NestedRepository}

	tests := []struct {
		name     string
		file     *models.File
		purpose  CommitPurpose
		expected string
	}{
		{
			name:     "commit, repository",
			file:     repository,
			expected: "Nothing is staged, and lazygitk can't stage everything, because nested is a Git repository of its own. Stage the files you want to commit, or ignore nested (i).",
		},
		{
			name:     "commit, worktree",
			file:     worktree,
			purpose:  CommitPurpose{},
			expected: "Nothing is staged, and lazygitk can't stage everything, because wt is a worktree. Stage the files you want to commit, or ignore wt (i).",
		},
		{
			name:     "amend, repository",
			file:     repository,
			purpose:  CommitPurpose{Amend: &AmendPurpose{}},
			expected: "Nothing is staged, and lazygitk can't stage everything, because nested is a Git repository of its own. Stage the files you want to amend with, or ignore nested (i).",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := helper.nothingStagedNestedRepositoryError(tt.file, tt.purpose)
			assert.EqualError(t, err, tt.expected)
		})
	}
}

func TestCommitFailedText(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	assert.Equal(t, "The commit failed. Git's output is in the command log (l).", commitFailedText(tr, tr.CommitFailedAction, "l"))
	assert.Equal(t, "Rewording failed. Git's output is in the command log.", commitFailedText(tr, tr.RewordFailedAction, ""))
	assert.Equal(t, "Amending failed. Git's output is in the command log (l).", commitFailedText(tr, tr.AmendFailedAction, "l"))
}

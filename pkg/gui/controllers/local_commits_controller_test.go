package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/stefanhaller/git-todo-parser/todo"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestFindCommitDragBlock(t *testing.T) {
	commit := func(hash string) *models.Commit {
		return models.NewCommit(&utils.StringPool{}, models.NewCommitOpts{Hash: hash})
	}
	identities := []commitDragIdentity{
		commitDragIdentityForCommit(commit("b")),
		commitDragIdentityForCommit(commit("c")),
	}

	t.Run("finds the original block after selection changes", func(t *testing.T) {
		commits := []*models.Commit{commit("a"), commit("b"), commit("c"), commit("d")}

		actual, startIndex, endIndex, found := findCommitDragBlock(commits, identities)

		assert.True(t, found)
		assert.Equal(t, commits[1:3], actual)
		assert.Equal(t, 1, startIndex)
		assert.Equal(t, 2, endIndex)
	})

	t.Run("rejects a block that is no longer contiguous", func(t *testing.T) {
		_, _, _, found := findCommitDragBlock(
			[]*models.Commit{commit("a"), commit("b"), commit("d"), commit("c")}, identities,
		)

		assert.False(t, found)
	})

	t.Run("rejects an ambiguous block", func(t *testing.T) {
		_, _, _, found := findCommitDragBlock(
			[]*models.Commit{commit("b"), commit("c"), commit("b"), commit("c")}, identities,
		)

		assert.False(t, found)
	})
}

func TestMoveLineReasonNamesTheCommand(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	assert.Equal(t, "An exec line can't be moved.", moveLineReason(tr, todo.Exec).Text)
	assert.Equal(t, "A merge line can't be moved.", moveLineReason(tr, todo.Merge).Text)
}

func TestNoOwnCommitsTextForEachReason(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	assert.Equal(t, "The latest commit is a merge, so there are no commits after it to rebase.", noOwnCommitsText(tr, git_commands.NoOwnCommitsHeadMerge))
	assert.Equal(t, "All commits of this branch are already on a main branch.", noOwnCommitsText(tr, git_commands.NoOwnCommitsOnMain))
	assert.Equal(t, "There is no merge or main branch below these commits to start the rebase from. Start from a selected commit instead.", noOwnCommitsText(tr, git_commands.NoOwnCommitsRoot))
}

package context

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestSubCommitsRangeOwnsSelection(t *testing.T) {
	pool := &utils.StringPool{}
	commit := func(hash string) *models.Commit {
		return models.NewCommit(pool, models.NewCommitOpts{Hash: hash})
	}
	commits := []*models.Commit{commit("a"), commit("b")}
	viewModel := &SubCommitsViewModel{
		ListViewModel: NewListViewModel(func() []*models.Commit { return commits }),
	}
	open := func(ref string, oldest string) {
		viewModel.SetRange(commit(ref), oldest)
		assert.Equal(t, oldest, viewModel.GetOldestCommit())
	}

	steps := []struct {
		ref, oldest string
		kept        bool
	}{
		{"a", "b", true},
		{"a", "c", false},
		// opening the ref itself resets the range
		{"a", "", false},
		{"d", "b", false},
	}
	for _, step := range steps {
		open("a", "b")
		viewModel.ToggleCommitSelection()
		assert.True(t, viewModel.HasCommitSet())

		open(step.ref, step.oldest)

		assert.Equal(t, step.kept, viewModel.HasCommitSet(), "%s %s", step.ref, step.oldest)
		viewModel.ClearMultiSelection()
	}
}

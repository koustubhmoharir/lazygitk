package custom_commands

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// selectionList is a commit list as the views have it, over the commits a to e.
func selectionList() (*context.LocalCommitsViewModel, *[]*models.Commit) {
	pool := &utils.StringPool{}
	commits := lo.Map([]string{"a", "b", "c", "d", "e"}, func(hash string, _ int) *models.Commit {
		return models.NewCommit(pool, models.NewCommitOpts{Hash: hash})
	})
	view := &context.LocalCommitsViewModel{
		// The list reads the commits through the variable, so that a test can replace them
		ListViewModel: context.NewListViewModel(func() []*models.Commit { return commits }),
	}
	return view, &commits
}

func TestSelectedCommitPlaceholders(t *testing.T) {
	scenarios := []struct {
		name     string
		selected func(view *context.LocalCommitsViewModel, commits *[]*models.Commit)
		single   string
		expected *CommitRange
	}{
		{
			name:     "cursor",
			selected: func(view *context.LocalCommitsViewModel, _ *[]*models.Commit) { view.SetSelection(1) },
			single:   "b",
			expected: &CommitRange{From: "b", To: "b"},
		},
		{
			name: "Shift range",
			selected: func(view *context.LocalCommitsViewModel, _ *[]*models.Commit) {
				view.SetSelection(1)
				view.ExpandNonStickyRange(1)
			},
			single:   "c",
			expected: &CommitRange{From: "c", To: "b"},
		},
		{
			name: "set in one stretch",
			selected: func(view *context.LocalCommitsViewModel, _ *[]*models.Commit) {
				view.SelectCommitHashes([]string{"b", "c"})
			},
			expected: &CommitRange{From: "c", To: "b"},
		},
		{
			name: "set with a gap",
			selected: func(view *context.LocalCommitsViewModel, _ *[]*models.Commit) {
				view.SelectCommitHashes([]string{"b", "d"})
			},
		},
		{
			name: "set with a commit that the list doesn't show",
			selected: func(view *context.LocalCommitsViewModel, commits *[]*models.Commit) {
				view.SelectCommitHashes([]string{"a", "b"})
				*commits = (*commits)[1:]
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			view, commits := selectionList()
			s.selected(view, commits)

			single := singleCommit(view, view.GetSelected())
			if s.single == "" {
				assert.Nil(t, single)
			} else {
				assert.Equal(t, s.single, single.Hash())
			}
			commitRange, notARange := commitRangeOfSelection(view)
			assert.Equal(t, s.expected, commitRange)
			assert.Equal(t, s.expected == nil, notARange)
		})
	}
}

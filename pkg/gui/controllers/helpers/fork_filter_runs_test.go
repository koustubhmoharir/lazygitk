package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// filterChangeUI leaves the reload that a filter change starts undone.
type filterChangeUI struct {
	*commitsRefreshUI
	menus *[]types.CreateMenuOptions
}

func (self filterChangeUI) Menu(opts types.CreateMenuOptions) error {
	*self.menus = append(*self.menus, opts)
	return nil
}

func (filterChangeUI) WithWaitingStatusBlockingInput(types.WaitingStatusOpts, func(gocui.Task) error) error {
	return nil
}

func TestFilterChangeEndsRunsOnTheListsStillShown(t *testing.T) {
	f := newCommitsRefreshFixture(t)
	f.commit(0)
	ui := filterChangeUI{commitsRefreshUI: f.ui, menus: &[]types.CreateMenuOptions{}}
	f.helper.c.IGuiCommon = ui
	commits := lo.Map([]string{"a", "b", "c", "d"}, func(hash string, _ int) *models.Commit {
		return models.NewCommit(&utils.StringPool{}, models.NewCommitOpts{Hash: hash})
	})
	f.ui.model.Commits = commits
	f.ui.model.SubCommits = commits
	list := f.ui.tree.LocalCommits
	subCommits := f.ui.tree.SubCommits
	for _, view := range []interface {
		SetSelection(int)
		ExpandNonStickyRange(int)
	}{list, subCommits} {
		view.SetSelection(1)
		view.ExpandNonStickyRange(1)
	}
	mode := &ModeHelper{c: f.helper.c}

	assert.NoError(t, mode.changeFilteringWithLayout(func() {
		// The run has ended by the time the filter is set
		assert.False(t, list.IsSelectingRange())
	}, nil, nil))

	// The list that the filter gives has neither end
	f.ui.model.Commits = commits[3:]
	f.ui.model.SubCommits = commits[3:]
	assert.ElementsMatch(t, []string{"b", "c"}, list.SelectedCommitHashes())
	assert.ElementsMatch(t, []string{"b", "c"}, subCommits.SelectedCommitHashes())

	// Removing the filter to show a commit is a filter change too
	list.SetSelection(0)
	list.ExpandNonStickyRange(1)
	assert.NoError(t, mode.askClearFilterForCommit("a", CommitReach{}, func() error { return nil }))
	assert.NoError(t, (*ui.menus)[0].Items[0].OnPress())
	assert.False(t, list.IsSelectingRange())
}

package gui

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

type filterGuardUI struct {
	types.IGuiCommon
	model types.Model
	modes types.Modes
	menus []types.CreateMenuOptions
}

func (self *filterGuardUI) Model() *types.Model         { return &self.model }
func (self *filterGuardUI) Modes() *types.Modes         { return &self.modes }
func (self *filterGuardUI) Git() *commands.GitCommand   { return nil }
func (self *filterGuardUI) State() types.IStateAccessor { return filterGuardState{} }
func (self *filterGuardUI) Menu(opts types.CreateMenuOptions) error {
	self.menus = append(self.menus, opts)
	return nil
}

type filterGuardState struct{ types.IStateAccessor }

func (filterGuardState) GetRepoGeneration() int { return 0 }

func TestFilterGuardTakesACollapsedRowForARange(t *testing.T) {
	cmn := common.NewDummyCommon()
	ui := &filterGuardUI{}
	pool := &utils.StringPool{}
	ui.model.Commits = lo.Map([]string{"a b", "b c", "c d", "d e"}, func(line string, _ int) *models.Commit {
		return models.NewCommit(pool, models.NewCommitOpts{Hash: line[:1], Parents: []string{line[2:]}})
	})
	ui.model.HeadCommitHash = "a"
	ui.model.BisectInfo = git_commands.NewNullBisectInfo()
	commits := context.NewLocalCommitsViewModel(
		func() []*models.Commit { return ui.model.Commits },
		&context.ContextCommon{Common: cmn, IGuiCommon: ui},
	)
	commits.ToggleSimplifiedGraph()
	commits.SetSimplifiedGraphLoad(true, nil)
	gui := &Gui{
		c:     &helpers.HelperCommon{Common: cmn, IGuiCommon: ui},
		State: &GuiRepoState{Contexts: &context.ContextTree{LocalCommits: &context.LocalCommitsContext{LocalCommitsViewModel: commits}}},
	}

	for _, index := range []int{0, 1} {
		commits.SetSelection(index)
		assert.NoError(t, gui.askRemoveFilterAndRun(cmn.Tr.FilteredLogNeedsWholeLog, func() error { return nil }))
	}

	assert.Equal(t, cmn.Tr.FilteredLogRemoveAndContinue, ui.menus[0].Items[0].Label)
	assert.Equal(t, cmn.Tr.FilteredLogRemove, ui.menus[1].Items[0].Label)
}

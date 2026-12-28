package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_config"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	guicontext "github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// patchMenuUI has Commits as the focused context, which the patch menu reads.
type patchMenuUI struct {
	*selectedRebaseFlowUI
	focused types.Context
}

func (ui *patchMenuUI) Context() types.IContextMgr { return patchMenuContextMgr{current: ui.focused} }

func (ui *patchMenuUI) Views() types.Views { return types.Views{} }

type patchMenuContextMgr struct {
	types.IContextMgr
	current types.Context
}

func (self patchMenuContextMgr) Current() types.Context { return self.current }

// The move acts on the commit that the menu item names, even when the list has changed
// under the cursor while the menu was open.
func TestMovePatchToSelectedCommitActsOnTheCommitInTheLabel(t *testing.T) {
	controller, ui, ids := patchSourceFixture(t, true)
	// Building the patch needs a Git that knows how diffs are rendered
	root := ui.git.RepoPaths.WorktreePath()
	ui.git = commands.NewGitCommandAux(common.NewDummyCommon(), nil, oscommands.NewDummyOSCommand(),
		git_config.NewFakeGitConfig(nil), git_commands.MockRepoPaths(root),
		config.NewDiffRendererConfigManager(config.GetDefaultConfig))
	// ids[2] is not in HEAD's history, so moving to it is refused by name
	ui.model.Commits = []*models.Commit{historicalTestCommit(ids[2]), historicalTestCommit(ids[0])}
	view := guicontext.NewLocalCommitsContext(&guicontext.ContextCommon{Common: common.NewDummyCommon(), IGuiCommon: &patchMenuUI{selectedRebaseFlowUI: ui}})
	controller.c.HelperCommon.IGetContexts = historicalDiffContextsStub{tree: &guicontext.ContextTree{LocalCommits: view}}
	controller.c.IGuiCommon = &patchMenuUI{selectedRebaseFlowUI: ui, focused: view}
	builder := ui.git.Patch.PatchBuilder
	builder.Start(ids[0], ids[1], false, true)
	assert.NoError(t, builder.AddFileWhole("source", ""))

	assert.NoError(t, controller.Call())
	item, found := lo.Find(ui.menus[0].Items, func(item *types.MenuItem) bool {
		return item.CommandID == "patch.move-to-selected-commit"
	})
	assert.True(t, found)
	assert.Contains(t, item.Label, ids[2])

	view.SetSelection(1)
	err := item.OnPress()

	if assert.Error(t, err) {
		assert.Equal(t, patchSourceRefusal(ids[2]), err.Error())
	}
	assert.Empty(t, ui.workers, "no rebase may be started")
}

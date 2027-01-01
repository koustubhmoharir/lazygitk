package gui

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/stretchr/testify/assert"
)

// newEmptyWorkspaceForTest starts the empty workspace headlessly. The caller closes gui.g.
func newEmptyWorkspaceForTest(t *testing.T) *Gui {
	t.Helper()
	cfg := config.NewDummyAppConfig()
	cmn := common.NewDummyCommonWithUserConfigAndAppState(cfg.GetUserConfig(), cfg.GetAppState())
	gui, err := NewGui(cmn, cfg, &git_commands.GitVersion{Major: 2, Minor: 51}, nil, false, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	gui.StartEmpty(false)
	gui.g, err = gocui.NewGui(gocui.NewGuiOpts{OutputMode: gocui.OutputTrue, Headless: true, Width: 120, Height: 36})
	if err != nil {
		t.Fatal(err)
	}
	if err := gui.createAllViews(); err != nil {
		t.Fatal(err)
	}
	if err := gui.setupEmptyWorkspace(); err != nil {
		t.Fatal(err)
	}
	return gui
}

func TestEmptyWorkspace(t *testing.T) {
	gui := newEmptyWorkspaceForTest(t)
	defer gui.g.Close()
	cfg := gui.Config
	assert.NoError(t, gui.layout(gui.g))
	assert.Nil(t, gui.git)
	assert.Empty(t, gui.RepoStateMap)
	assert.Empty(t, cfg.GetAppState().RecentRepos)
	assert.Same(t, gui.State.Contexts.Status, gui.State.ContextMgr.Current())
	assert.Contains(t, gui.Views.Status.Buffer(), "No repository open")
	assert.Contains(t, gui.Views.Main.Buffer(), "Open repository")
	assert.Contains(t, gui.Views.Options.Buffer(), "s n")
	for _, v := range []*gocui.View{gui.Views.Files, gui.Views.Branches, gui.Views.Commits, gui.Views.Stash} {
		assert.True(t, v.Visible, v.Name())
		assert.Empty(t, v.Buffer(), v.Name())
	}
	bindings, custom, _ := gui.initialBindingsWithCustomCommands()
	assert.Empty(t, custom)
	var commands []string
	for _, b := range bindings {
		if b.ViewName == "" || b.ViewName == "status" {
			commands = append(commands, b.CommandID)
		}
	}
	assert.ElementsMatch(t, []string{"repo.open-path", "repo.clone", "repo.create", "app.quit", "diff.compare-directories", "diff.compare-files", "diff.scratch"}, commands)
}

func TestEmptyWorkspaceFromABareRepositoryOffersCreateButNotInit(t *testing.T) {
	gui := newEmptyWorkspaceForTest(t)
	defer gui.g.Close()
	gui.StartEmpty(true)
	var commands []string
	for _, action := range gui.emptyActions() {
		commands = append(commands, action.CommandID)
	}
	assert.Contains(t, commands, "repo.create")
	assert.Contains(t, commands, "repo.clone")
	assert.NotContains(t, commands, "repo.initialize")
}

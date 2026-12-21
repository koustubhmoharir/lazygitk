package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/stretchr/testify/assert"
)

func TestEmptyStartOutsideRepo(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(root))
	app := &App{Common: common.NewDummyCommon(), Config: config.NewDummyAppConfig(), OSCommand: oscommands.NewDummyOSCommand()}
	for _, args := range [][]string{{"init", "--bare", "bare"}, {"init", "project"}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	app.Config.GetAppState().RecentRepos = []string{filepath.Join(root, "missing"), filepath.Join(root, "bare")}
	for _, mode := range []string{"prompt", "skip"} {
		app.UserConfig().NotARepository = mode
		app.startEmpty = false
		recent, err := app.startOutsideRepo()
		assert.NoError(t, err)
		assert.False(t, recent)
		assert.True(t, app.startEmpty)
		cwd, err := os.Getwd()
		assert.NoError(t, err)
		assert.Equal(t, root, cwd)
	}
	repo := filepath.Join(root, "project")
	app.Config.GetAppState().RecentRepos = append(app.Config.GetAppState().RecentRepos, repo)
	app.startEmpty = false
	app.UserConfig().NotARepository = "skip"
	recent, err := app.startOutsideRepo()
	assert.NoError(t, err)
	assert.True(t, recent)
	assert.False(t, app.startEmpty)
	cwd, err := os.Getwd()
	assert.NoError(t, err)
	assert.Equal(t, repo, cwd)
}

func TestEmptyStartExplicitCreate(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	app := &App{Common: common.NewDummyCommon(), Config: config.NewDummyAppConfig(), OSCommand: oscommands.NewDummyOSCommand()}
	app.UserConfig().NotARepository = "create"
	showRecent, err := app.startOutsideRepo()
	assert.NoError(t, err)
	assert.False(t, showRecent)
	ok, err := isDirectoryAGitRepository(root)
	assert.NoError(t, err)
	assert.True(t, ok)
}

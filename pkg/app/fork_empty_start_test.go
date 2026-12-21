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

func TestEmptyStartOpenPath(t *testing.T) {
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
	assert.False(t, app.hasRecentRepo())
	assert.False(t, openRecentRepo(app))
	for _, dir := range []string{root, filepath.Join(root, "missing"), filepath.Join(root, "bare")} {
		assert.Error(t, app.openStartupPath(dir))
		cwd, err := os.Getwd()
		assert.NoError(t, err)
		assert.Equal(t, root, cwd)
	}
	_, err := os.Stat(filepath.Join(root, ".git"))
	assert.True(t, os.IsNotExist(err))
	repo := filepath.Join(root, "project")
	app.Config.GetAppState().RecentRepos = append(app.Config.GetAppState().RecentRepos, repo)
	assert.True(t, app.hasRecentRepo())
	sub := filepath.Join(repo, "src")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	assert.NoError(t, app.openStartupPath(sub))
	cwd, err := os.Getwd()
	assert.NoError(t, err)
	assert.Equal(t, repo, cwd)
}

func TestEmptyStartExplicitCreate(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	app := &App{Common: common.NewDummyCommon(), Config: config.NewDummyAppConfig(), OSCommand: oscommands.NewDummyOSCommand()}
	app.UserConfig().NotARepository = "create"
	showRecent, err := app.startOutsideRepo(root)
	assert.NoError(t, err)
	assert.False(t, showRecent)
	ok, err := isDirectoryAGitRepository(root)
	assert.NoError(t, err)
	assert.True(t, ok)
}

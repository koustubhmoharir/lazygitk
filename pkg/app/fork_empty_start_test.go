package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/stretchr/testify/assert"
)

// startTestApp makes a bare repository, a project and a plain directory under root and
// starts in the plain one.
func startTestApp(t *testing.T) (*App, string) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(root))
	for _, args := range [][]string{{"init", "--bare", "bare"}, {"init", "project"}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	assert.NoError(t, os.Mkdir(filepath.Join(root, "plain"), 0o755))
	t.Chdir(filepath.Join(root, "plain"))
	app := &App{Common: common.NewDummyCommon(), Config: config.NewDummyAppConfig(), OSCommand: oscommands.NewDummyOSCommand()}
	app.Config.GetAppState().RecentRepos = []string{filepath.Join(root, "missing"), filepath.Join(root, "bare")}
	return app, root
}

func startIn(t *testing.T, app *App, dir string) {
	t.Helper()
	t.Chdir(dir)
	repoPaths, err := git_commands.GetRepoPathsForDir(dir, app.OSCommand.Cmd)
	if err != nil {
		repoPaths = nil
	}
	assert.NoError(t, app.setupRepo(repoPaths))
}

func assertWorkingDirectory(t *testing.T, dir string) {
	t.Helper()
	cwd, err := os.Getwd()
	assert.NoError(t, err)
	assert.Equal(t, dir, cwd)
}

func TestEmptyStartWithoutRecentRepo(t *testing.T) {
	for _, mode := range []string{"prompt", "skip"} {
		t.Run(mode, func(t *testing.T) {
			app, root := startTestApp(t)
			app.UserConfig().NotARepository = mode
			startIn(t, app, filepath.Join(root, "plain"))
			assert.True(t, app.startEmpty)
			assert.False(t, app.startInBare)
			assertWorkingDirectory(t, filepath.Join(root, "plain"))
		})
	}
}

func TestStartOpensRecentRepo(t *testing.T) {
	for _, mode := range []string{"prompt", "skip"} {
		for _, start := range []string{"plain", "bare"} {
			t.Run(mode+" from "+start, func(t *testing.T) {
				app, root := startTestApp(t)
				project := filepath.Join(root, "project")
				app.Config.GetAppState().RecentRepos = append(app.Config.GetAppState().RecentRepos, project)
				app.UserConfig().NotARepository = mode
				startIn(t, app, filepath.Join(root, start))
				assert.False(t, app.startEmpty)
				assertWorkingDirectory(t, project)
			})
		}
	}
}

func TestEmptyStartInBareRepo(t *testing.T) {
	// create must not run git init in a bare repository.
	for _, mode := range []string{"prompt", "skip", "create"} {
		t.Run(mode, func(t *testing.T) {
			app, root := startTestApp(t)
			bare := filepath.Join(root, "bare")
			app.UserConfig().NotARepository = mode
			startIn(t, app, bare)
			assert.True(t, app.startEmpty)
			assert.True(t, app.startInBare)
			assertWorkingDirectory(t, bare)
			assert.NoDirExists(t, filepath.Join(bare, ".git"))
		})
	}
}

func TestEmptyStartExplicitCreate(t *testing.T) {
	app, root := startTestApp(t)
	app.UserConfig().NotARepository = "create"
	startIn(t, app, filepath.Join(root, "plain"))
	assert.False(t, app.startEmpty)
	ok, err := isDirectoryAGitRepository(filepath.Join(root, "plain"))
	assert.NoError(t, err)
	assert.True(t, ok)
}

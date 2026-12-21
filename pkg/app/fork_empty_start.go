package app

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/direnv"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
)

// startOutsideRepo keeps the prompt and recent-repository flow when there
// is a repository to fall back to. Otherwise show the empty screen first.
func (app *App) startOutsideRepo(cwd string) (bool, error) {
	mode := app.UserConfig().NotARepository
	switch mode {
	case "create":
		return false, app.initStartupRepo("")
	case "quit":
		fmt.Fprintln(os.Stderr, app.Tr.NotARepository)
		os.Exit(1)
	case "prompt":
		if app.hasRecentRepo() {
			if init, err := app.promptInitRepo(); init || err != nil {
				return false, err
			}
		}
	case "skip":
	default:
		fmt.Fprintln(os.Stderr, app.Tr.IncorrectNotARepository)
		os.Exit(1)
	}

	if openRecentRepo(app) {
		return true, nil
	}
	for {
		initialize, err := helpers.ChooseInitialRepo(cwd, mode == "prompt", app.openStartupPath)
		if err != nil || !initialize {
			return false, err
		}
		if init, err := app.promptInitRepo(); init || err != nil {
			return false, err
		}
	}
}

func (app *App) hasRecentRepo() bool {
	for _, dir := range app.Config.GetAppState().RecentRepos {
		if ok, _ := isDirectoryAGitRepository(dir); ok {
			paths, err := git_commands.GetRepoPathsForDir(dir, app.OSCommand.Cmd)
			if err == nil && !paths.IsBareRepo() {
				return true
			}
		}
	}
	return false
}

func (app *App) promptInitRepo() (bool, error) {
	fmt.Print(app.Tr.CreateRepo)
	reader := bufio.NewReader(os.Stdin)
	response, _ := reader.ReadString('\n')
	if strings.TrimSpace(response) != "y" {
		return false, nil
	}
	fmt.Print(app.Tr.InitialBranch)
	branch, _ := reader.ReadString('\n')
	return true, app.initStartupRepo(strings.TrimSpace(branch))
}

func (app *App) initStartupRepo(branch string) error {
	args := []string{"git", "init"}
	if branch != "" {
		args = append(args, "--initial-branch="+branch)
	}
	return app.OSCommand.Cmd.New(args).Run()
}

func (app *App) openStartupPath(path string) error {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return errors.New("Choose an existing directory")
	}
	paths, err := git_commands.GetRepoPathsForDir(path, app.OSCommand.Cmd)
	if err != nil {
		app.Log.WithError(err).Warn("cannot open startup repository")
		return errors.New("Cannot open this directory as a Git repository")
	}
	if paths.IsBareRepo() {
		return errors.New(app.Tr.BareRepoNotSupported)
	}
	return app.enterStartupRepo(paths.WorktreePath())
}

func (app *App) enterStartupRepo(dir string) error {
	if err := os.Chdir(dir); err != nil {
		return err
	}
	// We're still in setup, before the gui exists, so we can't show the approval popup
	// that DispatchSwitchTo offers for blocked .envrc files; just log and move on.
	// Also, the logs only go to the debug log, not the Command Log, because that's not
	// available yet, either.
	result := direnv.Load(app.OSCommand.Cmd)
	if result.Message != "" {
		app.Log.WithField("message", result.Message).Info("direnv")
	}
	if result.Err != nil {
		app.Log.WithError(result.Err).Warn("direnv load failed")
	}
	return nil
}

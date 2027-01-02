package app

import (
	"fmt"
	"os"

	"github.com/jesseduffield/lazygit/pkg/commands/direnv"
)

// startOutsideRepo decides how to start without a working tree, outside a
// repository or in a bare one. It asks nothing: it opens the most recent
// repository that opens, or else shows the empty screen.
func (app *App) startOutsideRepo(bare bool) error {
	switch app.UserConfig().NotARepository {
	case "create":
		// git init would act on the bare repository itself, so go on as skip does.
		if !bare {
			return app.OSCommand.Cmd.New([]string{"git", "init"}).Run()
		}
	case "quit":
		fmt.Fprintln(os.Stderr, notInRepositoryMessage(app.Tr))
		os.Exit(1)
	case "skip", "prompt":
	default:
		fmt.Fprintln(os.Stderr, fmt.Sprintf(app.Tr.NotARepositoryValue, app.UserConfig().NotARepository))
		os.Exit(1)
	}

	if !openRecentRepo(app) {
		app.startEmpty = true
		app.startInBare = bare
	}
	return nil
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

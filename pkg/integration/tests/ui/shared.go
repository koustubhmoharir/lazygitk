package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// setupSimplifiedGraphConfig gives the real default configuration, whose keys and graph
// the scenarios of the simplified graph use.
func setupSimplifiedGraphConfig(appConfig *config.AppConfig) {
	loaded := appConfig.GetUserConfig()
	appearance := loaded.Gui
	// Replace the entire value to clear legacy-field provenance from the shared
	// compatibility config, rather than accidentally testing explicit overrides.
	*loaded = *config.GetDefaultConfigForPlatform(config.KeybindingPlatform())
	loaded.Gui = appearance
	loaded.DisableStartupPopups = true
	loaded.PromptToReturnFromSubprocess = false
	loaded.Git.AutoDetectExternalChanges = false
	loaded.Git.AutoFetch = false
	loaded.Git.AutoRefresh = false
}

// pressPrefixed runs a two-key command of view through its prefix menu.
func pressPrefixed(t *TestDriver, view *ViewDriver, first string, second string) {
	view.Press(config.Keybinding{first})
	t.ExpectPopup().Menu().Title(Equals(first))
	t.Views().Menu().Press(config.Keybinding{second})
}

// expectGitSubjects checks the subjects that git log lists for revision, newest first.
func expectGitSubjects(t *TestDriver, revision string, subjects string) {
	t.Shell().RunCommand([]string{"git", "log", "--format=%s", "--output=.git/test-log", revision, "--"})
	t.FileSystem().FileContent(".git/test-log", Equals(subjects))
}

// commitEach makes a commit for each subject, which adds a file named after it, so that
// any of them can be dropped or picked without a conflict.
func commitEach(shell *Shell, subjects ...string) {
	for _, subject := range subjects {
		shell.CreateFileAndAdd(subject+".txt", subject+"\n").Commit(subject)
	}
}

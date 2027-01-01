package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Identity = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Set the name and email of this repository with g n, and remove them again",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().
			Focus().
			Press(config.Keybinding{"g"})
		t.Views().Menu().Press(config.Keybinding{"n"})

		// The test repository takes its name and email from the shared global
		// config, so the menu shows them with the file they come from.
		t.ExpectPopup().Menu().
			Title(Equals("Name and email")).
			Content(Contains("CI <CI@example.com>, from ").Contains("global_git_config")).
			Select(Contains("Only this repository")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("Name:")).
			InitialText(Equals("CI")).
			Clear().
			Type("Ann").
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("Email:")).
			InitialText(Equals("CI@example.com")).
			Clear().
			Type("ann@example.com").
			Confirm()

		t.ExpectToast(Equals("Commits here are now by Ann <ann@example.com>"))
		t.FileSystem().FileContent(".git/config", Contains("name = Ann"))

		t.Views().Status().
			Press(config.Keybinding{"g"})
		t.Views().Menu().Press(config.Keybinding{"n"})

		t.ExpectPopup().Menu().
			Title(Equals("Name and email")).
			Select(Contains("Remove this repository's own name and email")).
			Confirm()

		t.ExpectToast(Equals("This repository now uses CI <CI@example.com>"))
		t.FileSystem().FileContent(".git/config", DoesNotContain("name = Ann"))
	},
})

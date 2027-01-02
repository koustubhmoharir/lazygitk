package stash

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var NothingToStash = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Stash commands are disabled, with the reason, when there is nothing to stash",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial commit")
		shell.CreateFile("file", "content")
		shell.GitAddAll()
		shell.Commit("add file")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// g s s is disabled with its reason. The menu of the prefix stays open.
		t.Views().Files().
			IsEmpty().
			Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"s"})
		t.ExpectPopup().Menu().Title(Equals("g s"))
		t.Views().Menu().Press(config.Keybinding{"s"})

		t.ExpectToast(Equals("Disabled: There are no changes to tracked files."))
		// The prefix menus g and g s are both open.
		t.Views().Menu().PressEscape()
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().PressEscape()
		t.Views().Files().IsFocused()

		t.Views().Stash().IsEmpty()

		// The stash menu refuses the items that have nothing to stash, with their reasons.
		t.Views().Files().
			Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"s"})
		t.ExpectPopup().Menu().Title(Equals("g s"))
		t.Views().Menu().Press(config.Keybinding{"o"})

		t.ExpectPopup().Menu().
			Title(Equals("What should be stashed?")).
			Select(MatchesRegexp("Changes to tracked files$")).
			Confirm()

		t.ExpectToast(Equals("Disabled: There are no changes to tracked files."))

		t.ExpectPopup().Menu().
			Title(Equals("What should be stashed?")).
			Select(Contains("Only the staged changes")).
			Confirm()

		t.ExpectToast(Equals("Disabled: There are no staged changes."))
		t.Views().Menu().PressEscape()

		t.Views().Stash().IsEmpty()
	},
})

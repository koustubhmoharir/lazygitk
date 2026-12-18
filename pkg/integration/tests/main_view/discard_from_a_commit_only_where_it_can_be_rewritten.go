package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var DiscardFromACommitOnlyWhereItCanBeRewritten = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "x does nothing over a stash entry's diff, which is read-only, and is refused over the custom patch itself",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		// The real keys, with git's own diff, which the commit's diff is shown in.
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{{Type: "rawGit"}}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\n")
		shell.Commit("first commit")

		shell.UpdateFile("file1", "one\nTWO\nthree\n")
		shell.Stash("a stashed change")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// A stash entry's diff is read-only, so x does nothing over it: no prompt and no error.
		t.Views().Stash().
			Focus().
			Lines(
				Contains("a stashed change").IsSelected(),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-two"),
			).
			Press(config.Keybinding{"x"})

		t.Views().Confirmation().IsInvisible()
		t.Views().Main().
			IsFocused().
			Content(Contains("+TWO"))

		// The pane previewing the patch shows the patch's own lines, which are not the
		// commit's to discard; space takes them back out of the patch instead. Its x is
		// refused, with the reason.
		t.Views().Main().
			IsFocused().
			PressPrimaryAction().
			Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"n"})
		t.Views().Menu().Press(config.Keybinding{"d"})

		t.Views().Secondary().
			IsFocused().
			SelectedLines(
				Contains("-two"),
			).
			Press(config.Keybinding{"x"})

		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("Lines shown here are the custom patch's")).
			Confirm()
	},
})

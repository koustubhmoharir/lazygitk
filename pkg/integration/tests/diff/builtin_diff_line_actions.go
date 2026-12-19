package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffLineActions = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The line actions work on the rows of the built-in view: y d copies a removed or an added line, g h t puts an added line in the custom patch, e opens it, ~ keeps the selected line, and t d w hides a whitespace-only change",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		// Replace the entire value to clear the shared config's legacy keys: this is about
		// the key paths the fork's users have.
		loaded := cfg.GetUserConfig()
		appearance := loaded.Gui
		*loaded = *config.GetDefaultConfigForPlatform(config.KeybindingPlatform())
		loaded.Gui = appearance
		loaded.DisableStartupPopups = true
		loaded.PromptToReturnFromSubprocess = false
		loaded.Git.AutoDetectExternalChanges = false
		loaded.Git.AutoFetch = false
		loaded.Git.AutoRefresh = false
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		// The clipboard and the editor are emulated by files, so that this works on CI too.
		cfg.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
		cfg.GetUserConfig().OS.EditAtLine = "echo {{filename}}:{{line}} > edit-command"
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Type: "rawGit"},
			{Type: "builtin"},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "line 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7\nline 8\nline 9\nline 10\n")
		shell.CreateFileAndAdd("spaces.txt", "alpha\nbeta\ngamma\n")
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", "line 1\nline 2\nline 3\nline 4\nchanged five\nline 6\nline 7\nline 8\nline 9\nline 10\n")
		shell.UpdateFileAndAdd("spaces.txt", "alpha\n  beta\ngamma\n")
		shell.Commit("second")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		pressPath := func(view *ViewDriver, path ...string) {
			view.Press(config.Keybinding{path[0]})
			for _, key := range path[1:] {
				t.Views().Menu().Press(config.Keybinding{key})
			}
		}

		t.Views().Commits().
			Focus().
			Lines(
				Contains("second").IsSelected(),
				Contains("first"),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("notes.txt"))
		pressPath(t.Views().CommitFiles(), "t", "d", "n")
		t.ExpectToast(Equals("Diff renderer: built-in (2 of 2)"))
		t.Views().CommitFiles().
			PressEnter()

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("- line 5"))

		// y d copies the selected removed line, as the diff reads.
		pressPath(t.Views().Main(), "y", "d")
		t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
		t.FileSystem().FileContent("clipboard", Equals("line 5\n"))

		// And the added line below it.
		t.Views().Main().
			Press(keys.Universal.NextItem).
			SelectedLine(Contains("changed five"))
		pressPath(t.Views().Main(), "y", "d")
		t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
		t.FileSystem().FileContent("clipboard", Equals("changed five\n"))

		// g h t puts the selected added line in the custom patch built from the commit.
		pressPath(t.Views().Main(), "g", "h", "t")
		// The custom patch is in the other pane, shown with the toggle as in the custom patch scenarios.
		t.Views().Secondary().Content(Contains("+changed five"))
		pressPath(t.Views().Main(), "t", "n", "d")
		t.Views().Secondary().
			IsFocused().
			Title(Equals("Custom patch")).
			Content(Contains("+changed five"))
		pressPath(t.Views().Secondary(), "t", "n", "d")
		// A toggle moves the selection on to the next change, so go back to the added line.
		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("changed five"))

		// ~ from the focused view keeps the same line selected, to the whole file and back.
		t.Views().Main().
			SelectedLine(Contains("changed five"))
		t.Views().Main().Press(config.Keybinding{"~"})
		t.ExpectToast(Equals("Showing the whole file"))
		t.Views().Main().
			SelectedLine(Contains("changed five")).
			Content(Contains("line 10"))
		t.Views().Main().Press(config.Keybinding{"~"})
		t.ExpectToast(Equals("Showing the changes, with context size 3"))
		t.Views().Main().
			SelectedLine(Contains("changed five"))

		// e opens the file at the selected added line's line in the working tree.
		t.Views().Main().Press(keys.Universal.Edit)
		t.FileSystem().FileContent("edit-command", Contains("notes.txt:5\n"))

		// t d w hides a change that is only whitespace. spaces.txt changes only the indentation of beta.
		t.Views().Main().PressEscape()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("spaces.txt"))
		t.Views().Main().
			Content(Contains("- beta"))
		pressPath(t.Views().CommitFiles(), "t", "d", "w")
		// Ignoring whitespace, beta is unchanged, so its removed row is gone and the file has no change left to show.
		t.Views().Main().
			Content(DoesNotContain("- beta")).
			Content(Contains("⋯ 3 unchanged lines"))
	},
})

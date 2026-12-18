package diff

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffWorkingFileActions = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The built-in view of a working file copies, edits and refreshes its lines in the comparison shown; staging, discarding and editing a hunk are out of reach there, and space does nothing",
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
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", notesWith("staged five", "line 15"))
		shell.UpdateFile("notes.txt", notesWith("staged five", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		pressPath := func(view *ViewDriver, path ...string) {
			view.Press(config.Keybinding{path[0]})
			for _, key := range path[1:] {
				t.Views().Menu().Press(config.Keybinding{key})
			}
		}

		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("notes.txt"))
		pressPath(t.Views().Files(), "t", "d", "n")
		t.ExpectToast(Equals("Diff renderer: built-in (2 of 2)"))
		t.Views().Files().PressEnter()

		// y d copies the selected added line of Committed and Working, the unstaged change too.
		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("unstaged fifteen"))
		pressPath(t.Views().Main(), "y", "d")
		t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
		t.FileSystem().FileContent("clipboard", Equals("unstaged fifteen\n"))

		// e opens the working file at the line of the selected row.
		t.Views().Main().Press(keys.Universal.Edit)
		t.FileSystem().FileContent("edit-command", Contains("notes.txt:15\n"))

		// Space does nothing here, since the view can't stage: the diff stays as it was.
		t.Views().Main().
			Press(keys.Universal.Select).
			Content(Contains("unstaged fifteen"))

		// Discarding and editing a hunk are out of reach, and say how to get out of it.
		t.Views().Main().Press(config.Keybinding{"x"})
		t.ExpectToast(Contains("The built-in view can't stage, unstage or discard yet; t d n switches to another renderer"))
		// A crossed-out item keeps its menu open, and each Escape steps back one menu.
		for _, path := range [][]string{{"g", "e", "h"}, {"g", "h", "s"}} {
			pressPath(t.Views().Main(), path...)
			t.ExpectToast(Contains("The built-in view can't stage, unstage or discard yet"))
			t.Views().Menu().PressEscape()
			t.Views().Menu().PressEscape()
			t.Views().Main().IsFocused()
		}
		// None of them touched the index or the file.
		t.Views().Files().ContainsLines(Contains("MM notes.txt"))

		// Tab moves to Committed and Staged, where y d copies the staged change.
		t.Views().Main().Press(config.Keybinding{"<tab>"})
		t.Views().Main().
			NavigateToLine(Contains("staged five"))
		pressPath(t.Views().Main(), "y", "d")
		t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
		t.FileSystem().FileContent("clipboard", Equals("staged five\n"))

		// A refresh after the file changes on disk keeps the selected line, as the rows above it
		// have not changed.
		t.Views().Main().Press(config.Keybinding{"<backtab>"})
		t.Views().Main().
			NavigateToLine(Contains("unstaged fifteen"))
		t.Shell().UpdateFile("notes.txt", strings.Replace(
			notesWith("staged five", "unstaged fifteen"), "line 18", "changed eighteen", 1))
		t.RefreshInBackground()
		t.Views().Main().
			SelectedLine(Contains("unstaged fifteen"))
	},
})

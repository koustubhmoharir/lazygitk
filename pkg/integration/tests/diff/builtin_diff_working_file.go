package diff

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// notesWith returns notes.txt of twenty lines, with line 5 and line 15 replaced.
func notesWith(line5 string, line15 string) string {
	lines := make([]string, 20)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %d", i+1)
	}
	lines[4] = line5
	lines[14] = line15
	return strings.Join(lines, "\n") + "\n"
}

var BuiltinDiffWorkingFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The built-in view shows a working file as Committed and Working, Committed and Staged, or Staged and Working, switched by Tab, Shift+Tab, a click and t n d; a comparison without changes says so; staged changes that the working file has undone are noted",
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
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Type: "rawGit"},
			{Type: "builtin"},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.CreateFileAndAdd("hidden.txt", "a\nb\nc\n")
		shell.CreateFileAndAdd("unstaged.txt", "one\n")
		shell.Commit("first")

		// A staged change, and an unstaged one in the same file.
		shell.UpdateFileAndAdd("notes.txt", notesWith("staged five", "line 15"))
		shell.UpdateFile("notes.txt", notesWith("staged five", "unstaged fifteen"))
		// A staged change that the working file has undone.
		shell.UpdateFileAndAdd("hidden.txt", "a\nB\nc\n")
		shell.UpdateFile("hidden.txt", "a\nb\nc\n")
		shell.UpdateFile("unstaged.txt", "one\ntwo\n")
		shell.CreateFile("new.txt", "fresh\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		pressPath := func(view *ViewDriver, path ...string) {
			view.Press(config.Keybinding{path[0]})
			for _, key := range path[1:] {
				t.Views().Menu().Press(config.Keybinding{key})
			}
		}
		committedWorking := t.Git().GetCommitHash("HEAD")[:8] + " vs Work"
		committedStaged := t.Git().GetCommitHash("HEAD")[:8] + " vs Stgd"
		stagedWorking := "Stgd vs Work"

		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("notes.txt"))
		pressPath(t.Views().Files(), "t", "d", "n")
		t.ExpectToast(Equals("Diff renderer: built-in (2 of 2)"))

		// Committed and Working is the default, and shows both changes.
		t.Views().Main().
			Tabs(committedWorking, committedStaged, stagedWorking).
			SelectedTab(Equals(committedWorking)).
			Content(Contains("staged five")).
			Content(Contains("unstaged fifteen"))

		// Tab moves to Committed and Staged, which has the staged change only, and to Staged
		// and Working, which has the unstaged change only.
		t.Views().Files().PressEnter()
		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"<tab>"})
		t.Views().Main().
			SelectedTab(Equals(committedStaged)).
			Content(Contains("staged five")).
			Content(DoesNotContain("unstaged fifteen"))
		t.Views().Main().
			Press(config.Keybinding{"<tab>"})
		t.Views().Main().
			SelectedTab(Equals(stagedWorking)).
			Content(Contains("unstaged fifteen")).
			Content(DoesNotContain("staged five"))

		// Shift+Tab goes back, and wraps round from the first comparison to the last.
		t.Views().Main().
			Press(config.Keybinding{"<backtab>"})
		t.Views().Main().SelectedTab(Equals(committedStaged))
		t.Views().Main().
			Press(config.Keybinding{"<backtab>"}).
			Press(config.Keybinding{"<backtab>"})
		t.Views().Main().SelectedTab(Equals(stagedWorking))
		t.Views().Main().
			Press(config.Keybinding{"<tab>"})
		t.Views().Main().SelectedTab(Equals(committedWorking))

		// A click on the second tab shows Committed and Staged. The tabs are on the top border,
		// one row above the first row of the view's content.
		t.Views().Main().Click(40, -1)
		t.Views().Main().SelectedTab(Equals(committedStaged))

		// t n d in the focused main view also steps to the next comparison.
		pressPath(t.Views().Main(), "t", "n", "d")
		t.Views().Main().SelectedTab(Equals(stagedWorking))

		// Escape goes back to Files, where t n d steps the same way, and the choice stays across
		// files: hidden.txt, whose staged change the working file has undone, is shown as Staged and
		// Working.
		t.Views().Main().PressEscape()
		t.Views().Files().IsFocused()
		t.Views().Files().NavigateToLine(Contains("hidden.txt"))
		t.Views().Main().
			SelectedTab(Equals(stagedWorking)).
			Content(Contains("- B")).
			Content(Contains("+ b"))

		// Committed and Working hides the staged change, which the working file has as it was
		// committed. The subtitle says so, and names the tab that shows it.
		pressPath(t.Views().Files(), "t", "n", "d")
		t.Views().Main().
			SelectedTab(Equals(committedWorking)).
			Content(Contains("No changes between Committed and Working")).
			Subtitle(Contains("staged changes undone in the working file are hidden; Committed ↔ Staged shows them"))

		// A comparison without changes says so, and is not switched by itself.
		t.Views().Files().NavigateToLine(Contains("unstaged.txt"))
		t.Views().Main().
			SelectedTab(Equals(committedWorking)).
			Content(Contains("+ two")).
			Subtitle(Equals(""))
		pressPath(t.Views().Files(), "t", "n", "d")
		t.Views().Main().
			SelectedTab(Equals(committedStaged)).
			Content(Contains("No changes between Committed and Staged"))

		// An untracked file has no committed or staged version, so it has no changes in Committed
		// and Staged; in Staged and Working it is all added.
		t.Views().Files().NavigateToLine(Contains("new.txt"))
		t.Views().Main().Content(Contains("No changes between Committed and Staged"))
		pressPath(t.Views().Files(), "t", "n", "d")
		t.Views().Main().
			SelectedTab(Equals(stagedWorking)).
			Content(Contains("+ fresh"))

		// Tabs are shown only for a working file's comparison: a commit's diff has none.
		t.Views().Commits().
			Focus().
			Lines(
				Contains("first").IsSelected(),
			)
		t.Views().Main().Tabs()
	},
})

// setupBuiltinEditConfig sets up the configuration of the built-in editing scenarios: the default
// keys of the user, with the built-in view as the diff renderer.
func setupBuiltinEditConfig(cfg *config.AppConfig) {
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
	cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
		{Type: "rawGit"},
		{Type: "builtin"},
	}
}

// pressEditPath presses the first key of a command path on the view, then the rest in its menu.
func pressEditPath(t *TestDriver, view *ViewDriver, path ...string) {
	view.Press(config.Keybinding{path[0]})
	for _, key := range path[1:] {
		t.Views().Menu().Press(config.Keybinding{key})
	}
}

// openBuiltinWorkingFile switches to the built-in renderer and opens the selected working file in
// the main view, which then has the focus.
func openBuiltinWorkingFile(t *TestDriver, fileName string) {
	t.Views().Files().
		IsFocused().
		NavigateToLine(Contains(fileName))
	pressEditPath(t, t.Views().Files(), "t", "d", "n")
	t.ExpectToast(Equals("Diff renderer: built-in (2 of 2)"))
	t.Views().Files().PressEnter()
	t.Views().Main().IsFocused()
}

// dumpToFile writes the content of a path, as git or the file system has it, to a file in the repo
// so that the scenario can assert on it. The scenario asserts on the dumped file.
func dumpToFile(t *TestDriver, command string, target string) {
	t.Shell().RunShellCommand(command + " > " + target)
}

// editorSetupRepo commits notes.txt and changes its line five in the working file, which is the side the editor
// types into in the working comparison.
func editorSetupRepo(shell *Shell) {
	shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
	shell.Commit("first")
	shell.UpdateFile("notes.txt", notesWith("line five", "line 15"))
}

// openEditorOn opens the built-in view of notes.txt, and Enter on the row that matches line opens the editor.
func openEditorOn(t *TestDriver, line *TextMatcher) {
	openBuiltinWorkingFile(t, "notes.txt")
	t.Views().Main().NavigateToLine(line)
	t.Views().Main().Press(config.Keybinding{"<enter>"})
	t.Views().DiffEditor().IsFocused()
}

// clickFiles leaves the editor for the Files panel with the mouse, since the editor types the panel's number.
func clickFiles(t *TestDriver) {
	t.Views().Files().Click(1, 1)
}

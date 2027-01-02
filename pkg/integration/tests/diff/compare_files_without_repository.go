package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CompareFilesWithoutRepository = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n f compares two files from the empty workspace: they are edited, saved and reviewed with no repository, quitting asks about unsaved edits, and leaving goes back to the empty workspace",
	ExtraCmdArgs: []string{},
	// Test directories are inside lazygitk's own checkout, which git must not find.
	ExtraEnvVars: map[string]string{"GIT_CEILING_DIRECTORIES": "{{actualPath}}"},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		setupCompareFilesConfig(cfg)
		cfg.GetUserConfig().NotARepository = "skip"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("../plain")
		shell.Chdir("../plain")
		shell.CreateFile("left.txt", "left\nshared\n")
		shell.CreateFile("right.txt", "right\nshared\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Main().Content(Contains("Compare two files"))
		openFilePrompts(t)
		t.ExpectPopup().Prompt().Title(Equals("Left file path:")).Type("left.txt").Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Right file path:")).Type("right.txt").Confirm()

		t.Views().DiffEditor().IsFocused().Title(Equals("left.txt ↔ right.txt"))
		t.Views().Status().IsInvisible()
		t.Views().DiffEditor().Press(config.Keybinding{"X"})
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		t.Views().DiffEditor().Title(Equals("left.txt ↔ right.txt"))
		t.Views().DiffEditor().PressEscape()

		t.Views().Main().IsFocused().Press(config.Keybinding{"\\"})
		t.ExpectToast(Contains("Diff layout"))
		t.Views().Main().Press(config.Keybinding{"\\"})
		t.ExpectToast(Contains("Diff layout"))
		t.Views().Main().NavigateToLine(Contains("- left"))
		pressEditPath(t, t.Views().Main(), "y", "d")
		t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
		t.ExpectClipboard(Equals("left\n"))
		t.Views().Main().Press(config.Keybinding{"<f5>"})
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Title(Equals("left.txt ↔ right.txt*"))

		// What else works here runs without a repository: whitespace, context and whole-file, the
		// command log and the list of commands.
		pressEditPath(t, t.Views().Main(), "t", "d", "w")
		pressEditPath(t, t.Views().Main(), "t", "d", "+")
		t.ExpectToast(Equals("Showing 4 lines around changes"))
		t.Views().Main().Press(config.Keybinding{"~"})
		t.ExpectToast(Contains("whole file"))
		pressEditPath(t, t.Views().Main(), "t", "l", "c")
		t.ExpectPopup().Menu().Title(Equals("Command log")).Select(Contains("Focus the command log")).Confirm()
		t.Views().Extras().IsFocused().PressEscape()
		t.Views().Main().IsFocused()
		t.Views().Main().Press(config.Keybinding{"?"})
		t.ExpectPopup().Menu().Title(Equals("Keybindings")).
			Content(Contains("Save").DoesNotContain("Push")).
			Cancel()
		// A repository switch can't start from here.
		t.Views().Main().Press(config.Keybinding{"<c-r>"})
		t.Views().Main().IsFocused()

		t.Views().Main().Press(config.Keybinding{"q"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to right.txt?")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().Main().IsFocused().PressEscape()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to right.txt?")).
			Select(Contains("→ Save")).
			Confirm()
		t.Views().Status().IsFocused().IsVisible()
		t.Views().Main().Content(Contains("Compare two files").DoesNotContain("shared"))
		t.FileSystem().FileContent("../plain/right.txt", Equals("left\nXright\nshared\n"))

		// And once more, from the workspace that was left.
		openFilePrompts(t)
		t.ExpectPopup().Prompt().Title(Equals("Left file path:")).Cancel()
	},
})

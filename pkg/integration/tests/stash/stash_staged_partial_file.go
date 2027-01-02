package stash

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StashStagedPartialFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Stash staged changes when a file is partially staged",
	ExtraCmdArgs: []string{},
	GitVersion:   AtLeast("git version 2.35.0"),
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file-staged", "line1\nline2\nline3\nline4\n")
		shell.Commit("initial commit")
		// The change to line2 is staged, and the change to line4 is left unstaged.
		shell.UpdateFile("file-staged", "line1\nline2 mod\nline3\nline4\n")
		shell.GitAdd("file-staged")
		shell.UpdateFile("file-staged", "line1\nline2 mod\nline3\nline4 mod\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		// The built-in view shows Committed ↔ Working, with both changes. Ctrl+PageDown twice shows
		// Staged ↔ Working, which has only the unstaged change of the fourth line.
		t.Views().Main().
			IsFocused().
			Content(Contains("+ line2 mod")).
			Content(Contains("+ line4 mod")).
			Press(config.Keybinding{"<c-pgdown>"}).
			Press(config.Keybinding{"<c-pgdown>"}).
			ContainsLines(
				Contains("- line4"),
				Contains("+ line4 mod"),
			).
			Content(DoesNotContain("- line2")).
			PressEscape()

		t.Views().Files().
			IsFocused().
			Press(keys.Files.ViewStashOptions)

		t.ExpectPopup().Menu().Title(Equals("What should be stashed?")).Select(MatchesRegexp("Only the staged changes$")).Confirm()

		t.ExpectPopup().Prompt().Title(Equals("Message for the stash (optional):")).Type("my stashed file").Confirm()

		t.Views().Stash().
			Focus().
			Lines(
				Contains("my stashed file"),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("file-staged").IsSelected(),
			)
		t.Views().Main().
			ContainsLines(
				Contains("- line2"),
				Contains("+ line2 mod"),
			).
			Content(DoesNotContain("line4 mod"))

		t.Views().Files().
			Focus().
			Lines(
				Contains("file-staged"),
			)

		t.Views().Main().
			ContainsLines(
				Contains("- line4"),
				Contains("+ line4 mod"),
			).
			Content(DoesNotContain("line2 mod"))
	},
})

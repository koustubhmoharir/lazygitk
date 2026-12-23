package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffWorkingFileAutocrlf = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With core.autocrlf, the built-in view compares the stored versions as the working tree has them, so only the changed line is shown as changed",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{{Type: "builtin"}}
	},
	SetupRepo: func(shell *Shell) {
		shell.SetConfig("core.autocrlf", "true")
		// Git stores the file with LF endings, and the working tree has it with CRLF.
		shell.CreateFileAndAdd("notes.txt", "one\r\ntwo\r\nthree\r\n")
		shell.Commit("first")
		shell.UpdateFile("notes.txt", "one\r\nchanged\r\nthree\r\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		rows := []*TextMatcher{
			Equals("1 1   one"),
			Equals("2   - two"),
			Equals("  2 + changed"),
			Equals("3 3   three"),
		}

		t.Views().Files().
			IsFocused().
			Lines(Contains("notes.txt").IsSelected())
		t.Views().Main().
			SelectedTab(Equals(t.Git().GetCommitHash("HEAD")[:8] + " vs Work")).
			ContainsLines(rows...)

		// Both the committed and the staged version are read in the same form.
		t.Views().Files().PressPrimaryAction()
		t.Views().Files().PressEnter()
		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"<c-pgdown>"}).
			SelectedTab(Equals(t.Git().GetCommitHash("HEAD")[:8] + " vs Stgd")).
			ContainsLines(rows...)
	},
})

package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffReviewModes = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Row and Text review modes select blocks and copy text; Enter edits on the right and Escape restores Text",
	SetupConfig: func(cfg *config.AppConfig) {
		setupBuiltinEditConfig(cfg)
		cfg.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("words.txt", "alpha\nold\nend\n")
		shell.Commit("first")
		shell.UpdateFile("words.txt", "alpha\nnew\nend\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "words.txt")
		main := t.Views().Main()
		t.Views().Options().Content(Contains("ROW")).Content(Contains("b Block"))
		main.NavigateToLine(Contains("+ new"))
		main.Press(config.Keybinding{"b"})
		main.SelectedLines(Contains("- old"), Contains("+ new"))
		main.Press(config.Keybinding{"b"})
		main.Press(config.Keybinding{" "})
		main.Press(config.Keybinding{"l"})
		main.Press(config.Keybinding{"h"})
		main.Press(config.Keybinding{"<shift+right>"})
		main.Press(config.Keybinding{"<c-c>"})
		t.FileSystem().FileContent("clipboard", Equals("n"))
		main.Press(config.Keybinding{"x"})
		main.Content(Contains("+ new")).Content(Contains("- old"))
		main.PressEscape()
		main.Press(config.Keybinding{"<home>"})
		main.Press(config.Keybinding{"l"})
		main.Press(config.Keybinding{"<shift+right>"})
		main.Press(config.Keybinding{"\\"})
		t.ExpectToast(Equals("Diff layout: side by side"))
		main.Content(Contains("│"))
		main.Press(config.Keybinding{"<c-c>"})
		t.FileSystem().FileContent("clipboard", Equals("e"))
		main.PressEscape()
		main.Press(config.Keybinding{"<home>"})
		main.Press(config.Keybinding{"<enter>"})
		editor := t.Views().DiffEditor().IsFocused()
		t.Views().Files().HasNoScreenArea()
		t.Views().Options().Content(Contains("EDIT")).Content(Contains("Alt+X Take"))
		editor.Press(config.Keybinding{"Z"})
		editor.Content(Contains("Znew"))
		editor.PressEscape()
		main.IsFocused().Content(Contains("Znew"))
		t.Views().Files().HasScreenArea()
		t.Views().Options().Content(Contains("TEXT")).Content(DoesNotContain("x Take"))
		main.Press(config.Keybinding{"x"})
		main.Content(Contains("Znew"))
		main.Press(config.Keybinding{" "})
		main.Press(config.Keybinding{"<c-z>"})
		main.Content(DoesNotContain("Znew"))
		main.Press(config.Keybinding{"<c-y>"})
		main.Content(Contains("Znew"))
		t.FileSystem().FileContent("words.txt", Equals("alpha\nnew\nend\n"))
	},
})

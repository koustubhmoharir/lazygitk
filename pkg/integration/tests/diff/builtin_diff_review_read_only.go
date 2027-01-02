package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffReviewReadOnly = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Click and F6 can inspect the read-only side in Row and Text, and Enter edits only on the right",
	SetupConfig: func(cfg *config.AppConfig) {
		setupWideBuiltinEditConfig(cfg)
		cfg.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("words.txt", "alpha\nold\nend\n")
		shell.Commit("first")
		shell.UpdateFile("words.txt", "alpha\nnew\nend\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		files := t.Views().Files().IsFocused().NavigateToLine(Contains("words.txt"))
		main := t.Views().Main().Content(Contains("│"))
		main.Click(3, 1)
		main.IsFocused()
		t.Views().Options().Content(Contains("Read only"))
		main.PressEnter()
		t.ExpectToast(Equals("Disabled: This side can't be edited."))
		main.IsFocused()
		main.PressEscape()
		files.IsFocused().PressEnter()
		main.IsFocused().NavigateToLine(Contains("new"))
		t.Views().Options().Content(Contains("Right")).Content(Contains("F6 Side"))
		main.Press(config.Keybinding{"<f6>"})
		t.Views().Options().Content(Contains("Left")).Content(Contains("Read only"))
		main.PressEnter()
		t.ExpectToast(Equals("Disabled: This side can't be edited."))
		main.Press(config.Keybinding{"<f6>"})
		main.Press(config.Keybinding{" "})
		main.Press(config.Keybinding{"<home>"})
		main.Press(config.Keybinding{"<f6>"})
		main.Press(config.Keybinding{"<shift+right>"})
		main.Press(config.Keybinding{"<c-c>"})
		t.FileSystem().FileContent("clipboard", Equals("o"))
		main.Press(config.Keybinding{"<f6>"})
		main.PressEnter()
		t.Views().DiffEditor().IsFocused().Press(config.Keybinding{"<f6>"})
		t.ExpectToast(Equals("Disabled: The other side can't be edited. To look at it, press Esc, then F6."))
		t.Views().DiffEditor().IsFocused()
	},
})

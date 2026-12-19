package blame

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var MessageAndSelection = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Blame shows the selected commit message and supports read-only text selection",
	Width:       220,
	Height:      55,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
	},
	SetupRepo: func(shell *Shell) {
		content := "alpha\nbeta\n" + strings.Repeat("x", 240) + " needle\n"
		shell.CreateFileAndAdd("words.txt", content)
		shell.RunCommand([]string{"git", "commit", "-m", "subject", "-m", "message body"})
		shell.UpdateFile("words.txt", content+"working\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "words.txt")
		view := t.Views().Blame().Subtitle(Contains("subject"))
		t.Views().Options().Content(Contains("Shift+Enter Message")).Content(Contains("w v Commits"))
		view.Press(config.Keybinding{"<shift+enter>"})
		t.ExpectPopup().Alert().Title(Contains("commit message")).Content(Contains("subject").Contains("message body")).Cancel()
		view.IsFocused().SelectedLine(Contains("alpha"))
		view.Press(config.Keybinding{"<home>"})
		view.Press(config.Keybinding{"<shift+right>"})
		view.Press(config.Keybinding{"<shift+right>"})
		t.Views().Options().Content(Contains("Ctrl+C Copy")).Content(Contains("Esc Clear"))
		view.Press(config.Keybinding{"<c-c>"})
		t.FileSystem().FileContent("clipboard", Equals("al"))
		view.PressEscape()
		view.IsFocused()
		view.Press(config.Keybinding{"j"})
		view.SelectedLine(Contains("beta"))
		view.Press(config.Keybinding{"<up>"})
		view.SelectedLine(Contains("alpha"))
		view.Press(config.Keybinding{"l"})
		view.Press(config.Keybinding{"h"})
		view.Press(config.Keybinding{"<right>"})
		view.Press(config.Keybinding{"<left>"})
		view.NavigateToLine(Contains("working"))
		t.Views().Options().Content(DoesNotContain("Message")).Content(DoesNotContain("Commits"))
		view.Press(config.Keybinding{"<shift+enter>"})
		t.ExpectToast(Equals("Disabled: This line is not committed yet"))
		view.IsFocused()

		// The match is beyond the viewport. The caret should land on it.
		view.FilterOrSearch("needle")
		view.SelectedLine(Contains("needle"))
		view.Press(config.Keybinding{"<shift+end>"})
		view.Press(config.Keybinding{"<c-c>"})
		t.FileSystem().FileContent("clipboard", Equals("needle"))
	},
})

package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SyntaxLanguage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "t d l in a blame colours it as the language chosen, and the diff beneath it too once the blame is left",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("main.qzx", "def main() {\n    return 1\n}\n")
		shell.Commit("first")
		shell.UpdateFile("main.qzx", "def main() {\n    return 2\n}\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// A keyword's colour, as the 256-colour palette of the test screen has it.
		const keyword = "#d7afff"

		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("main.qzx")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			IsFocused().
			Content(Contains("return 2")).
			DoesNotContainColoredText(keyword, "return")

		t.Views().Blame().Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Menu().Press(config.Keybinding{"l"})
		t.ExpectPopup().Menu().
			Title(Equals("Language for .qzx files (now plain text)")).
			Filter("Groovy").
			Confirm()
		t.ExpectToast(Equals(".qzx files are now coloured as Groovy."))
		t.Views().Blame().
			IsFocused().
			ContainsColoredText(keyword, "return")

		t.Views().Blame().PressEscape()
		t.Views().Files().IsFocused()
		t.Views().Main().ContainsColoredText(keyword, "return")
	},
})

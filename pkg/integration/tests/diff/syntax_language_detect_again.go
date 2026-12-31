package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SyntaxLanguageDetectAgain = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Detect automatically in t d l removes the choice for the extension, and the files are coloured as detected again",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("main.qzx", "old\n")
		shell.Commit("first")

		shell.UpdateFile("main.qzx", syntaxGroovySource)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("main.qzx"))

		t.Views().Files().Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Menu().Press(config.Keybinding{"l"})
		t.ExpectPopup().Menu().
			Title(Equals("Language for .qzx files (now plain text)")).
			Filter("Groovy").
			Confirm()
		t.ExpectToast(Equals(".qzx files are now coloured as Groovy."))
		t.Views().Main().ContainsColoredText(syntaxKeyword, "return")

		// Detect automatically is the first item, and it is the one that is marked, as no choice is left.
		t.Views().Files().Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Menu().Press(config.Keybinding{"l"})
		t.ExpectPopup().Menu().
			Title(Equals("Language for .qzx files (now Groovy)")).
			Select(Contains("Detect automatically")).
			Confirm()
		t.ExpectToast(Equals(".qzx files are now coloured as detected (plain text)."))
		t.Views().Main().DoesNotContainColoredText(syntaxKeyword, "return")

		t.FileSystem().PathNotPresent(".git/LAZYGITK_SYNTAX_LANGUAGES")
	},
})

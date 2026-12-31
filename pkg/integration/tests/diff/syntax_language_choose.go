package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// syntaxKeyword is the colour of a keyword in the Catppuccin Mocha style, #cba6f7, as the 256-colour palette of the
// test screen has it.
const syntaxKeyword = "#d7afff"

// syntaxGroovySource is Groovy's text, in a file whose extension names no language.
const syntaxGroovySource = "def main() {\n    return 1\n}\n"

var SyntaxLanguageChoose = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "t d l colours a file with an unknown extension as the language chosen, and the other files of its extension in the repository too, which the menu marks as chosen",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("main.qzx", "old\n")
		shell.CreateFileAndAdd("other.qzx", "old\n")
		shell.Commit("first")

		shell.UpdateFile("main.qzx", syntaxGroovySource)
		shell.UpdateFile("other.qzx", syntaxGroovySource)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("main.qzx"))
		t.Views().Main().
			Content(Contains("+ def main() {")).
			DoesNotContainColoredText(syntaxKeyword, "return")

		// The menu names the language the file is coloured as now, which is plain text, and filters by typing.
		t.Views().Files().Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Menu().Press(config.Keybinding{"l"})
		t.ExpectPopup().Menu().
			Title(Equals("Language for .qzx files (now plain text)")).
			Filter("Groovy").
			Confirm()

		t.ExpectToast(Equals(".qzx files are now coloured as Groovy."))
		t.Views().Main().ContainsColoredText(syntaxKeyword, "return")
		t.FileSystem().FileContent(".git/LAZYGITK_SYNTAX_LANGUAGES", Equals("{\n  \".qzx\": \"Groovy\"\n}\n"))

		// Another file of the extension is coloured too.
		t.Views().Files().NavigateToLine(Contains("other.qzx"))
		t.Views().Main().ContainsColoredText(syntaxKeyword, "return")

		// The menu opens on the language that is chosen, and marks it.
		t.Views().Files().Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Menu().Press(config.Keybinding{"l"})
		t.ExpectPopup().Menu().
			Title(Equals("Language for .qzx files (now Groovy)")).
			ContainsLines(Contains("Groovy")).
			Cancel()
	},
})

package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SyntaxLanguageCommitPage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "On a commit's page, t d l applies to the file under the cursor, not to the other files of the page",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        100,
	Height:       30,
	SetupConfig:  setupCommitViewReviewConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("alpha.qzx", "old\n")
		shell.CreateFileAndAdd("beta.qzy", "old\n")
		shell.Commit("first")

		shell.UpdateFileAndAdd("alpha.qzx", "alpha text\n")
		shell.UpdateFileAndAdd("beta.qzy", syntaxGroovySource)
		shell.Commit("second")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("second")).
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("+ def main() {"))

		// The page's file under the cursor is beta.qzy, whose extension the menu names.
		t.Views().Main().Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Menu().Press(config.Keybinding{"l"})
		t.ExpectPopup().Menu().
			Title(Equals("Language for .qzy files (now plain text)")).
			Filter("Groovy").
			Confirm()
		t.ExpectToast(Equals(".qzy files are now coloured as Groovy."))
		t.Views().Main().ContainsColoredText(syntaxKeyword, "return")

		// The cursor on alpha.qzx names that file's extension, and its choice is not changed.
		t.Views().Main().NavigateToLine(Contains("+ alpha text"))
		t.Views().Main().Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Menu().Press(config.Keybinding{"l"})
		t.ExpectPopup().Menu().
			Title(Equals("Language for .qzx files (now plain text)")).
			Cancel()
		t.Views().Main().IsFocused()
	},
})

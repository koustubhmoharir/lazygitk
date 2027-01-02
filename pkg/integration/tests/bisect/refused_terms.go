package bisect

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var RefusedTerms = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Git refuses bisect terms: the question asks again with the typed text and Git's reason, and no bisect is started until the terms are accepted",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.
			NewBranch("mybranch").
			CreateNCommits(10)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		oldTermPrompt := `Term for older commits, instead of "good":`
		newTermPrompt := `Term for newer commits, instead of "bad":`

		// In the default keymap b starts the branch keys (b f), so the bisect options are in the Git menu.
		openBisectOptions := func() {
			t.Views().Commits().Press(config.Keybinding{"g"})
			t.ExpectPopup().Menu().Title(Equals("g")).Select(Contains("View bisect options")).Confirm()
			t.ExpectPopup().Menu().Title(Equals("Bisect")).Select(Contains("Start with other terms than good and bad")).Confirm()
		}

		t.Views().Commits().
			Focus().
			SelectedLine(Contains("CI commit-10"))

		openBisectOptions()

		// Git refuses a command name as the old term. The question for it comes back with the typed text.
		t.ExpectPopup().Prompt().Title(Equals(oldTermPrompt)).Type("help").Confirm()
		t.ExpectToast(Equals("can't use the builtin command 'help' as a term"))
		t.ExpectPopup().Prompt().Title(Equals(oldTermPrompt)).InitialText(Equals("help")).Clear().Type("broken").Confirm()

		// Two equal terms are refused by the question for the new term, which keeps its text.
		t.ExpectPopup().Prompt().Title(Equals(newTermPrompt)).Type("broken").Confirm()
		t.ExpectToast(Equals("please use two different terms"))
		t.ExpectPopup().Prompt().Title(Equals(newTermPrompt)).InitialText(Equals("broken")).Cancel()

		// Cancelling the question starts no bisect.
		t.Views().Information().Content(DoesNotContain("Bisecting"))

		openBisectOptions()
		t.ExpectPopup().Prompt().Title(Equals(oldTermPrompt)).Type("broken").Confirm()
		t.ExpectPopup().Prompt().Title(Equals(newTermPrompt)).Type("fixed").Confirm()

		t.Views().Information().Content(Contains("Bisecting"))
	},
})

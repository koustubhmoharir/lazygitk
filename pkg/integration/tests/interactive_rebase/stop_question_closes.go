package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StopQuestionCloses = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The question whether to stop a rebase closes by itself when the rebase ends, and input works again",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("a", "a").Commit("one")
		shell.CreateFileAndAdd("b", "b").Commit("two")
		shell.CreateFileAndAdd("c", "c").Commit("three")
		shell.CreateFile(".git/hooks/pre-rebase", "#!/bin/sh\nsleep 6\n")
		shell.MakeExecutable(".git/hooks/pre-rebase")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("two")).
			Press(keys.Universal.Remove)

		t.WhileBusy(func() {
			t.ExpectPopup().Confirmation().Title(Contains("Drop")).Content(AnyString()).Confirm()

			// The status line shows the command after three seconds.
			t.Wait(3500)
			t.Views().AppStatus().Content(Contains("git rebase"))
			t.Views().Commits().PressEscape()

			t.ExpectPopup().Confirmation().
				Title(Equals("Stop the command")).
				Content(Contains("Stop `git rebase`?"))
			t.Wait(3000)

			t.Views().Commits().
				IsFocused().
				Lines(
					Contains("three"),
					Contains("one"),
				).
				NavigateToLine(Contains("one"))
		})
	},
})

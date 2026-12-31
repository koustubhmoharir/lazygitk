package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StopDropWithEscape = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Escape asks before it stops a rebase that blocks input; confirming stops it, and leaves the commits as they were",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("a", "a").Commit("one")
		shell.CreateFileAndAdd("b", "b").Commit("two")
		shell.CreateFileAndAdd("c", "c").Commit("three")
		shell.CreateFile(".git/hooks/pre-rebase", "#!/bin/sh\nsleep 30\n")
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

			// The question is answered while the rebase blocks every other key.
			t.ExpectPopup().Confirmation().
				Title(Equals("Stop the command")).
				Content(Contains("Stop `git rebase`? It may stop halfway, and you may have to abort or continue the rebase.")).
				Confirm()

			t.ExpectPopup().Alert().Title(Equals("Error")).Content(Contains("Stopped `git rebase`.")).Confirm()
			t.Views().Commits().
				IsFocused().
				Lines(
					Contains("three"),
					Contains("two"),
					Contains("one"),
				)
		})
	},
})

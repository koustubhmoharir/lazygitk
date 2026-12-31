package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var StopCommitWithEscape = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Escape asks before it stops a commit that a hook holds up; cancelling keeps the commit running and confirming stops it, with no commit made",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
		// A pre-commit hook that holds the commit up. Its sleep is a child of the commit,
		// so stopping the commit must stop it as well.
		shell.CreateFile(".git/hooks/pre-commit", "#!/bin/sh\nsleep 30\n")
		shell.MakeExecutable(".git/hooks/pre-commit")
		shell.CreateFile("file", "content")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			PressPrimaryAction().
			Press(keys.Files.CommitChanges)

		t.WhileBusy(func() {
			t.ExpectPopup().CommitMessagePanel().
				Title(Equals("Commit summary")).
				Type("Commit should be stopped").
				Confirm()

			// The status line shows the command after three seconds.
			t.Wait(3500)
			t.Views().AppStatus().Content(Contains("git commit"))

			t.Views().Files().PressEscape()
			t.ExpectPopup().Confirmation().
				Title(Equals("Stop the command")).
				Content(Contains("Stop `git commit`? It may stop halfway.")).
				Cancel()

			// The commit is still running, and Escape asks again.
			t.Views().AppStatus().Content(Contains("git commit"))
			t.Views().Files().PressEscape()
			t.ExpectPopup().Confirmation().
				Title(Equals("Stop the command")).
				Content(Contains("Stop `git commit`?")).
				Confirm()

			t.ExpectPopup().Alert().Title(Equals("Error")).Content(Contains("Stopped `git commit`.")).Confirm()
			t.Views().Commits().Content(DoesNotContain("Commit should be stopped"))
		})
	},
})

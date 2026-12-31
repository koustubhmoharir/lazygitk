package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var StopFetchWithEscape = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Escape stops a fetch from a remote that hangs, after the status line shows its time and command; the app is usable afterwards",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one").
			CloneIntoRemote("origin").
			SetBranchUpstream("master", "origin/master")
		// Stands in for a remote that hangs. The sleep is a child of the upload-pack
		// that the fetch waits for, so stopping the fetch must stop it as well.
		shell.CreateFile(".git/sleeping-upload-pack", `#!/bin/sh
sleep 30
exec git-upload-pack "$@"
`).
			MakeExecutable(".git/sleeping-upload-pack").
			SetConfig("remote.origin.uploadpack", ".git/sleeping-upload-pack")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		t.WhileBusy(func() {
			t.GlobalPress(config.Keybinding{"f"})

			// The status line shows the command after three seconds.
			t.Wait(3500)
			t.Views().AppStatus().Content(Contains("git fetch"))

			t.Views().Files().PressEscape()

			t.ExpectPopup().Alert().Title(Equals("Error")).Content(Contains("Stopped `git fetch")).Confirm()
			t.Views().AppStatus().Content(DoesNotContain("git fetch"))

			// The app is usable again: a second fetch runs, and is stopped the same way.
			t.GlobalPress(config.Keybinding{"f"})
			t.Wait(3500)
			t.Views().AppStatus().Content(Contains("git fetch"))
			t.Views().Files().PressEscape()
			t.ExpectPopup().Alert().Title(Equals("Error")).Content(Contains("Stopped `git fetch")).Confirm()

			t.Views().Branches().Focus()
		})
	},
})

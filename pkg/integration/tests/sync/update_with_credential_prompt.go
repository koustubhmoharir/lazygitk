package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var UpdateWithCredentialPrompt = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A fetch of Update that asks for credentials can be answered, though Update blocks input",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one").
			EmptyCommit("two").
			CloneIntoRemote("origin").
			SetBranchUpstream("master", "origin/master").
			HardReset("HEAD~1")
		// Stands in for a remote that asks. git-upload-pack's input is the
		// protocol, so it asks on the terminal, as SSH does.
		shell.CreateFile(".git/asking-upload-pack", `#!/bin/sh
printf "Username for 'github': " >/dev/tty
read username </dev/tty
printf "Password for 'github': " >/dev/tty
read password </dev/tty
[ "$username $password" = "username password" ] || exit 1
exec git-upload-pack "$@"
`).
			MakeExecutable(".git/asking-upload-pack").
			SetConfig("remote.origin.uploadpack", ".git/asking-upload-pack")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		t.Views().Files().Focus().Press(config.Keybinding{"u"})

		t.ExpectPopup().Prompt().Title(Equals("Username for github:")).Type("username").Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Password for github:")).Type("password").Confirm()

		t.ExpectPopup().Menu().Title(Equals("Update")).Content(Contains("Behind: 1"))
		t.Views().Menu().Press(config.Keybinding{"f"})
		t.Views().Commits().EventuallyContent(Contains("two"))
	},
})

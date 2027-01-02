package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FollowCredentialPrompt = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A submodule update that asks for credentials can be answered, though the checkout blocks input",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo: func(shell *Shell) {
		setupFollowedSubmodule(shell)
		// The hook asks on the terminal, as a fetch over SSH would.
		shell.CreateFile(".git/modules/lib/hooks/post-checkout", `#!/bin/sh
printf "Username for 'github': " >/dev/tty
read username </dev/tty
printf "Password for 'github': " >/dev/tty
read password </dev/tty
[ "$username $password" = "username password" ]
`).
			MakeExecutable(".git/modules/lib/hooks/post-checkout")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		switchToBranch(t, "old")

		t.ExpectPopup().Prompt().Title(Equals("Username for github:")).Type("username").Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Password for github:")).Type("password").Confirm()

		t.Views().Files().IsEmpty()
		expectSubmodule(t, "v1\n", false)
	},
})

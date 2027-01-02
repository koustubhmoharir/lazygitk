package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var HardResetReflogAsks = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A hard reset from the Reflog back to a commit that was soft reset away asks about a submodule that only has untracked files",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo: func(shell *Shell) {
		setupFollowedSubmodule(shell)
		shell.CreateFile("lib/untracked", "untracked\n")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		// Soft reset to the commit before the submodule update. Its commit stays in the Reflog.
		addSubmodule := t.Git().GetCommitHash("HEAD~1")
		t.Views().Commits().Focus().
			NavigateToLine(Contains("add submodule")).
			Press(config.Keybinding{"s"})
		t.ExpectPopup().Menu().Title(Equals("s"))
		t.Views().Menu().Press(config.Keybinding{"s"})
		t.ExpectPopup().Confirmation().
			Title(Equals("Soft reset")).
			Content(Contains(addSubmodule[:7])).
			Confirm()
		t.Views().Files().Content(Contains("lib"))

		// Hard reset from the Reflog to the update, which asks about the submodule's untracked file.
		t.Views().ReflogCommits().Focus().
			NavigateToLine(Contains("commit: update submodule")).
			Press(config.Keybinding{"s"})
		t.ExpectPopup().Menu().Title(Equals("s"))
		t.Views().Menu().Press(config.Keybinding{"h"})
		t.ExpectPopup().Menu().
			Title(Equals("Hard reset")).
			Select(Contains("Keep the changes in submodules")).
			Confirm()

		t.Views().Commits().
			TopLines(Contains("update submodule"))
		t.FileSystem().
			FileContent("lib/untracked", Equals("untracked\n")).
			FileContent("lib/file", Equals("v2\n"))
	},
})

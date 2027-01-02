package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var DeinitializeAllCancel = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Deinitialize all submodules asks first, and cancelling keeps their uncommitted changes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first commit")
		shell.CloneIntoSubmodule("my_submodule_name", "my_submodule_path")
		shell.GitAddAll()
		shell.Commit("add submodule")
		shell.CreateFile("my_submodule_path/dirty_file", "dirty content")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Submodules().Focus().
			Lines(
				Contains("my_submodule_name").IsSelected(),
			).
			Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"u"})
		t.ExpectPopup().Menu().Title(Equals("g u"))
		t.Views().Menu().Press(config.Keybinding{"b"})

		t.ExpectPopup().Menu().
			Title(Equals("All submodules")).
			Select(Contains("Deinitialize all")).
			Confirm()

		t.ExpectPopup().Confirmation().
			Title(Equals("Deinitialize all submodules?")).
			Content(Equals("Their directories will be emptied, and uncommitted changes in them will be lost. Their local repositories will stay.")).
			Cancel()

		t.FileSystem().FileContent("my_submodule_path/dirty_file", Equals("dirty content"))
		t.FileSystem().PathPresent(".git/modules/my_submodule_name")
	},
})

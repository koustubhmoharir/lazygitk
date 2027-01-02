package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StopTrackingFolderFiltered = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Stop tracking a directory under a glob filter stops tracking only the matching files, and the question counts them",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
	},
	SetupRepo: func(shell *Shell) {
		shell.
			CreateFileAndAdd("dir/a.txt", "a\n").
			CreateFileAndAdd("dir/b.txt", "b\n").
			CreateFileAndAdd("dir/c.log", "c\n").
			Commit("add dir").
			UpdateFile("dir/a.txt", "a, changed\n").
			UpdateFile("dir/b.txt", "b, changed\n").
			UpdateFile("dir/c.log", "c, changed\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"g"})
		t.ExpectPopup().Prompt().Title(Equals("Filter files by pattern:")).Type("*.txt").Confirm()

		t.Views().Files().
			SelectedLine(Contains("dir")).
			Press(keys.Files.IgnoreFile).
			Tap(func() {
				t.ExpectPopup().Menu().Title(Equals("Ignore or exclude file")).Select(Contains("Stop tracking")).Confirm()

				t.ExpectPopup().Confirmation().
					Title(Equals("Stop tracking")).
					Content(Equals("Stop tracking the 2 matching files in dir? They stay on your disk, but anyone who pulls the commit loses their copies.")).
					Confirm()
			})

		// The matching files stay on disk, and the file the filter hides is left alone.
		t.FileSystem().FileContent("dir/a.txt", Equals("a, changed\n"))
		t.FileSystem().FileContent("dir/b.txt", Equals("b, changed\n"))
		t.FileSystem().FileContent("dir/c.log", Equals("c, changed\n"))
	},
})

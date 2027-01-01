package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StopTracking = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Stop tracking a tracked file from the i menu: it stays on disk and its deletion from the repository is staged",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
	},
	SetupRepo: func(shell *Shell) {
		shell.
			CreateFileAndAdd("config.local", "secret\n").
			Commit("add config").
			UpdateFile("config.local", "secret, changed\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			SelectedLine(Contains("config.local")).
			Press(keys.Files.IgnoreFile).
			Tap(func() {
				t.ExpectPopup().Menu().Title(Equals("Ignore or exclude file")).Select(Contains("Stop tracking")).Confirm()

				t.ExpectPopup().Confirmation().
					Title(Equals("Stop tracking")).
					Content(Equals("Stop tracking config.local? It stays on your disk, but anyone who pulls the commit loses their copy.")).
					Confirm()
			})

		// The file stays on disk. Its removal from the index is staged, so Files shows it as deleted.
		t.FileSystem().FileContent("config.local", Equals("secret, changed\n"))
		t.Views().Files().
			IsFocused().
			ContainsLines(
				Contains("D  config.local"),
			)
	},
})

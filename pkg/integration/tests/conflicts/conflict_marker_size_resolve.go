package conflicts

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ConflictMarkerSizeResolve = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Takes a conflict in the merge editor for a file whose conflict-marker-size gitattribute makes its markers longer than usual",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shared.SetCustomConflictMarkerSize(shell)
		shared.CreateMergeConflictFileMultiple(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		startMarker := strings.Repeat("<", shared.CustomConflictMarkerSize)

		t.Views().Files().
			IsFocused().
			Lines(
				Contains("UU file").IsSelected(),
			).
			PressEnter()

		// The longer markers are recognized: both conflicts are listed
		t.Views().MergeWorkspace().
			IsFocused().
			Title(Contains("2 unresolved"))

		// x j takes the current side of the conflict at the cursor, and saving writes it
		t.Common().ResolveInMergeEditor("x", "j")

		t.FileSystem().FileContent("file", DoesNotContain(startMarker+" HEAD\nFirst Change"))
	},
})

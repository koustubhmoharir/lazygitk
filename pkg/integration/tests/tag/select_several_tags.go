package tag

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SelectSeveralTags = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Real default Tags selection: Space adds tags to an explicit set across an unselected row, Delete reviews all of the set, and t c clears it",
	SetupConfig: func(appConfig *config.AppConfig) {
		shared.UseDefaultKeymap(appConfig)
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial commit")
		// The tags are sorted by date, newest first. Give each tag's commit a date of its own.
		for i := 1; i <= 4; i++ {
			shell.EmptyCommitWithDate(fmt.Sprintf("commit %02d", i), fmt.Sprintf("2024-01-%02d 10:00:00", i))
			shell.CreateLightweightTag(fmt.Sprintf("tag-%02d", i), "HEAD")
		}
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		tags := t.Views().Tags().Focus()
		space := config.Keybinding{"<space>"}
		down := config.Keybinding{"j"}

		tags.Lines(
			Contains("tag-04").IsSelected(),
			Contains("tag-03"),
			Contains("tag-02"),
			Contains("tag-01"),
		)

		// Space on tag-04 and on tag-02 puts them in the set; tag-03, between them, is not.
		tags.Press(space)
		tags.Press(down).Press(down).Press(space)
		tags.ExplicitSelection(Contains("tag-04"), Contains("tag-02"))

		// Delete acts on the set: its menu asks about the selected tags, and cancelling keeps the set.
		tags.Press(config.Keybinding{"<delete>"})
		t.ExpectPopup().Menu().
			Title(Equals("Delete selected tags?")).
			Cancel()
		tags.ExplicitSelection(Contains("tag-04"), Contains("tag-02"))

		tags.Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"c"})
		tags.ExplicitSelection()
	},
})

package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var DetailsFollowRename = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The details of a line that a rename commit changed show that commit's rename and its change, not the whole file as added",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shared.SetupBlameHistory(shell)
		shell.RunCommand([]string{"git", "mv", "notes.txt", "other.txt"})
		shell.UpdateFile("other.txt", shared.BlameNotesWith("bob changed five", "renamed fifteen"))
		shell.RunCommand([]string{"git", "add", "other.txt"})
		shell.Commit("rename and change")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("rename and change")).
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("other.txt")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})

		t.Views().Blame().
			IsFocused().
			NavigateToLine(Contains("renamed fifteen"))
		t.Views().Secondary().
			Content(Contains("rename from notes.txt")).
			Content(Contains("+renamed fifteen")).
			Content(DoesNotContain("new file mode"))
	},
})

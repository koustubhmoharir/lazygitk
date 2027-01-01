package commit

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var MoveThroughFilesLoadsLast = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The main view shows the file that the cursor rests on, when it waits for the cursor to rest",
	ExtraCmdArgs: []string{},
	Skip:         false,
	// Other scenarios show each step at once.
	ExtraEnvVars: map[string]string{"LAZYGITK_TEST_SETTLE": "1"},
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		for i := range 6 {
			shell.CreateFileAndAdd(fmt.Sprintf("file%d", i), fmt.Sprintf("content %d\n", i))
		}
		shell.Commit("files")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().PressEnter()
		files := t.Views().CommitFiles().IsFocused()
		for range 6 {
			files.SelectNextItem()
		}
		files.SelectedLine(Contains("file5"))
		t.Views().Main().Title(Contains("Empty vs ")).Content(Contains("content 5").DoesNotContain("content 4"))
		// Enter doesn't wait, and shows the same file.
		files.SelectPreviousItem().PressEnter()
		t.Views().Main().IsFocused().Content(Contains("content 4").DoesNotContain("content 5"))
	},
})

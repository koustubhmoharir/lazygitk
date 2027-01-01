package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var MergeEditorLeaveSaveChangedFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Leaving the merge editor with unsaved edits and Save asks about a file that changed on disk; Overwrite saves and leaves",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Git.AutoStageResolvedConflicts = false
	},
	SetupRepo: shared.CreateMergeConflictFiles,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenMergeConflictFile(t)
		shared.TakeIncomingMergeConflict(t)
		t.Shell().UpdateFile(shared.MergeConflictedFile, shared.MergeOutsideChange)

		t.GlobalPress(config.Keybinding{"<esc>"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to file1?")).
			Select(Contains("→ Save")).
			Confirm()
		t.ExpectPopup().Menu().
			Title(Equals("File changed")).
			Select(Contains("Overwrite it with your edits")).
			Confirm()
		t.Views().Files().IsFocused()
		t.FileSystem().FileContent(shared.MergeConflictedFile, Equals(shared.SecondChangeFileContent))
	},
})

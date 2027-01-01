package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var MergeEditorLeaveSaveReloadStays = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Leaving the merge editor with Save asks about a file that changed on disk; Reload keeps the editor open with the file from disk",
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
			Select(Contains("→ Save")).
			Confirm()
		t.ExpectPopup().Menu().
			Title(Equals("File changed")).
			Select(Contains("Reload it and lose your edits")).
			Confirm()
		t.Views().MergeWorkspace().IsFocused().Content(Contains("outside"))
		t.FileSystem().FileContent(shared.MergeConflictedFile, Equals(shared.MergeOutsideChange))
	},
})

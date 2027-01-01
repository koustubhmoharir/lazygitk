package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var MergeEditorChangedFileReload = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Ctrl+S in the merge editor asks when the working file changed on disk; Reload shows the file from disk and loses the edits",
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

		t.GlobalPress(config.Keybinding{"<c-s>"})
		t.ExpectPopup().Menu().
			Title(Equals("File changed")).
			Select(Contains("Reload it and lose your edits")).
			Confirm()
		t.Views().MergeWorkspace().IsFocused().Content(Contains("outside"))
		t.FileSystem().FileContent(shared.MergeConflictedFile, Equals(shared.MergeOutsideChange))

		// Nothing is left to save, so Escape leaves the editor without a question.
		t.GlobalPress(config.Keybinding{"<esc>"})
		t.Views().Files().IsFocused()
		t.FileSystem().FileContent(shared.MergeConflictedFile, Equals(shared.MergeOutsideChange))
	},
})

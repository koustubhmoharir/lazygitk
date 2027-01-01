package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var MergeEditorSaveRefusedWhenStagedOutside = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Saving the merge editor is refused, with the reason, when the file was staged outside the editor; the edits stay in the editor",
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
		t.Shell().GitAdd(shared.MergeConflictedFile)

		t.GlobalPress(config.Keybinding{"<c-s>"})
		t.ExpectToast(Equals("Not saved: file1 was staged outside this editor, so Git no longer lists it as conflicted."))
		t.Views().MergeWorkspace().IsFocused()
		t.FileSystem().FileContent(shared.MergeConflictedFile, Contains("<<<<<<<"))
	},
})

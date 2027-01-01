package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var MergeEditorChangedFileKeepEditing = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Ctrl+S in the merge editor asks when the working file changed on disk; Keep editing leaves the edits and the file as they are",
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
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().MergeWorkspace().IsFocused().Content(Contains("Second Change"))
		t.FileSystem().FileContent(shared.MergeConflictedFile, Equals(shared.MergeOutsideChange))

		// The edits are still there to be discarded by the leave question.
		t.GlobalPress(config.Keybinding{"<esc>"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to file1?")).
			Select(Contains("Discard")).
			Confirm()
		t.Views().Files().IsFocused()
		t.FileSystem().FileContent(shared.MergeConflictedFile, Equals(shared.MergeOutsideChange))
	},
})

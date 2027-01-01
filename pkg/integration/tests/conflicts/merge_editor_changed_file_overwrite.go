package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var MergeEditorChangedFileOverwrite = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Ctrl+S in the merge editor asks when the working file changed on disk; Overwrite writes the edits over the change and stays in the editor",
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
			Content(Contains("The working file has changed since you started editing.")).
			Select(Contains("Overwrite it with your edits")).
			Confirm()
		t.FileSystem().FileContent(shared.MergeConflictedFile, Equals(shared.SecondChangeFileContent))
		t.Views().MergeWorkspace().IsFocused()
		t.Views().Options().Content(Contains("Saved. Stage the file in Files when it is resolved."))

		// The file is still unmerged in the index, since nothing was staged.
		t.GlobalPress(config.Keybinding{"<esc>"})
		t.Views().Files().
			IsFocused().
			Lines(
				Equals("▼ /"),
				Equals("  UU file1").IsSelected(),
				Equals("  UU file2"),
			)
	},
})

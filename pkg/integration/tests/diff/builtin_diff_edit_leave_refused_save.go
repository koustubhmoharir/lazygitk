package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditLeaveRefusedSave = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "When the answer to one side is Discard and the other side's save is refused by its conflict question, Cancel there discards nothing: the Working edit is still on screen, and the file and index are as they were",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", notesWith("staged five", "line 15"))
		shell.UpdateFile("notes.txt", notesWith("staged five", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})

		// Staged gets the working line after its own line 15, so Staged is unsaved; then Working takes
		// the staged line back, so both sides are unsaved and agree.
		t.Views().Main().Press(config.Keybinding{"<f6>"})
		t.Views().Main().NavigateToLine(Contains("+ unstaged fifteen"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Press(config.Keybinding{"<f6>"})
		t.Views().Main().NavigateToLine(Contains("- line 15"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(Contains("No changes between Staged and Working"))

		// Another program changes the index only, so saving the Staged side will be refused.
		t.Shell().RunShellCommand(`git update-index --cacheinfo 100644,$(printf 'outside five\nline 15\n' | git hash-object -w --stdin),notes.txt`)

		// The first question is about Working, the second about Staged. Working is answered with a
		// discard, which is only carried out once every save has gone through; Staged's save is refused.
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("2 → Discard")).
			Confirm()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the staged version?")).
			Select(Contains("1 → Save")).
			Confirm()
		t.ExpectPopup().Menu().
			Title(Equals("File changed")).
			Content(Contains("The staged version has changed since you started editing.")).
			Select(Contains("Keep editing")).
			Confirm()

		// Nothing was discarded: the Working edit is on screen, the file keeps its content, and the index
		// keeps the outside change.
		t.Views().Main().IsFocused()
		t.Views().Main().Content(Contains("No changes between Staged and Working"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("staged five", "unstaged fifteen")))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals("outside five\nline 15\n"))
	},
})

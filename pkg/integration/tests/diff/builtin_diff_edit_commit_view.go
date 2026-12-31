package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditCommitView = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "While a commit's changed file is in the built-in view, x does nothing and Space switches review mode, and a working file selected in Files is not edited by z u or Ctrl+S: z u does nothing in the commit's diff, and Ctrl+S saves nothing",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", notesWith("committed five", "line 15"))
		shell.Commit("second")
		shell.UpdateFile("notes.txt", notesWith("committed five", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		savedWorking := notesWith("committed five", "unstaged fifteen")

		openBuiltinWorkingFile(t, "notes.txt")

		// The changed file of commit "second" is shown in the built-in view from Commit files, while
		// the Files selection still names the working file.
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("second")).
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("notes.txt")).
			PressEnter()
		t.Views().Main().
			IsFocused().
			Content(Contains("committed five"))

		// A commit's diff is read-only: x does nothing and Space switches review mode, with no prompt and no patch built.
		t.Views().Main().NavigateToLine(Contains("- line 5"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Press(config.Keybinding{"<space>"})
		t.Views().Confirmation().IsInvisible()
		t.Views().Information().Content(DoesNotContain("Building patch"))
		t.Views().Main().IsFocused()

		t.Views().Main().Press(config.Keybinding{"<space>"})

		// z u in a commit's diff has no unsaved edit to take back, and asks nothing.
		t.Views().Main().Press(config.Keybinding{"z"})
		t.Views().Main().Press(config.Keybinding{"u"})
		// z is a group key with nothing to offer here, so the printable keys after it
		// are ignored for half a second. Wait that out before g h t below.
		t.Wait(600)
		t.Views().Confirmation().IsInvisible()
		t.Views().Main().IsFocused()

		// Ctrl+S in the commit's diff saves nothing and opens nothing: the view stays as it is.
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.Views().Main().IsFocused()

		// The working file, the index and the commit are as they were.
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(notesWith("committed five", "line 15")))
		t.Views().Main().Content(Contains("committed five"))

		// g h t still toggles the line into the custom patch, which changes nothing in the commit.
		pressEditPath(t, t.Views().Main(), "g", "h", "t")
		t.Views().Information().Content(Contains("Building patch"))
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
	},
})

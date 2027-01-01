package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ComparisonFileRevision = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Compare a file with a revision and save a taken line to Working while preserving the index",
	SetupConfig: setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("original")
		shell.UpdateFileAndAdd("notes.txt", notesWith("staged five", "line 15"))
		shell.UpdateFile("notes.txt", notesWith("staged five", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		hash := t.Git().GetCommitHash("HEAD")
		t.Views().Files().Focus().NavigateToLine(Contains("notes.txt")).Press(config.Keybinding{"d"})
		t.GlobalPress(config.Keybinding{"c"})
		t.ExpectPopup().Prompt().Title(Equals("Compare notes.txt with:")).Type(hash[:7]).Confirm()
		t.Views().Main().IsFocused().NavigateToLine(Contains("- line 15")).Press(config.Keybinding{"x"})
		// With unsaved edits, their question is the only one.
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().Title(Equals("Unsaved changes")).Content(Contains("Save the changes to the working file?")).Select(Contains("Keep editing")).Confirm()
		t.Views().Main().IsFocused().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("staged five", "line 15\nunstaged fifteen")))
		t.Views().Main().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of " + hash[:8] + " with Work.")).Cancel()
		t.Views().Main().IsFocused().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of " + hash[:8] + " with Work.")).Confirm()
		t.Views().Files().IsFocused()
		pressEditPath(t, t.Views().Files(), "d", "s")
		t.Views().Main().IsFocused().SelectedTab(Equals("Stgd vs Work")).PressEscape()
		pressEditPath(t, t.Views().Files().IsFocused(), "d", "w")
		t.Views().Main().IsFocused().SelectedTab(Equals(hash[:8] + " vs Work")).PressEscape()
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(notesWith("staged five", "line 15")))
	},
})

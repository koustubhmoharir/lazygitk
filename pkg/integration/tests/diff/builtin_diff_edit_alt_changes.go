package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditAltChanges = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Alt+B and Alt+X take a changed block in the editor, Ctrl+Z undoes it, and Alt+] moves to another change before saving",
	SetupConfig: setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")
		shell.UpdateFile("notes.txt", notesWith("changed five", "changed fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ changed five"))
		editor := t.Views().DiffEditor()
		editor.Press(config.Keybinding{"<alt+b>"})
		editor.Press(config.Keybinding{"<alt+x>"})
		editor.Content(DoesNotContain("changed five")).Content(Contains("changed fifteen"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("changed five", "changed fifteen")))
		editor.Press(config.Keybinding{"<c-z>"})
		editor.Content(Contains("changed five"))
		editor.Press(config.Keybinding{"<alt+]>"})
		editor.Press(config.Keybinding{"<alt+b>"})
		editor.Press(config.Keybinding{"<alt+x>"})
		editor.Content(Contains("changed five")).Content(DoesNotContain("changed fifteen"))
		editor.Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("changed five", "line 15")))
	},
})

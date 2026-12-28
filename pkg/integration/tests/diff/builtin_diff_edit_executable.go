package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditExecutable = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A deleted executable file is restored from the built-in view with its permission: x takes its committed lines back, and Ctrl+S creates the file with the mode it had in Committed",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("run.sh", "echo one\necho two\n")
		shell.RunShellCommand("chmod +x run.sh && git add run.sh")
		shell.Commit("first")
		shell.DeleteFile("run.sh")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "run.sh")

		// The file is gone from disk. x takes the committed lines, which creates it.
		t.Views().Main().NavigateToLine(Contains("- echo one"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Press(config.Keybinding{"<c-s>"})

		t.FileSystem().FileContent("run.sh", Equals("echo one\n"))
		// Only the owner's bit, as the umask decides about the others.
		t.Shell().RunShellCommand(`ls -l run.sh | cut -c4 > run-mode.txt`)
		t.FileSystem().FileContent("run-mode.txt", Equals("x\n"))
	},
})

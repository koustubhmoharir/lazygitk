package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

// This scenario keeps the fork's own defaults for the renderers and the keys: it does not set
// git.diffRenderers. Only a single file's diff is shown by the built-in view; a folder is not.
var BuiltinDefaultRenderer = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "By default the built-in view shows a working file and a commit's changed file, and a folder is shown by git's own diff",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "line 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7\nline 8\nline 9\nline 10\n"+
			"line 11\nline 12\nline 13\nline 14\nline 15\nline 16\nline 17\nline 18\nline 19\nline 20\n")
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", "line 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7\nline 8\nline 9\nchanged ten\n"+
			"line 11\nline 12\nline 13\nline 14\nline 15\nline 16\nline 17\nline 18\nline 19\nline 20\n")
		shell.CreateFileAndAdd("dir/other.txt", "other\n")
		shell.Commit("second")

		shell.UpdateFile("notes.txt", "line 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7\nline 8\nline 9\nchanged ten\n"+
			"line 11\nline 12\nline 13\nline 14\nline 15\nline 16\nline 17\nline 18\nline 19\nchanged twenty\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// A working file: Files opens it in the built-in view, with its three comparisons as tabs.
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("notes.txt")).
			PressEnter()
		t.Views().Main().
			IsFocused().
			Tabs(t.Git().GetCommitHash("HEAD")[:8]+" vs Work", t.Git().GetCommitHash("HEAD")[:8]+" vs Stgd", "Stgd vs Work").
			Content(Contains("changed twenty"))
		t.Views().Main().PressEscape()

		// A commit's changed file is in the built-in view too: its unchanged lines are folded.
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
			Content(Contains("⋯ 6 unchanged lines")).
			Content(Contains("changed ten"))
		t.Views().Main().PressEscape()

		// A folder is not one file, so git's own diff shows it, with no folded lines.
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("dir")).
			Tap(func() {
				t.Views().Main().Content(Contains("other")).Content(DoesNotContain("unchanged lines"))
			})
	},
})

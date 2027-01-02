package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkMergeReviewRows = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "The rows above the files of a merge review show J and K, and Final unless it is the merge; they scroll with the list and a click on a file selects it",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo:   shared.CreateMergeCommit,
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		merge := t.Git().GetCommitHash("HEAD")
		j := t.Git().GetCommitHash("HEAD^1")
		k := t.Git().GetCommitHash("HEAD^2")
		press := func(keys ...string) {
			for _, k := range keys {
				t.GlobalPress(config.Keybinding{k})
			}
		}

		// Final is the merge: J and K, then the file, and no Final row.
		t.Views().Commits().Focus()
		press("d", "m", "m")
		t.Views().CommitFiles().IsFocused().TopLines(
			Contains("J  "+j[:8]),
			Contains("K  "+k[:8]),
			Contains("file"),
		)
		press("<esc>")
		t.ExpectPopup().Confirmation().Title(Equals("Leave the merge review?")).Content(Contains("This closes the review of " + merge[:8])).Confirm()

		// Final is Work: its row says so. An untracked file is listed too, before "file".
		t.Shell().CreateFile("extra.txt", "extra\n")
		t.Views().Commits().Focus()
		press("d", "m", "w")
		t.Views().CommitFiles().IsFocused().TopLines(
			Contains("J  "+j[:8]),
			Contains("K  "+k[:8]),
			Contains("F  Working tree"),
			Contains("▼ /"),
			Contains("extra.txt"),
			Contains("file"),
		)

		// A click on a file selects it. The rows above the files are not files.
		t.Views().CommitFiles().SelectedLine(Contains("extra.txt"))
		press("<down>")
		t.Views().CommitFiles().SelectedLine(Contains("file"))
		t.Views().CommitFiles().Click(1, 4)
		t.Views().CommitFiles().SelectedLine(Contains("extra.txt"))
		press("<esc>")
		t.ExpectPopup().Confirmation().Title(Equals("Leave the merge review?")).Content(Contains("This closes the review of " + merge[:8])).Confirm()

		// Final is another commit: its hash and subject are in the row.
		t.Views().Commits().Focus()
		press("d", "m", "c")
		t.ExpectPopup().Prompt().Title(Equals("Compare the merge with commit:")).Type(j[:8]).Confirm()
		t.Views().CommitFiles().IsFocused().TopLines(
			Contains("J  "+j[:8]),
			Contains("K  "+k[:8]),
			Contains("F  "+j[:8]),
		)

		// A filter that hides every file keeps the rows. Escape clears the glob first.
		press("w", "g")
		t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).Type("nomatch").Confirm()
		t.Views().CommitFiles().TopLines(
			Contains("J  "+j[:8]),
			Contains("K  "+k[:8]),
			Contains("F  "+j[:8]),
			Contains("No matching files"),
		)
		press("<esc>")
		t.Views().CommitFiles().IsFocused().TopLines(Contains("J  "+j[:8]), Contains("K  "+k[:8]), Contains("F  "+j[:8]), Contains("file"))
		press("<esc>")
		t.ExpectPopup().Confirmation().Title(Equals("Leave the merge review?")).Content(Contains("This closes the review of " + merge[:8])).Confirm()
		t.Views().Commits().IsFocused()
	},
})

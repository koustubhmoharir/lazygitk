package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkSimplifiedGraphEnter = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Enter or a double click on a collapsed row lists only its commits, which stay so across a refresh; on a Shift range and a commit, and v d on a row, the changed files are listed",
	SetupConfig: setupSimplifiedGraphConfig,
	SetupRepo: func(shell *Shell) {
		commitEach(shell, "root", "r1", "r2", "r3", "head")
		// The tag keeps head on a row of its own after another commit is made.
		shell.CreateLightweightTag("v1", "HEAD")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		enter := config.Keybinding{"<enter>"}
		esc := config.Keybinding{"<esc>"}
		f5 := config.Keybinding{"<f5>"}

		commits := t.Views().Commits().Focus()
		pressPrefixed(t, commits, "w", "s")
		rows := []*TextMatcher{Contains("head"), Contains("3 commits"), Contains("root")}
		commits.Lines(rows...)

		// The hints say what Enter does where the cursor is.
		t.Views().Options().Content(Contains("Enter Changed files").DoesNotContain("Row commits"))
		commits.NavigateToLine(Contains("3 commits"))
		t.Views().Options().Content(Contains("Enter Row commits  v d Changed files"))

		commits.Press(enter)
		subCommits := t.Views().SubCommits().IsFocused()
		rowCommits := []*TextMatcher{Contains("r3"), Contains("r2"), Contains("r1")}
		subCommits.Title(Contains("Commits (3 commits)")).Lines(rowCommits...)
		expectGitSubjects(t, "HEAD~3^..HEAD~1", "r3\nr2\nr1\n")

		// A refresh keeps to the range, although HEAD has moved.
		t.Shell().EmptyCommit("later")
		subCommits.Press(f5)
		t.Views().Commits().ContainsLines(Contains("later"))
		subCommits.Lines(rowCommits...)

		// Commands that rewrite do nothing here, and w s is Commits' alone.
		subCommits.Press(config.Keybinding{"<delete>"}).Press(config.Keybinding{"<f2>"})
		t.Views().Confirmation().IsInvisible()
		t.Views().CommitMessage().IsInvisible()
		subCommits.IsFocused().Lines(rowCommits...)

		// t l s is refused, since the list is only a part of the branch.
		subCommits.Press(config.Keybinding{"t"})
		t.ExpectPopup().Menu().Title(Equals("t"))
		t.Views().Menu().Press(config.Keybinding{"l"}).Press(config.Keybinding{"s"})
		t.ExpectToast(Contains("only a part of a branch"))
		t.Views().Menu().Press(esc).Press(esc)
		subCommits.IsFocused().Subtitle(Equals("")).Lines(rowCommits...)

		// Its own selection: Space, then Escape clears it, and Escape again returns to
		// the row, still collapsed.
		subCommits.Press(config.Keybinding{"<space>"}).Subtitle(Equals("1 selected"))
		subCommits.Press(esc).Subtitle(Equals(""))
		subCommits.Press(esc)
		commits.IsFocused().SelectedLine(Contains("3 commits"))

		// A path filter set while the row's commits are shown is no error.
		commits.Press(enter)
		subCommits.IsFocused()
		pressPrefixed(t, subCommits, "w", "p")
		t.ExpectPopup().Prompt().Title(Equals("File or directory to filter by:")).Type("r2.txt").Confirm()
		commits.IsFocused().Lines(Contains("r2"))
		pressPrefixed(t, commits, "w", "c")
		// The cursor goes back to the commit it was on in the filtered log.
		commits.SelectedLine(Contains("r2")).Press(config.Keybinding{"<left>"})
		commits.Lines(Contains("later"), rows[0], rows[1], rows[2])

		// w v from the list shows the commit in Commits, expanding its row.
		commits.NavigateToLine(Contains("3 commits")).Press(enter)
		subCommits.IsFocused().NavigateToLine(Contains("r2"))
		pressPrefixed(t, subCommits, "w", "v")
		commits.IsFocused().SelectedLine(Contains("r2"))
		commits.ContainsLines(Contains("r3"), Contains("r2"), Contains("r1"))
		commits.Press(config.Keybinding{"<left>"})
		commits.ContainsLines(Contains("head"), Contains("3 commits"), Contains("root"))

		// With a Shift range Enter lists the changed files of the range.
		commits.NavigateToLine(Contains("head")).Press(config.Keybinding{"J"})
		commits.Press(enter)
		files := t.Views().CommitFiles().IsFocused()
		files.Content(Contains("r1.txt").Contains("r2.txt").Contains("r3.txt").Contains("head.txt"))
		files.Press(esc)
		commits.IsFocused().Press(esc)

		// v d on the row lists the changed files of all its commits.
		commits.NavigateToLine(Contains("3 commits"))
		pressPrefixed(t, commits, "v", "d")
		files.IsFocused().Content(Contains("r1.txt").Contains("r2.txt").Contains("r3.txt").DoesNotContain("head.txt"))
		files.Press(esc)

		// A double click does what Enter does.
		commits.IsFocused().DoubleClick(3, rowOfCollapsed)
		subCommits.IsFocused().Lines(rowCommits...)
		subCommits.Press(esc)

		// On a commit Enter lists its files.
		commits.IsFocused().NavigateToLine(Contains("head")).Press(enter)
		files.IsFocused().Content(Contains("head.txt").DoesNotContain("r1.txt"))
		files.Press(esc)

		// Sub-commits opened another way has no range left over.
		t.Views().Branches().Focus().Press(enter)
		subCommits.IsFocused().ContainsLines(Contains("head"), Contains("r3"), Contains("r2"), Contains("r1"), Contains("root"))
		expectGitSubjects(t, "master", "later\nhead\nr3\nr2\nr1\nroot\n")
	},
})

// The view line of the collapsed row: after "later" and "head".
const rowOfCollapsed = 2

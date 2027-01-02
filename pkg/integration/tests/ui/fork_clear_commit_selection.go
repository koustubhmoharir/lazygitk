package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkClearCommitSelection = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Real default t c clears the commit selection, including filtered-out commits and a Shift run, keeping the cursor, the log filter and the focus, in Commits, Sub-commits and Reflog",
	SetupConfig: func(appConfig *config.AppConfig) {
		loaded := appConfig.GetUserConfig()
		appearance := loaded.Gui
		// Replace the entire value to clear legacy-field provenance from the shared
		// compatibility config, rather than accidentally testing explicit overrides.
		*loaded = *config.GetDefaultConfigForPlatform(config.KeybindingPlatform())
		loaded.Gui = appearance
		loaded.Gui.ShowRootItemInFileTree = true
		loaded.DisableStartupPopups = true
		loaded.PromptToReturnFromSubprocess = false
		loaded.Git.AutoDetectExternalChanges = false
		loaded.Git.AutoFetch = false
		loaded.Git.AutoRefresh = false
		loaded.Git.Log.ShowGraph = "never"
	},
	SetupRepo: func(shell *Shell) {
		// Newest first in the list: foxtrot, echo, delta, charlie, bravo, alpha, base.
		// A path filter on dir keeps echo, delta, charlie and alpha.
		shell.CreateFileAndAdd("base.txt", "base\n").Commit("base").
			CreateDir("dir").
			CreateFileAndAdd("dir/a.txt", "a\n").Commit("alpha").
			CreateFileAndAdd("b.txt", "b\n").Commit("bravo").
			CreateFileAndAdd("dir/c.txt", "c\n").Commit("charlie").
			CreateFileAndAdd("dir/d.txt", "d\n").Commit("delta").
			CreateFileAndAdd("dir/e.txt", "e\n").Commit("echo").
			CreateFileAndAdd("f.txt", "f\n").Commit("foxtrot").
			// A branch with history of its own, to open Sub-commits from Branches.
			NewBranchFrom("side", "HEAD~2").
			Checkout("master")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		space := config.Keybinding{"<space>"}
		down := config.Keybinding{"j"}
		shiftDown := config.Keybinding{"J"}
		esc := config.Keybinding{"<esc>"}
		clearSelection := func(view *ViewDriver) {
			view.Press(config.Keybinding{"t"})
			t.ExpectPopup().Menu().Title(Equals("t"))
			t.Views().Menu().Press(config.Keybinding{"c"})
		}

		commits := t.Views().Commits().Focus()

		// With nothing selected, neither the hints bar nor the t menu offers the command.
		t.Views().Options().Content(DoesNotContain("Clear selection"))
		commits.Press(config.Keybinding{"t"})
		t.ExpectPopup().Menu().Title(Equals("t"))
		t.Views().Menu().Content(DoesNotContain("Clear selection")).Press(esc)
		commits.IsFocused()

		// Select foxtrot and charlie, which are not adjacent.
		commits.NavigateToLine(Contains("foxtrot")).Press(space)
		commits.NavigateToLine(Contains("charlie")).Press(space)
		commits.ExplicitSelection(Contains("foxtrot"), Contains("charlie"))
		t.Views().Options().Content(Contains("t c Clear selection"))

		// A path filter hides foxtrot, which stays selected and counted. The cursor is
		// moved to delta, so that it is not on a selected commit.
		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"p"})
		t.ExpectPopup().Prompt().Title(Equals("File or directory to filter by:")).Type("dir").Confirm()
		filtered := []*TextMatcher{Contains("echo"), Contains("delta"), Contains("charlie"), Contains("alpha")}
		commits.Lines(filtered...)
		commits.Subtitle(Equals("2 selected, 1 not shown"))
		commits.NavigateToLine(Contains("delta"))
		commits.ExplicitSelection(Contains("charlie"))
		t.Views().Information().Content(Contains("Filtering by 'dir'"))

		// t c empties the set, hidden commit included, and leaves the cursor and filter.
		clearSelection(commits)
		commits.ExplicitSelection()
		commits.Subtitle(Equals(""))
		t.Views().Options().Content(DoesNotContain("Clear selection"))
		commits.IsFocused()
		commits.SelectedLineIdx(1)
		commits.SelectedLines(Contains("delta"))
		commits.Lines(filtered...)
		t.Views().Information().Content(Contains("Filtering by 'dir'"))

		// Escape then removes the filter, and foxtrot is shown unselected.
		commits.Press(esc)
		commits.LineCount(EqualsInt(7))
		commits.ExplicitSelection()

		// A Shift run is cancelled without joining the set.
		commits.NavigateToLine(Contains("foxtrot")).Press(space).
			Press(down).Press(down).
			Press(shiftDown).Press(shiftDown)
		commits.ExplicitSelection(Contains("foxtrot"), Contains("delta"), Contains("charlie"), Contains("bravo"))
		clearSelection(commits)
		commits.ExplicitSelection()
		commits.SelectedLines(Contains("bravo"))
		commits.Press(down)
		commits.ExplicitSelection()
		commits.SelectedLines(Contains("alpha"))

		// The same for a run with no set, by clicking the hint.
		commits.Press(shiftDown)
		commits.ExplicitSelection(Contains("alpha"), Contains("base"))
		t.ClickHint("Clear selection")
		commits.ExplicitSelection()
		commits.SelectedLines(Contains("base"))

		// Sub-commits.
		t.Views().Branches().Focus().NavigateToLine(Contains("side")).
			PressEnter()
		subCommits := t.Views().SubCommits().IsFocused()
		subCommits.Press(space)
		subCommits.Subtitle(Equals("1 selected"))
		clearSelection(subCommits)
		subCommits.ExplicitSelection()
		subCommits.Subtitle(Equals(""))
		subCommits.IsFocused()

		// Reflog.
		reflog := t.Views().ReflogCommits().Focus()
		reflog.NavigateToLine(Contains("commit: foxtrot")).Press(space)
		reflog.Subtitle(Equals("1 selected"))
		clearSelection(reflog)
		reflog.ExplicitSelection()
		reflog.Subtitle(Equals(""))
		reflog.IsFocused()
		reflog.SelectedLine(Contains("commit: foxtrot"))
	},
})

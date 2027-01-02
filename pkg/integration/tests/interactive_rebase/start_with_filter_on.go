package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var StartWithFilterOn = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "With a log filter on, g i asks to remove the filter and continue; the menu then opens on the same commit, Cancel keeps the filter, and a range is not carried over",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.
			CreateFileAndAdd("base.txt", "base\n").Commit("base").
			NewBranch("feature").
			CreateFileAndAdd("shared.txt", "one\n").Commit("feature one").
			CreateFileAndAdd("other.txt", "two\n").Commit("feature two").
			UpdateFileAndAdd("shared.txt", "three\n").Commit("feature three")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// g i is a prefix: g opens its menu, and i starts the rebase from there.
		startInteractiveRebase := func(commits *ViewDriver) {
			commits.Press(config.Keybinding{"g"})
			t.ExpectPopup().Menu().Title(Equals("g"))
			t.Views().Menu().Press(config.Keybinding{"i"})
		}

		// A path filter on shared.txt hides feature two, which lies between the other two.
		commits := t.Views().Commits().Focus()
		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"p"})
		t.ExpectPopup().Prompt().Title(Equals("File or directory to filter by:")).Type("shared.txt").Confirm()
		commits.Lines(
			Contains("feature three").IsSelected(),
			Contains("feature one"),
		)

		// g i asks first. Cancel keeps the filter.
		commits.NavigateToLine(Contains("feature one"))
		startInteractiveRebase(commits)
		t.ExpectPopup().Menu().
			Title(Equals("Remove the log filter?")).
			Content(Contains("An interactive rebase needs the whole log.").
				Contains("Remove the filter and continue").
				Contains("Cancel")).
			Cancel()
		commits.Lines(
			Contains("feature three"),
			Contains("feature one").IsSelected(),
		)
		t.Views().Information().Content(Contains("Filtering by 'shared.txt'"))

		// Removing the filter keeps the cursor on feature one, and then g i opens its menu. The
		// count is the commits above feature one: feature two and feature three.
		startInteractiveRebase(commits)
		t.ExpectPopup().Menu().
			Title(Equals("Remove the log filter?")).
			Content(Contains("Remove the filter and continue"))
		t.Views().Menu().Press(config.Keybinding{"r"})
		t.ExpectPopup().Menu().
			Title(Equals("Start interactive rebase")).
			Lines(
				Contains("All commits of the branch (3 commits to rebase)"),
				Contains("From the selected commit (2 commits to rebase)"),
				Contains("Cancel"),
			).
			Cancel()
		t.Views().Commits().Lines(
			Contains("feature three"),
			Contains("feature two"),
			Contains("feature one").IsSelected(),
			Contains("base"),
		)
		t.Views().Information().Content(DoesNotContain("Filtering by 'shared.txt'"))

		// With a range of two commits, removing the filter runs nothing: the range is not
		// carried over, and the menu says to select it again.
		commits.Focus().Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"p"})
		t.ExpectPopup().Prompt().Title(Equals("File or directory to filter by:")).Type("shared.txt").Confirm()
		commits.Lines(
			Contains("feature three").IsSelected(),
			Contains("feature one"),
		)
		commits.Press(keys.Universal.RangeSelectDown)
		startInteractiveRebase(commits)
		t.ExpectPopup().Menu().
			Title(Equals("Remove the log filter?")).
			Content(Contains("An interactive rebase needs the whole log. You will have to select the range again.").
				Contains("Remove the filter").
				DoesNotContain("Remove the filter and continue")).
			Confirm()
		t.Views().Commits().Lines(
			Contains("feature three"),
			Contains("feature two"),
			Contains("feature one").IsSelected(),
			Contains("base"),
		)
		t.Views().Menu().IsInvisible()
		t.Views().Information().Content(DoesNotContain("Filtering by 'shared.txt'"))
	},
})

package gui

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: a command that needs the whole log (g i and g b, and move up and move down) is guarded
// while a log filter is on. The guard asks to remove the filter and continue. The filter is
// removed, the cursor is put back on its commit, and then the command runs, once the unfiltered
// log has landed. Cancel keeps the filter.
//
// A range of commits is not carried over: the rows between its ends can differ in the whole log.
// Then the menu says to select the range again, and nothing runs after the removal. A cursor on
// a collapsed row of the simplified graph is a range in this sense. An explicit selection with
// Space is not a range, and continues normally.

// askRemoveFilterAndRun is the guard's question. run is the guarded handler.
func (gui *Gui) askRemoveFilterAndRun(run func() error) error {
	commits := gui.State.Contexts.LocalCommits
	hash := commits.GetSelectedCommitHash()
	if hash == "" {
		return run()
	}

	start, end := commits.GetSelectionRange()
	ranged := start != end

	prompt := gui.c.Tr.FilteredLogNeedsWholeLog
	label := gui.c.Tr.FilteredLogRemoveAndContinue
	if ranged {
		prompt += " " + gui.c.Tr.FilteredLogSelectRangeAgain
		label = gui.c.Tr.FilteredLogRemove
	}

	checkRepository := gui.filterGuardRepositoryCheck()
	return gui.c.Menu(types.CreateMenuOptions{
		Title:  gui.c.Tr.MustExitFilterModeTitle,
		Prompt: prompt,
		Items: []*types.MenuItem{
			{
				CommandID: "filter.remove-and-continue",
				Verb:      "remove-filter",
				Label:     label,
				Keys:      []gocui.Key{gocui.NewKeyRune('r')},
				OnPress: func() error {
					if err := checkRepository(); err != nil {
						return err
					}
					// The list has landed on the UI thread when this runs. The command runs only if
					// the cursor is on the commit it had; if the list could not place it there, the
					// command is not run.
					return gui.helpers.Mode.ClearFilteringThen(func() {
						if ranged || commits.GetSelectedCommitHash() != hash {
							return
						}
						// In the whole log the commit can be the newest of a collapsed row,
						// which the command must not take for one commit.
						if !commits.HasCommitSet() && commits.CursorOnCollapsedRow() {
							return
						}
						if err := checkRepository(); err != nil {
							gui.c.ErrorToast(err.Error())
							return
						}
						if err := run(); err != nil {
							gui.c.ErrorToast(err.Error())
						}
					})
				},
			},
		},
	})
}

// filterGuardRepositoryCheck returns a check that the repository is still the one the question
// was asked in, as the other fork flows check.
func (gui *Gui) filterGuardRepositoryCheck() func() error {
	git := gui.c.Git()
	generation := gui.c.State().GetRepoGeneration()
	return func() error {
		if gui.c.Git() != git || gui.c.State().GetRepoGeneration() != generation {
			return errors.New(gui.c.Tr.BranchSyncRepositoryChanged)
		}
		return nil
	}
}

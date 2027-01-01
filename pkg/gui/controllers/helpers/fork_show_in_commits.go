package helpers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// Fork: w v and # in Commits show a commit in Commits (see controllers/fork_show_in_commits.go
// for the entry point and the reachability check). This file is the Commits side. Commits
// may not hold the commit yet, for three reasons, and each is handled in turn:
//   - it shows only the current branch, which does not reach the commit, but the all-branch
//     log does: a menu asks whether to show all branches (the whole graph, as the log menu's
//     toggle turns it on);
//   - a log filter hides the commit: a menu asks whether to remove the filter;
//   - a limited list stops at its first commits: it is loaded further without asking.
// A commit that no branch, tag or HEAD reaches is not offered here: the controller asks
// whether to create a branch at it (AskCreateBranchForCommit), through n b's flow, and then
// shows the commit again. Its refusal, CommitNotInCommitsLogError, is the fallback below.
// Nothing changes unless the user chooses the change in a menu, and Cancel changes nothing.
// The commit is selected once the reloaded list is in place. The screen mode and focus land
// with that list, as ModeHelper's filter changes do. Each menu refuses its change when the
// repository is no longer the one the flow started in.

// CommitReach says which logs can contain a commit, as a worker found it.
type CommitReach struct {
	// CurrentLog is whether the unfiltered log, as Commits shows it, can contain the commit.
	CurrentLog bool
	// AllBranches is whether the all-branch log can contain the commit. It is checked only
	// when Commits shows the current branch and CurrentLog is false.
	AllBranches bool
}

// CommitNotInCommitsLogError is the refusal when the unfiltered Commits log cannot show
// the commit hash.
func CommitNotInCommitsLogError(tr *i18n.TranslationSet, hash string) error {
	return fmt.Errorf(tr.CommitNotInCommitsLog, utils.ShortHash(hash))
}

// ShowCommitInCommits makes hash the only selected commit of Commits and focuses it. The
// caller has checked reach, and checkRepository reports a repository change since the flow
// started. When the list lacks the commit, the questions above are asked, and the list is
// reloaded as each answer requires.
func (self *ModeHelper) ShowCommitInCommits(hash string, reach CommitReach, checkRepository func() error) error {
	return self.showCommitInCommitsStep(hash, reach, checkRepository)
}

func (self *ModeHelper) showCommitInCommitsStep(hash string, reach CommitReach, checkRepository func() error) error {
	commits := self.c.Contexts().LocalCommits
	if lo.ContainsBy(commits.GetItems(), func(commit *models.Commit) bool { return commit.Hash() == hash }) {
		self.focusCommitInCommits(hash)
		return nil
	}
	if !commits.GetShowWholeGitGraph() && !reach.CurrentLog && reach.AllBranches {
		return self.askShowAllBranchesForCommit(hash, reach, checkRepository)
	}
	if commits.GetLimitCommits() {
		commits.SetLimitCommits(false)
		return self.reloadCommits(self.c.Tr.LoadingCommitsStatus, func() error {
			return self.showCommitInCommitsStep(hash, reach, checkRepository)
		})
	}
	if self.c.Modes().Filtering.Active() {
		return self.askClearFilterForCommit(hash, reach, checkRepository)
	}
	return CommitNotInCommitsLogError(self.c.Tr, hash)
}

// AskCreateBranchForCommit asks whether to create a branch at hash, a commit that no branch,
// tag or HEAD reaches. The change, create, is the first item, selected by default; Cancel
// changes nothing. create runs on the UI thread when the user chooses it.
func (self *ModeHelper) AskCreateBranchForCommit(hash string, create func() error) error {
	return showInCommitsMenu(self.c,
		fmt.Sprintf(self.c.Tr.ShowInCommitsCreateBranchPrompt, promptmark.Hash(utils.ShortHash(hash))),
		"show-in-commits.create-branch", fmt.Sprintf(self.c.Tr.ShowInCommitsCreateBranch, utils.ShortHash(hash)), create)
}

// askShowAllBranchesForCommit asks whether to show all branches, which reach the commit
// while the current branch does not. Choosing it does what the log menu's whole-graph
// toggle does when it is turned on, then continues the step, so that a filter that still
// hides the commit is asked about next.
func (self *ModeHelper) askShowAllBranchesForCommit(hash string, reach CommitReach, checkRepository func() error) error {
	commits := self.c.Contexts().LocalCommits
	prompt := self.c.Tr.ShowInCommitsAllBranchesPrompt
	if headDetached(self.c.Model().Branches) {
		prompt = self.c.Tr.ShowInCommitsAllBranchesDetachedPrompt
	}
	return showInCommitsMenu(self.c,
		fmt.Sprintf(prompt, promptmark.Hash(utils.ShortHash(hash))),
		"show-in-commits.show-all-branches", fmt.Sprintf(self.c.Tr.ShowInCommitsAllBranches, utils.ShortHash(hash)),
		func() error {
			if err := checkRepository(); err != nil {
				return err
			}
			commits.SetShowWholeGitGraph(true)
			commits.SetLimitCommits(false)
			return self.reloadCommits(self.c.Tr.LoadingCommitsStatus, func() error {
				return self.showCommitInCommitsStep(hash, reach, checkRepository)
			})
		})
}

// askClearFilterForCommit asks whether to remove the log filter that hides the commit. The
// filter is removed without selecting the commit that was selected before the filter: the
// commit to show is the one selected. Then the step continues.
func (self *ModeHelper) askClearFilterForCommit(hash string, reach CommitReach, checkRepository func() error) error {
	return showInCommitsMenu(self.c,
		fmt.Sprintf(self.c.Tr.ShowInCommitsFilterPrompt, promptmark.Hash(utils.ShortHash(hash)), self.filterDescription(true)),
		"show-in-commits.remove-filter", fmt.Sprintf(self.c.Tr.ShowInCommitsRemoveFilter, utils.ShortHash(hash)),
		func() error {
			if err := checkRepository(); err != nil {
				return err
			}
			self.endRunsBeforeFilterChange()
			self.c.Modes().Filtering.Reset()
			return self.reloadCommits(self.c.Tr.RemovingFilterStatus, func() error {
				return self.showCommitInCommitsStep(hash, reach, checkRepository)
			})
		})
}

// endRunsBeforeFilterChange ends a run in progress in the lists that a log filter
// reloads, while they still show the run's commits, which join the set. A filter can hide
// the run's ends, and the indices of the run would then mean other commits.
func (self *ModeHelper) endRunsBeforeFilterChange() {
	contexts := self.c.Contexts()
	contexts.LocalCommits.CancelRangeSelect()
	contexts.SubCommits.CancelRangeSelect()
	contexts.ReflogCommits.CancelRangeSelect()
}

// headDetached reports whether HEAD is detached, so that Commits shows HEAD's commits and not
// those of a branch.
func headDetached(branches []*models.Branch) bool {
	return lo.ContainsBy(branches, func(branch *models.Branch) bool { return branch.Head && branch.DetachedHead })
}

// showInCommitsMenu asks a question about a change that showing a commit needs. The change
// is the first item, selected by default; Cancel follows it and changes nothing.
func showInCommitsMenu(c *HelperCommon, prompt string, commandID string, label string, change func() error) error {
	return c.Menu(types.CreateMenuOptions{
		Title:      c.Tr.ShowInCommits,
		Prompt:     prompt,
		HideCancel: true,
		Items: []*types.MenuItem{
			{CommandID: commandID, Verb: "show", Label: label, OnPress: change},
			{CommandID: "show-in-commits.cancel", Verb: "cancel", Label: c.Tr.Cancel, OnPress: func() error { return nil }},
		},
	})
}

// reloadCommits reloads the lists that depend on the log, on a worker with a waiting
// status. Its Then runs on the UI thread once the lists are in place, and calls then.
func (self *ModeHelper) reloadCommits(message string, then func() error) error {
	return self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: message}, func(gocui.Task) error {
		self.c.RefreshFromWorker(types.RefreshOptions{
			Scope:          ScopesToRefreshWhenFilteringModeChanges(),
			BatchUIUpdates: true,
			Then:           then,
		})
		return nil
	})
}

// selectCommitAfterClearingFilter ends a filter clear. It selects cursorHash, the commit
// that was selected in filtering mode, or else preFilterHash, the commit selected before
// filtering, in the reloaded list, and then calls land, which applies the screen mode and
// focus. The filter is already cleared, so the list is the unfiltered log. When the list
// is limited and holds neither commit, but the unfiltered log can contain one of them,
// the limit is lifted and the list reloaded first, and the selection is tried again; the
// explicit selection is not touched. Otherwise nothing is selected, as before.
//
// onRow says that the cursor was on a collapsed row, which then stays collapsed; a
// cursor on a commit goes to the commit itself. preFilterHash only puts the cursor back
// where it was: a commit that had its own row then has it still, so no row is expanded.
func (self *ModeHelper) selectCommitAfterClearingFilter(cursorHash string, preFilterHash string, onRow bool, land func()) {
	commits := self.c.Contexts().LocalCommits
	candidates := lo.Filter([]string{cursorHash, preFilterHash}, func(hash string, _ int) bool { return hash != "" })
	for _, hash := range candidates {
		selectCursor := commits.RestoreCursorByHash
		if hash == cursorHash && !onRow {
			selectCursor = commits.SelectCommitByHash
		}
		if selectCursor(hash) {
			land()
			return
		}
	}
	if !commits.GetLimitCommits() || len(candidates) == 0 {
		land()
		return
	}

	wholeGraph := commits.GetShowWholeGitGraph()
	_ = self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: self.c.Tr.FindingCommitStatus}, func(gocui.Task) error {
		loadable, err := self.firstCommitInCommitsLog(candidates, wholeGraph)
		self.c.OnUIThread(func() error {
			if err != nil || loadable == "" {
				land()
				return err
			}
			commits.SetLimitCommits(false)
			return self.reloadCommits(self.c.Tr.LoadingCommitsStatus, func() error {
				self.selectCommitAfterClearingFilter(cursorHash, preFilterHash, onRow, land)
				return nil
			})
		})
		return nil
	})
}

// firstCommitInCommitsLog returns the first of hashes that the unfiltered Commits log can
// contain, or "" when there is none. It runs git, so it is called on a worker.
func (self *ModeHelper) firstCommitInCommitsLog(hashes []string, wholeGraph bool) (string, error) {
	for _, hash := range hashes {
		inLog, err := self.c.Git().Commit.IsCommitInCommitsLog(hash, wholeGraph)
		if err != nil {
			return "", err
		}
		if inLog {
			return hash, nil
		}
	}
	return "", nil
}

// focusCommitInCommits moves the cursor to hash and focuses Commits. The explicit set is
// kept, as Escape keeps it: the set may hold commits that this does not show. A run in
// progress ends with the move, as a cursor move ends it; its commits join the set.
func (self *ModeHelper) focusCommitInCommits(hash string) {
	commits := self.c.Contexts().LocalCommits
	commits.SelectCommitByHash(hash)
	self.c.Context().Push(commits, types.OnFocusOpts{})
	self.enlargeSideAreaForCommits()
	self.c.PostRefreshUpdate(commits)
}

// enlargeSideAreaForCommits makes the side area half screen when Commits is shown from a
// normal screen or from enlarged main views. A side area that is already half or full
// is left as the user chose it.
func (self *ModeHelper) enlargeSideAreaForCommits() {
	repoState := self.c.State().GetRepoState()
	if repoState.GetScreenMode() != types.SCREEN_NORMAL && repoState.GetScreenModeArea() == types.SCREEN_AREA_SIDE {
		return
	}
	repoState.SetScreenModeInArea(types.SCREEN_HALF, types.SCREEN_AREA_SIDE)
	for _, context := range self.c.Context().AllList() {
		if context.NeedsRerenderOnWidthChange() == types.NEEDS_RERENDER_ON_WIDTH_CHANGE_WHEN_SCREEN_MODE_CHANGES {
			context.HandleRender()
		}
	}
}

// FindCommitReach checks which logs can contain the commit. It runs git, so it is called on
// a worker. The all-branch log is checked only when Commits shows the current branch and
// that log does not reach the commit: otherwise it cannot change the answer.
func FindCommitReach(git *commands.GitCommand, hash string, wholeGraph bool) (CommitReach, error) {
	current, err := git.Commit.IsCommitInCommitsLog(hash, wholeGraph)
	if err != nil || current || wholeGraph {
		return CommitReach{CurrentLog: current}, err
	}
	allBranches, err := git.Commit.IsCommitInCommitsLog(hash, true)
	return CommitReach{AllBranches: allBranches}, err
}

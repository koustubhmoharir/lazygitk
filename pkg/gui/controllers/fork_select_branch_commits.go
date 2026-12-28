package controllers

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: t l s (commit.select-current-branch-history) selects the commits of the branch that
// the pane shows. Upstream selected the rows down to the first merged row, which is wrong
// when the list holds other branches, and the Commits list shows every branch by default. The
// commits are read from Git (see git_commands.CommitsOfBranchFrom):
//   - Commits selects the checked-out branch's own commits.
//   - Sub-commits selects the own commits of the ref the pane shows.
//   - Reflog has no branch, so the command is disabled there. So it is in the list of a
//     collapsed row's commits, which is only a part of a branch.
//
// Commits that are consecutive rows of the list are selected as a range, with the cursor on
// the newest. Otherwise they become the explicit set, which also holds commits that the
// list does not show (see fork_commit_multi_select.go).
//
// The disabled reason runs no Git command; the branch is read when the command runs.

func (self *BasicCommitsController) canSelectCommitsOfCurrentBranch() *types.DisabledReason {
	if _, isReflog := self.context.(*context.ReflogCommitsContext); isReflog {
		return &types.DisabledReason{Text: self.c.Tr.SelectBranchCommitsNotInReflog}
	}
	if sub, isSubCommits := self.context.(*context.SubCommitsContext); isSubCommits && sub.GetOldestCommit() != "" {
		return &types.DisabledReason{Text: self.c.Tr.SelectBranchCommitsNotInRow}
	}
	return nil
}

func (self *BasicCommitsController) selectCommitsOfCurrentBranch() error {
	hashes, err := self.ownCommitHashes()
	if err != nil {
		return err
	}
	if len(hashes) == 0 {
		return nil
	}

	commits := self.context.GetCommits()
	rowOf := make(map[string]int, len(commits))
	for i, commit := range commits {
		if !commit.IsTODO() {
			rowOf[commit.Hash()] = i
		}
	}
	rows := make([]int, 0, len(hashes))
	for _, hash := range hashes {
		row, shown := rowOf[hash]
		if !shown {
			break
		}
		rows = append(rows, row)
	}
	if len(rows) == len(hashes) && areConsecutive(rows) {
		_, _, mode := self.context.GetSelectionRangeAndMode()
		if mode != traits.RangeSelectModeSticky {
			// If we are in sticky range mode already, keep that; otherwise, open a non-sticky range
			mode = traits.RangeSelectModeNonSticky
		}
		// The cursor is on the newest commit, and the range is anchored at the oldest one.
		self.context.SetSelectionRangeAndMode(rows[0], rows[len(rows)-1], mode)
	} else {
		holder, ok := self.context.(context.CommitSetHolder)
		if !ok {
			return nil
		}
		holder.SelectCommitHashes(hashes)
	}
	self.context.HandleFocus(types.OnFocusOpts{})
	return nil
}

// ownCommitHashes returns the commits of the branch that the pane shows, newest first, as
// Git has them. It is an error when the branch has none of its own.
func (self *BasicCommitsController) ownCommitHashes() ([]string, error) {
	var hashes []string
	var err error
	if sub, isSubCommits := self.context.(*context.SubCommitsContext); isSubCommits {
		ref := sub.GetRef()
		if ref == nil {
			return nil, errors.New(self.c.Tr.NoCommitsThisBranch)
		}
		hashes, _, err = self.c.Git().Rebase.CommitsOfBranchFrom(ref.FullRefName(), self.c.Model().MainBranches)
	} else {
		hashes, _, err = self.c.Git().Rebase.CurrentBranchCommits(self.c.Model().MainBranches)
	}
	if errors.Is(err, git_commands.ErrNoOwnCommits) {
		return nil, errors.New(self.c.Tr.NoCommitsThisBranch)
	}
	return hashes, err
}

// areConsecutive reports whether rows are one row after another, in order.
func areConsecutive(rows []int) bool {
	for i := 1; i < len(rows); i++ {
		if rows[i] != rows[i-1]+1 {
			return false
		}
	}
	return true
}

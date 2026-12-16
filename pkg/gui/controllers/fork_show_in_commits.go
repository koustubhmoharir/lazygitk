package controllers

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// Fork: w v shows the selected branch's, tag's, remote branch's or commit's commit in
// Commits (see helpers/fork_show_in_commits.go for what Commits does and which questions
// it asks). The commit is read when the key is pressed: a local branch's tip, a remote
// branch's or tag's tip resolved now, or the commit of a reflog entry or sub-commit. A
// commit that the loaded list holds is shown at once. Otherwise whether the current log,
// or else the all-branch log, can contain the commit is checked on a worker first. When
// neither can, a menu offers to create a branch at the commit (createBranchAndShowCommit,
// which runs n b's flow and then shows the commit again, once, without offering again).
// Cancel changes nothing. The integration points are the GetKeybindings of
// BranchesController, RemoteBranchesController, TagsController, ReflogCommitsController
// and SubCommitsController.

const showInCommitsCommandID = "commits.show-selected"

// showInCommitsBinding is w v. handler reads the item when it runs, and disabled
// refuses a multi-selection.
func showInCommitsBinding(c *ControllerCommon, handler func() error, disabled func() *types.DisabledReason) *types.Binding {
	return &types.Binding{
		CommandID:         showInCommitsCommandID,
		Verb:              "show",
		Description:       c.Tr.ShowInCommits,
		Handler:           handler,
		GetDisabledReason: disabled,
	}
}

func (self *BranchesController) showInCommitsBinding() *types.Binding {
	return showInCommitsBinding(self.c,
		self.withItem(func(branch *models.Branch) error {
			// A detached HEAD entry has no CommitHash (branch_loader.go), so its
			// commit is HEAD, resolved when the key is pressed.
			if branch.DetachedHead {
				return showRefInCommits(self.c, "HEAD")
			}
			return showCommitInCommits(self.c, branch.CommitHash)
		}),
		self.require(self.singleItemSelected()))
}

func (self *RemoteBranchesController) showInCommitsBinding() *types.Binding {
	return showInCommitsBinding(self.c,
		self.withItem(func(branch *models.RemoteBranch) error {
			return showRefInCommits(self.c, branch.FullRefName())
		}),
		self.require(self.singleItemSelected()))
}

func (self *TagsController) showInCommitsBinding() *types.Binding {
	return showInCommitsBinding(self.c,
		self.withItem(func(tag *models.Tag) error {
			return showRefInCommits(self.c, tag.FullRefName())
		}),
		self.require(self.singleItemSelected()))
}

func (self *ReflogCommitsController) showInCommitsBinding() *types.Binding {
	return showInCommitsBinding(self.c,
		self.withItem(func(commit *models.Commit) error {
			return showCommitInCommits(self.c, commit.Hash())
		}),
		self.require(self.singleItemSelected()))
}

func (self *SubCommitsController) showInCommitsBinding() *types.Binding {
	return showInCommitsBinding(self.c,
		self.withItem(func(commit *models.Commit) error {
			return showCommitInCommits(self.c, commit.Hash())
		}),
		self.require(self.singleItemSelected()))
}

// showRefInCommits is showCommitInCommits for a full ref name. The tip is resolved when
// the key is pressed, as applyRefScopeAtTip does.
func showRefInCommits(c *ControllerCommon, fullRefName string) error {
	hash, err := c.Git().Commit.ResolveRefCommitHash(fullRefName)
	if err != nil {
		return err
	}
	return showCommitInCommits(c, hash)
}

// showCommitInCommits shows the commit in Commits. A commit that the loaded list holds is
// shown at once. Otherwise the logs are checked on a worker, and the commit is shown on the
// UI thread, or offered a branch there when neither log can contain it. The helper asks the
// questions that showing it needs (see helpers/fork_show_in_commits.go). The repository is
// captured here, and each question refuses when the repository has changed since.
// wholeGraph is read now, as the unfiltered log's refresh reads it.
func showCommitInCommits(c *ControllerCommon, hash string) error {
	return showCommitInCommitsOffering(c, hash, true)
}

// showCommitInCommitsOffering is showCommitInCommits. With offerBranch false, a commit that
// neither log can contain is refused with CommitNotInCommitsLogError rather than offered a
// branch. The continuation of the branch flow uses that, so that showing the commit after
// creating a branch cannot offer to create one again.
func showCommitInCommitsOffering(c *ControllerCommon, hash string, offerBranch bool) error {
	git := c.Git()
	checkRepository := func() error {
		if c.Git() != git {
			return errors.New(c.Tr.ShowInCommitsRepositoryChanged)
		}
		return nil
	}
	commits := c.Contexts().LocalCommits
	if lo.ContainsBy(commits.GetItems(), func(commit *models.Commit) bool { return commit.Hash() == hash }) {
		return c.Helpers().Mode.ShowCommitInCommits(hash, helpers.CommitReach{CurrentLog: true}, checkRepository)
	}
	wholeGraph := commits.GetShowWholeGitGraph()
	return c.WithWaitingStatus(c.Tr.FindingCommitStatus, func(gocui.Task) error {
		reach, err := findCommitReach(git, hash, wholeGraph)
		if err != nil {
			return err
		}
		c.OnUIThread(func() error {
			if !reach.CurrentLog && !reach.AllBranches {
				if !offerBranch {
					return helpers.CommitNotInCommitsLogError(c.Tr, hash)
				}
				return c.Helpers().Mode.AskCreateBranchForCommit(hash, func() error {
					if err := checkRepository(); err != nil {
						return err
					}
					return createBranchAndShowCommit(c, git, hash)
				})
			}
			return c.Helpers().Mode.ShowCommitInCommits(hash, reach, checkRepository)
		})
		return nil
	})
}

// createBranchAndShowCommit starts n b's name prompt for hash, a commit that no log reaches,
// with the repository captured by the show flow. Once a branch is written there, the commit
// is shown again through showCommitInCommitsOffering with offerBranch false, so the check
// runs from scratch and the commit lands, or the all-branch question follows. An error from
// that is shown as the UI thread's errors are. The continuation is skipped when the branch
// is not written (Escape, Cancel, a refusal) and when the repository changed.
func createBranchAndShowCommit(c *ControllerCommon, git *commands.GitCommand, hash string) error {
	flow := &branchPlacementFlow{
		c:   c,
		git: git,
		oid: hash,
		afterApply: func() error {
			return showCommitInCommitsOffering(c, hash, false)
		},
	}
	return flow.promptName()
}

// findCommitReach checks which logs can contain the commit. It runs git, so it is called on
// a worker. The all-branch log is checked only when Commits shows the current branch and
// that log does not reach the commit: otherwise it cannot change the answer.
func findCommitReach(git *commands.GitCommand, hash string, wholeGraph bool) (helpers.CommitReach, error) {
	current, err := git.Commit.IsCommitInCommitsLog(hash, wholeGraph)
	if err != nil || current || wholeGraph {
		return helpers.CommitReach{CurrentLog: current}, err
	}
	allBranches, err := git.Commit.IsCommitInCommitsLog(hash, true)
	return helpers.CommitReach{AllBranches: allBranches}, err
}

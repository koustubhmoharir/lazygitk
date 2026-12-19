package controllers

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// Fork: commit.find-fixup-target finds the commit that the changes belong to, and shows it in
// Commits the way w v shows one (see fork_show_in_commits.go). It only finds: nothing is staged
// or changed. The helper finds the commit (helpers.FixupHelper.FindBaseCommit); this shows it.
func findBaseCommitForFixup(c *ControllerCommon) error {
	hash, warnAboutAddedLines, err := c.Helpers().FixupHelper.FindBaseCommit()
	if err != nil {
		return err
	}

	return c.ConfirmIf(warnAboutAddedLines, types.ConfirmOpts{
		Title:  c.Tr.FindBaseCommitForFixup,
		Prompt: c.Tr.HunksWithOnlyAddedLinesWarning,
		HandleConfirm: func() error {
			return showFoundCommitInCommits(c, hash)
		},
	})
}

// showFoundCommitInCommits shows the commit the finder found, as showCommitInCommits does for
// w v: a commit the list holds is shown at once; otherwise the logs are checked, and the mode
// helper asks about what hides the commit (the all-branch log, or a filter). The finder's
// commit is in HEAD's history, so a commit that neither log holds is refused.
func showFoundCommitInCommits(c *ControllerCommon, hash string) error {
	git := c.Git()
	checkRepository := func() error {
		if c.Git() != git {
			return errors.New(c.Tr.ShowInCommitsRepositoryChanged)
		}
		return nil
	}

	commits := c.Contexts().LocalCommits
	reach := helpers.CommitReach{CurrentLog: true}
	if !lo.ContainsBy(commits.GetItems(), func(commit *models.Commit) bool { return commit.Hash() == hash }) {
		var err error
		reach, err = helpers.FindCommitReach(git, hash, commits.GetShowWholeGitGraph())
		if err != nil {
			return err
		}
	}
	if !reach.CurrentLog && !reach.AllBranches {
		return helpers.CommitNotInCommitsLogError(c.Tr, hash)
	}
	return c.Helpers().Mode.ShowCommitInCommits(hash, reach, checkRepository)
}

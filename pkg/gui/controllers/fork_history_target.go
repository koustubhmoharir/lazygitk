package controllers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// Fork: a command that rewrites history captures its targets when it starts: the repository,
// its generation, and the targets that Git resolves from the IDs of the selected commits (see
// git_commands.ResolveHistoryTargets). The writes act only on the captured targets. verify reads
// HEAD again and refuses when the repository, HEAD's ref or HEAD's ID changed since the capture.
// Upstream read the Commits rows when the command ran, so a row that no longer matched Git
// rewrote a different commit. Callers pass the IDs of the selected commits, never the rows.
type historyTarget struct {
	c          *ControllerCommon
	git        *commands.GitCommand
	generation int
	targets    git_commands.HistoryTargets
}

// captureHistoryTarget resolves the commits with the given IDs from Git. A refusal, such as a
// commit that is not in the checked-out branch's history, is returned in the GUI's own text.
func captureHistoryTarget(c *ControllerCommon, oids ...string) (*historyTarget, error) {
	targets, err := c.Git().Rebase.ResolveHistoryTargets(oids)
	if err != nil {
		return nil, translateHistoryTargetError(c, err)
	}
	return &historyTarget{
		c:          c,
		git:        c.Git(),
		generation: c.State().GetRepoGeneration(),
		targets:    targets,
	}, nil
}

func translateHistoryTargetError(c *ControllerCommon, err error) error {
	var notInHead *git_commands.CommitsNotInHeadError
	if !errors.As(err, &notInHead) {
		return err
	}
	return commitsNotInHeadError(c.Tr, notInHead.OIDs)
}

// commitsNotInHeadError says that the selected commits are not in the checked-out branch's
// history, so the command can't change them. It names them by their short IDs.
func commitsNotInHeadError(tr *i18n.TranslationSet, oids []string) error {
	shortOIDs := lo.Map(oids, func(oid string, _ int) string { return utils.ShortHash(oid) })
	text := tr.CommitsNotInHeadMany
	if len(oids) == 1 {
		text = tr.CommitsNotInHeadOne
	}
	return fmt.Errorf(text, strings.Join(shortOIDs, ", "))
}

// verify reports an error unless the repository, HEAD's ref and HEAD's ID are still the captured
// ones. It writes nothing.
func (target *historyTarget) verify() error {
	c := target.c
	if c.Git() != target.git || c.State().GetRepoGeneration() != target.generation {
		return errors.New(c.Tr.HistoryRepositoryChanged)
	}
	ref, oid, err := target.git.Branch.CurrentHead()
	if err != nil {
		return err
	}
	if ref != target.targets.HeadRef || oid != target.targets.HeadOID {
		return errors.New(c.Tr.HistoryTargetChanged)
	}
	return nil
}

// refuse returns a failed verification. Nothing was written, and the panes refresh to the
// actual state.
func (target *historyTarget) refuse(err error) error {
	target.c.Refresh(types.RefreshOptions{})
	return err
}

// historyCommitLabel names a commit in a question: its short ID and its subject.
func historyCommitLabel(c *ControllerCommon, oid string) (string, error) {
	subject, err := c.Git().Commit.GetCommitSubject(oid)
	if err != nil {
		return "", err
	}
	return presentation.CommitLabel(oid, subject), nil
}

// commitHashes returns the IDs of the commits, the form in which a command captures them.
func commitHashes(commits []*models.Commit) []string {
	return lo.Map(commits, func(commit *models.Commit, _ int) string { return commit.Hash() })
}

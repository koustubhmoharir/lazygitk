package controllers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
	"github.com/stefanhaller/git-todo-parser/todo"
)

// Fork: a in Files amends HEAD. What Git refuses is said before anything is asked, and the
// question names the commit and says when it is already published. During a conflict of a
// rebase or revert, a asks how to proceed, because amending there squashes the resolution into
// the previous commit. Upstream asked the same question twice when nothing was staged, and
// amended whatever HEAD was when the question was answered.

// amendTarget is HEAD when the amend starts. Like a history target (see fork_history_target.go)
// it is read from Git, and verify reads HEAD again before the amend writes.
type amendTarget struct {
	c          *ControllerCommon
	ref        string
	oid        string
	subject    string
	generation int
}

func captureAmendTarget(c *ControllerCommon) (*amendTarget, error) {
	ref, oid, err := c.Git().Branch.CurrentHead()
	if err != nil {
		return nil, err
	}
	if oid == "" {
		return nil, errors.New(c.Tr.NoCommitToAmend)
	}
	subject, err := c.Git().Commit.GetCommitSubject(oid)
	if err != nil {
		return nil, err
	}
	return &amendTarget{c: c, ref: ref, oid: oid, subject: subject, generation: c.State().GetRepoGeneration()}, nil
}

// verify refuses unless HEAD is still the commit that was captured. Nothing is written, and
// the panes refresh to the actual state.
func (target *amendTarget) verify() error {
	c := target.c
	if c.State().GetRepoGeneration() != target.generation {
		c.Refresh(types.RefreshOptions{})
		return errors.New(c.Tr.HistoryRepositoryChanged)
	}
	ref, oid, err := c.Git().Branch.CurrentHead()
	if err != nil {
		return err
	}
	if ref != target.ref || oid != target.oid {
		c.Refresh(types.RefreshOptions{})
		return errors.New(c.Tr.AmendHeadMoved)
	}
	return nil
}

// amendRefusal returns why HEAD can't be amended in the given state, or nil. Git refuses to
// amend during a merge, during a cherry-pick that is stopped on its pick, and while files
// have conflicts.
func amendRefusal(tr *i18n.TranslationSet, state models.WorkingTreeState, hasUnmerged bool) *types.DisabledReason {
	if state.Merging {
		return &types.DisabledReason{Text: fmt.Sprintf(tr.AmendNotDuringOperation, "merge", "merge")}
	}
	if state.Effective() == models.WORKING_TREE_STATE_CHERRY_PICKING && !state.SequencePaused {
		return &types.DisabledReason{Text: fmt.Sprintf(tr.AmendNotDuringOperation, "cherry-pick", "cherry-pick")}
	}
	if hasUnmerged {
		return &types.DisabledReason{Text: tr.AmendUnmergedFiles}
	}
	return nil
}

// amendDisabledReason is the reason shown for a, from the model.
func (self *FilesController) amendDisabledReason() *types.DisabledReason {
	return amendHeadDisabledReason(self.c)
}

// amendHeadDisabledReason is the reason that amending HEAD is unavailable, from the model.
// Files and Commits share it, so that a says the same in both.
func amendHeadDisabledReason(c *ControllerCommon) *types.DisabledReason {
	if c.Model().HeadCommitHash == "" {
		return &types.DisabledReason{Text: c.Tr.NoCommitToAmend}
	}
	return amendStateDisabledReason(c)
}

// amendStateDisabledReason is the refusal of an amend in the working tree's state, from the
// model. It is the same for any commit that is amended.
func amendStateDisabledReason(c *ControllerCommon) *types.DisabledReason {
	state := c.Model().WorkingTreeStateAtLastCommitRefresh
	hasUnmerged := lo.SomeBy(c.Model().Files, func(file *models.File) bool { return file.HasMergeConflicts })
	return amendRefusal(c.Tr, state, hasUnmerged)
}

// amendHeadPress is the amend of HEAD that Files' a and Commits' a on HEAD both start. It
// checks Git again, because the model can be stale, and asks what a conflict needs first.
func amendHeadPress(c *ControllerCommon) error {
	target, err := captureAmendTarget(c)
	if err != nil {
		return err
	}
	unmerged, err := c.Git().Status.UnmergedPaths()
	if err != nil {
		return err
	}
	if reason := amendRefusal(c.Tr, c.Git().Status.WorkingTreeState(), len(unmerged) > 0); reason != nil {
		return errors.New(reason.Text)
	}
	row, err := conflictedOperationRow(c)
	if err != nil {
		return err
	}
	if row != nil {
		return amendAtConflict(c, target, row)
	}
	return amendHeadQuestion(c, target)
}

// amendPurpose describes the amend for the questions. The note says when HEAD is already on
// the remote branch that the current branch tracks; it is not shown for a detached HEAD, which
// tracks nothing.
func amendHeadPurpose(c *ControllerCommon, target *amendTarget) helpers.CommitPurpose {
	return helpers.CommitPurpose{Amend: &helpers.AmendPurpose{
		Commit: presentation.CommitLabel(target.oid, target.subject),
		Note:   amendHeadNote(c, target.oid),
	}}
}

// amendHeadNote says that HEAD is already on the tracking branch, so an amend needs a
// force push. It is "" when it is not, and for a detached HEAD, which tracks nothing.
// Commits uses it too, for its amend of HEAD.
func amendHeadNote(c *ControllerCommon, oid string) string {
	if tracking := c.Git().Branch.PublishedTrackingBranch(oid); tracking != "" {
		return fmt.Sprintf(c.Tr.AmendPushedNote, promptmark.RemoteBranch(tracking))
	}
	return ""
}

// amendQuestion asks before amending with the staged changes. When nothing is staged, the
// question asked by WithEnsureCommittableFiles is the only one.
func amendHeadQuestion(c *ControllerCommon, target *amendTarget) error {
	purpose := amendHeadPurpose(c, target)
	if !c.Helpers().WorkingTree.AnyStagedFiles() {
		return amendWith(c, target, purpose)
	}

	prompt := fmt.Sprintf(c.Tr.AmendHeadPrompt, purpose.Amend.Commit)
	if purpose.Amend.Note != "" {
		prompt += "\n\n" + purpose.Amend.Note
	}
	return c.ConfirmIf(!c.UserConfig().Gui.SkipAmendWarning,
		types.ConfirmOpts{
			Title:  c.Tr.AmendLastCommitTitle,
			Prompt: prompt,
			HandleConfirm: func() error {
				return amendWith(c, target, purpose)
			},
		},
	)
}

// amendWith amends the captured HEAD with the staged changes, after making sure that there
// are some, and that HEAD has not moved.
func amendWith(c *ControllerCommon, target *amendTarget, purpose helpers.CommitPurpose) error {
	return c.Helpers().WorkingTree.WithEnsureCommittableFiles(purpose, func() error {
		if err := target.verify(); err != nil {
			return err
		}
		return c.Helpers().AmendHelper.AmendHead()
	})
}

// amendConflictKind says what an amend at a conflict squashes, which the menu's prompt describes.
type amendConflictKind int

const (
	// A pick of a rebase, which the amend squashes into the previous commit.
	amendConflictRebase amendConflictKind = iota
	// The first pick of a rebase. Its previous commit is the onto commit, which is HEAD, so the
	// amend changes a commit that is not part of the rebase.
	amendConflictRebaseOnto
	// A squash or fixup of a rebase.
	amendConflictSquash
	// A revert.
	amendConflictRevert
)

// amendConflictKindOf tells the kind of conflict from the conflicted todo row, the onto commit
// of the rebase ("" when there is none) and HEAD.
func amendConflictKindOf(row *models.Commit, onto string, headOID string) amendConflictKind {
	if row.Action == todo.Revert {
		return amendConflictRevert
	}
	if row.Action == todo.Squash || row.Action == todo.Fixup {
		return amendConflictSquash
	}
	if onto != "" && onto == headOID {
		return amendConflictRebaseOnto
	}
	return amendConflictRebase
}

// amendConflictPrompt describes the conflict, and what continuing and amending do. The names
// are given as presentation.CommitLabel names commits; conflictedHash is the short hash of the
// conflicting commit, which is what the message of the text says is lost.
func amendConflictPrompt(tr *i18n.TranslationSet, kind amendConflictKind, conflicted string, conflictedHash string, head string) string {
	var paragraphs []string
	switch kind {
	case amendConflictRevert:
		paragraphs = []string{
			fmt.Sprintf(tr.AmendConflictRevertStopped, conflicted),
			tr.AmendConflictRevertContinue,
			fmt.Sprintf(tr.AmendConflictRevertSquash, head),
		}
	case amendConflictSquash:
		paragraphs = []string{
			fmt.Sprintf(tr.AmendConflictSquashStopped, conflicted, head),
			tr.AmendConflictSquashContinue,
			tr.AmendConflictSquashAmend,
		}
	case amendConflictRebaseOnto:
		paragraphs = []string{
			fmt.Sprintf(tr.AmendConflictRebaseStopped, conflicted),
			tr.AmendConflictRebaseContinue,
			fmt.Sprintf(tr.AmendConflictOntoHead, head, conflictedHash),
		}
	default:
		paragraphs = []string{
			fmt.Sprintf(tr.AmendConflictRebaseStopped, conflicted),
			tr.AmendConflictRebaseContinue,
			fmt.Sprintf(tr.AmendConflictRebaseSquash, head, conflictedHash),
		}
	}
	return strings.Join(paragraphs, "\n\n")
}

// amendAtConflict asks how to proceed when the operation stopped at a conflict. Continue comes
// first, as in c c; amending is the other choice, and Cancel is added by the menu.
func amendAtConflict(c *ControllerCommon, target *amendTarget, row *models.Commit) error {
	onto, err := c.Git().Rebase.RebaseOnto()
	if err != nil {
		return err
	}
	kind := amendConflictKindOf(row, onto, target.oid)
	prompt := amendConflictPrompt(c.Tr, kind,
		presentation.CommitLabel(row.Hash(), row.Name),
		promptmark.Hash(utils.ShortHash(row.Hash())),
		presentation.CommitLabel(target.oid, target.subject))

	// A rebase detaches HEAD, so only a revert can be about to amend a commit that is pushed.
	if tracking := c.Git().Branch.PublishedTrackingBranch(target.oid); tracking != "" {
		prompt += "\n\n" + fmt.Sprintf(c.Tr.AmendPushedNoteNamed, promptmark.Hash(utils.ShortHash(target.oid)), promptmark.RemoteBranch(tracking))
	}

	continueLabel := c.Tr.AmendConflictContinueRebase
	if kind == amendConflictRevert {
		continueLabel = c.Tr.AmendConflictContinueRevert
	}
	return c.Menu(types.CreateMenuOptions{
		Title:  c.Tr.AmendCommitTitle,
		Prompt: prompt,
		Items: []*types.MenuItem{
			{
				Label:     continueLabel,
				CommandID: "operation.continue",
				Verb:      "continue",
				OnPress:   func() error { return forkContinueOperation(c) },
			},
			{
				Label:     c.Tr.AmendConflictAmendPrevious,
				CommandID: "commit.amend-head",
				Verb:      "amend",
				OnPress:   func() error { return amendWith(c, target, amendHeadPurpose(c, target)) },
			},
		},
	})
}

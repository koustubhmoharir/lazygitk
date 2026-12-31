package helpers

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/commands"
)

// Retain both backend identity and UI repository generation. Returning to the
// same backend after visiting another repository must not revive old callbacks.
type capturedActionRepository struct {
	c          *HelperCommon
	git        *commands.GitCommand
	generation int
}

func captureActionRepository(c *HelperCommon) *capturedActionRepository {
	return &capturedActionRepository{c: c, git: c.Git(), generation: c.State().GetRepoGeneration()}
}

func (target *capturedActionRepository) checkRepository() error {
	if target.c.Git() != target.git || target.c.State().GetRepoGeneration() != target.generation {
		return errors.New(target.c.Tr.BranchSyncRepositoryChanged)
	}
	return nil
}

// checkRebaseRepository names a changed repository as the rebase flows do.
func (target *capturedActionRepository) checkRebaseRepository() error {
	return target.checkRepositoryAs(target.c.Tr.SelectedRebaseRepositoryChanged)
}

// checkMergeRepository names a changed repository as the merge flows do.
func (target *capturedActionRepository) checkMergeRepository() error {
	return target.checkRepositoryAs(target.c.Tr.BranchActionMergeRepositoryChanged)
}

func (target *capturedActionRepository) checkRepositoryAs(text string) error {
	if target.c.Git() != target.git || target.c.State().GetRepoGeneration() != target.generation {
		return errors.New(text)
	}
	return nil
}

// checkCheckoutRepository names a changed repository as the checkout flows do.
func (target *capturedActionRepository) checkCheckoutRepository() error {
	return target.checkRepositoryAs(target.c.Tr.NamedCheckoutRepositoryChanged)
}

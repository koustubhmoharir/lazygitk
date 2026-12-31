package helpers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/samber/lo"
)

// CommitPurpose says what the changes are committed as. The questions and
// errors asked when nothing is staged name it, so that an amend says it amends
// a commit rather than that it commits.
type CommitPurpose struct {
	// Amend is set when the changes amend a commit.
	Amend *AmendPurpose
}

// AmendPurpose describes the commit that the changes amend.
type AmendPurpose struct {
	// Commit names the commit, see presentation.CommitLabel.
	Commit string
	// Note is a paragraph for the question, or empty when there is none.
	Note string
}

// commitAction is the verb of the purpose, as used in a sentence about it.
func (purpose CommitPurpose) commitAction() string {
	if purpose.Amend != nil {
		return "amend with"
	}
	return "commit"
}

// nothingStagedQuestion is the question asked when nothing is staged.
func (self *WorkingTreeHelper) nothingStagedQuestion(purpose CommitPurpose) string {
	if purpose.Amend == nil {
		return self.c.Tr.NoFilesStagedPrompt
	}
	question := fmt.Sprintf(self.c.Tr.NothingStagedAmendPrompt, purpose.Amend.Commit)
	if purpose.Amend.Note != "" {
		question += "\n\n" + purpose.Amend.Note
	}
	return question
}

// nothingStagedNestedRepositoryError says why nothing can be staged for the
// purpose, when a nested repository is in the way. It is a refusal, so the
// text is not marked.
func (self *WorkingTreeHelper) nothingStagedNestedRepositoryError(file *models.File, purpose CommitPurpose) error {
	ignoreKey := self.c.UserConfig().Keybinding.Files.IgnoreFile.String()
	text := self.c.Tr.NothingStagedNestedRepository
	if file.IsWorktree {
		text = self.c.Tr.NothingStagedNestedWorktree
	}
	return fmt.Errorf(text, file.Path, purpose.commitAction(), file.Path, ignoreKey)
}

// noChangesError says there is nothing to commit, or to amend with.
func (self *WorkingTreeHelper) noChangesError(purpose CommitPurpose) error {
	if purpose.Amend != nil {
		return errors.New(self.c.Tr.NoChangesToAmend)
	}
	return errors.New(self.c.Tr.NoChangesToCommit)
}

// nestedRepositoryOf returns the first nested repository among the files.
func nestedRepositoryOf(files []*models.File) (*models.File, bool) {
	return lo.Find(files, (*models.File).IsNestedRepository)
}

// commitFailedError says that Git refused the commit, or the amend or reword
// that the caller names, and where its output is.
func (self *GpgHelper) commitFailedError(failedAction string) error {
	key := self.c.CommandKeyLabel("command-log.options-menu", "")
	return errors.New(commitFailedText(self.c.Tr, failedAction, key))
}

// commitFailedText is the text of commitFailedError. The key is left out when
// the command log has none.
func commitFailedText(tr *i18n.TranslationSet, failedAction string, key string) string {
	if key == "" {
		return fmt.Sprintf(tr.GitCommandFailedNoKey, failedAction)
	}
	return fmt.Sprintf(tr.GitCommandFailedWithLog, failedAction, key)
}

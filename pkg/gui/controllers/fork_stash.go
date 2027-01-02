package controllers

import (
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// Fork: the stash menu says what is stashed, and the questions of apply, pop and drop say
// what will happen.

// stashChoice is what a stash stashes: the items of the stash menu and g s s.
type stashChoice int

const (
	// stashTrackedChanges is the changes to tracked files, which g s s stashes.
	stashTrackedChanges stashChoice = iota
	// stashUntrackedChanges is the changes to tracked files and the untracked files.
	stashUntrackedChanges
	// stashStagedChanges is only the staged changes.
	stashStagedChanges
	// stashUnstagedChanges is only the unstaged changes of tracked files.
	stashUnstagedChanges
)

// stashUnavailable returns why the choice has nothing to stash, or nil when it has. Submodule
// changes don't count: a stash can't take them.
func stashUnavailable(tr *i18n.TranslationSet, choice stashChoice, files []*models.File, submodules []*models.SubmoduleConfig) *types.DisabledReason {
	var text string
	switch choice {
	case stashTrackedChanges:
		if helpers.IsWorkingTreeDirtyExceptSubmodules(files, submodules) {
			return nil
		}
		text = tr.StashNoTrackedChanges
	case stashUntrackedChanges:
		if lo.SomeBy(files, func(f *models.File) bool { return !f.IsSubmodule(submodules) }) {
			return nil
		}
		text = tr.StashNothingToStash
	case stashStagedChanges:
		if helpers.AnyStagedFilesExceptSubmodules(files, submodules) {
			return nil
		}
		text = tr.StashNoStagedChanges
	case stashUnstagedChanges:
		if len(helpers.GetUnstagedFilesExceptSubmodules(files, submodules)) > 0 {
			return nil
		}
		text = tr.StashNoUnstagedChanges
	}
	return &types.DisabledReason{Text: text}
}

// stashLabel names a stash entry with its message, shortened, and marked for a question.
func stashLabel(entry *models.StashEntry) string {
	return strings.TrimSpace(promptmark.Branch(entry.RefName()) + " " + presentation.CommitSubject(entry.Name))
}

// stashStagedNote says what happens to the changes that a stash had staged when it is applied
// or popped: they come back unstaged, except new files, which come back staged. It is empty
// when nothing comes back unstaged, and when the changes could not be read.
func stashStagedNote(tr *i18n.TranslationSet, changes []git_commands.StashStagedChange, err error) string {
	if err != nil || len(changes) == 0 {
		return ""
	}
	added := lo.CountBy(changes, func(change git_commands.StashStagedChange) bool { return change.Added })
	switch added {
	case 0:
		return tr.StashStagedBackUnstaged
	case len(changes):
		return ""
	default:
		return tr.StashStagedBackUnstagedNotNew
	}
}

// stashApplyQuestion is the question before a stash is applied.
func stashApplyQuestion(tr *i18n.TranslationSet, entry *models.StashEntry, stagedNote string) string {
	return joinSentences(
		utils.ResolvePlaceholderString(tr.StashApplyPrompt, map[string]string{"stash": stashLabel(entry)}),
		stagedNote,
	)
}

// stashPopQuestion is the question before a stash is popped.
func stashPopQuestion(tr *i18n.TranslationSet, entry *models.StashEntry, stagedNote string) string {
	return joinSentences(
		utils.ResolvePlaceholderString(tr.StashPopPrompt, map[string]string{"stash": stashLabel(entry)}),
		stagedNote,
		tr.StashPopConflicts,
	)
}

// stashDropQuestion returns the title and the question before the given stashes are dropped.
// The entries are listed one per line when there are several.
func stashDropQuestion(tr *i18n.TranslationSet, entries []*models.StashEntry) (string, string) {
	if len(entries) == 1 {
		return tr.StashDrop, utils.ResolvePlaceholderString(tr.StashDropOnePrompt, map[string]string{"stash": stashLabel(entries[0])})
	}
	title := utils.ResolvePlaceholderString(tr.StashDropManyTitle, map[string]string{"count": strconv.Itoa(len(entries))})
	labels := lo.Map(entries, func(entry *models.StashEntry, _ int) string { return stashLabel(entry) })
	return title, tr.StashDropManyPrompt + "\n\n" + strings.Join(labels, "\n")
}

// joinSentences joins the parts of a text that are not empty, with spaces.
func joinSentences(parts ...string) string {
	return strings.Join(lo.Filter(parts, func(part string, _ int) bool { return part != "" }), " ")
}

// confirmStashChange asks before a stash is applied or popped. Unless the stash warning is
// skipped, Git's staged changes of the stash are read on a worker first, so that the question
// can say which of them come back unstaged. question gets the note about them, which is empty
// when they could not be read.
func (self *StashController) confirmStashChange(entry *models.StashEntry, title string, question func(stagedNote string) string, run func() error) error {
	if self.c.UserConfig().Gui.SkipStashWarning {
		return run()
	}
	generation := self.c.State().GetRepoGeneration()
	self.c.OnWorker(func(gocui.Task) error {
		changes, err := self.c.Git().Stash.StagedChangesOf(entry.Hash)
		note := stashStagedNote(self.c.Tr, changes, err)
		self.c.OnUIThread(func() error {
			if generation != self.c.State().GetRepoGeneration() {
				return nil
			}
			self.c.Confirm(types.ConfirmOpts{
				Title:         title,
				Prompt:        question(note),
				HandleConfirm: run,
			})
			return nil
		})
		return nil
	})
	return nil
}

// stashUnavailableReason returns why the files have nothing of the choice to stash, or nil.
func (self *FilesController) stashUnavailableReason(choice stashChoice) *types.DisabledReason {
	return stashUnavailable(self.c.Tr, choice, self.c.Model().Files, self.c.Model().Submodules)
}

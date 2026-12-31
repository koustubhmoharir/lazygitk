package controllers

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// Fork: the discard menu says how many files go back to the last commit and how many are deleted.

// discardDeletesFile reports whether discarding all changes deletes the file, as
// WorkingTreeCommands.DiscardAllDirChanges does with files that HEAD doesn't have. The conflicts
// "added by both" and "added by us" (AA, AU) have their file in HEAD. For "deleted by us" (DU) HEAD
// has no file, but the conflict left theirs on disk.
func discardDeletesFile(file *models.File) bool {
	switch file.ShortStatus {
	case "AA", "AU", "DD":
		return false
	case "DU":
		return true
	}
	return file.Added && !file.IsRename()
}

// currentSideHasNoVersion reports whether the current side (ours) has no version of a conflicted
// file: it deleted the file (DU), or added it only on the incoming side (UA), or both deleted it (DD).
func currentSideHasNoVersion(file *models.File) bool {
	return slices.Contains([]string{"DU", "UA", "DD"}, file.ShortStatus)
}

// discardPrompt describes what the items of the discard menu do to the files of the nodes.
// unstagedAvailable tells whether the item that discards only the unstaged changes can be used.
func discardPrompt(tr *i18n.TranslationSet, nodes []*filetree.FileNode, unstagedAvailable bool) string {
	var files []*models.File
	for _, node := range nodes {
		_ = node.ForEachFile(func(file *models.File) error {
			files = append(files, file)
			return nil
		})
	}
	isFolder := func(file *models.File) bool { return file.DirectoryKind != models.NotADirectory }
	// Fork: conflicted files go back to the current side, which is not the last commit (see
	// fork_conflict_menu.go), so they are described apart from the others.
	conflicted, others := lo.FilterReject(files, func(file *models.File, _ int) bool { return file.HasMergeConflicts })
	deleted := lo.Filter(others, func(file *models.File, _ int) bool { return discardDeletesFile(file) })
	untracked := lo.Filter(others, func(file *models.File, _ int) bool { return !file.Tracked && !file.HasStagedChanges })

	var question, outcome string
	if len(files) == 1 {
		question = fmt.Sprintf(tr.DiscardFilePrompt, promptmark.Path(files[0].Path))
		switch {
		case len(deleted) == 0:
			outcome = tr.DiscardFileRestored
		case isFolder(files[0]):
			outcome = tr.DiscardFolderDeleted
		default:
			outcome = tr.DiscardFileDeleted
		}
	} else {
		question = fmt.Sprintf(lo.Ternary(lo.SomeBy(files, isFolder), tr.DiscardItemsPrompt, tr.DiscardFilesPrompt), len(files))
		var parts []string
		if restored := len(others) - len(deleted); restored > 0 {
			parts = append(parts, countText(restored, tr.DiscardOneRestored, tr.DiscardManyRestored))
		}
		if len(deleted) > 0 {
			many := lo.Ternary(lo.SomeBy(deleted, isFolder), tr.DiscardManyItemsDeleted, tr.DiscardManyDeleted)
			one := lo.Ternary(isFolder(deleted[0]), tr.DiscardOneFolderDeleted, tr.DiscardOneDeleted)
			parts = append(parts, countText(len(deleted), one, many))
		}
		// Fork: the current side has no version of DU, UA and DD conflicts, and those files are deleted.
		if len(conflicted) > 0 {
			noVersion := lo.CountBy(conflicted, currentSideHasNoVersion)
			if restored := len(conflicted) - noVersion; restored > 0 {
				parts = append(parts, countText(restored, tr.DiscardOneConflictedRestored, tr.DiscardManyConflictedRestored))
			}
			if noVersion > 0 {
				parts = append(parts, countText(noVersion, tr.DiscardOneConflictedDeleted, tr.DiscardManyConflictedDeleted))
			}
		}
		outcome = strings.Join(parts, " ")
	}

	paragraphs := []string{question, outcome + " " + tr.DiscardCannotBeUndone}
	if unstagedAvailable {
		text := tr.DiscardUnstagedKeepsStaged
		if len(untracked) > 0 {
			many := lo.Ternary(lo.SomeBy(untracked, isFolder), tr.DiscardManyUntrackedItemsDeleted, tr.DiscardManyUntrackedDeleted)
			one := lo.Ternary(isFolder(untracked[0]), tr.DiscardOneUntrackedFolderDeleted, tr.DiscardOneUntrackedDeleted)
			text += " " + countText(len(untracked), one, many)
		}
		paragraphs = append(paragraphs, text)
	}
	return strings.Join(paragraphs, "\n\n")
}

// countText is one for a count of 1, and otherwise many with the count in it.
func countText(count int, one, many string) string {
	if count == 1 {
		return one
	}
	return fmt.Sprintf(many, count)
}

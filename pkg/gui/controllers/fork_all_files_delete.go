package controllers

import (
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// Fork: x in All files deletes ignored files from disk, one ignored file or a folder with ignored files. Git
// has no copy of them. The files are listed on a worker and confirmed; when the answer is yes they are listed
// again, and only those in both lists are removed. The removal itself is in git_commands/fork_ignored_delete.go,
// which never uses git clean. Escape stops it between two files (see StopDeleting).

// deleteNameLimit is how many nested repositories the question names.
const deleteNameLimit = 5

// canDeleteIgnored disables x where nothing under the node is ignored, or where the node is a tracked file.
func (self *AllFilesController) canDeleteIgnored(node *filetree.FileNode) *types.DisabledReason {
	if isFileOnDisk(node) {
		if node.File.ShortStatus == filetree.IgnoredStatus {
			return nil
		}
		return &types.DisabledReason{Text: self.c.Tr.DeleteIgnoredNotIgnored}
	}
	if !node.SomeFile(func(file *models.File) bool { return file.ShortStatus == filetree.IgnoredStatus }) {
		return &types.DisabledReason{Text: self.c.Tr.DeleteIgnoredNoneInIt}
	}
	// The files of the folder that the filter hides would be deleted too. A closed ignored folder is a row
	// of its own, which stands for everything in it.
	if node.File == nil && self.context().IsPathFiltered() {
		return &types.DisabledReason{Text: self.c.Tr.DeleteIgnoredFiltered}
	}
	return nil
}

// deleteIgnored asks about deleting the ignored files under the node, after listing them.
func (self *AllFilesController) deleteIgnored(node *filetree.FileNode) error {
	if self.context().Deleting != nil {
		self.c.ErrorToast(self.c.Tr.DeleteIgnoredAlreadyRunning)
		return nil
	}
	path := nodePath(node)
	file := isFileOnDisk(node)
	// An ignored folder goes with its files when nothing is left in it; any other folder stays.
	wholeFolder := !file && self.isIgnoredFolder(node)
	worktree := self.c.Git().RepoPaths.WorktreePath()
	generation := self.c.State().GetRepoGeneration()
	workingTree := self.c.Git().WorkingTree

	self.c.OnWorker(func(gocui.Task) error {
		listed, err := workingTree.IgnoredFilesUnder(path)
		var size int64
		var tracked []string
		if err == nil {
			size = git_commands.IgnoredSize(worktree, listed.Files)
			if !file {
				tracked, err = workingTree.TrackedFilesUnder(path)
			}
		}
		self.c.OnUIThread(func() error {
			if generation != self.c.State().GetRepoGeneration() {
				return nil
			}
			if err != nil {
				return err
			}
			if len(listed.Files) == 0 {
				self.c.ErrorToast(self.c.Tr.DeleteIgnoredNoneInIt)
				return nil
			}
			self.c.Confirm(types.ConfirmOpts{
				Title:  self.c.Tr.DeleteIgnoredFiles,
				Prompt: self.deleteQuestion(path, file, listed, size, tracked),
				HandleConfirm: func() error {
					self.c.LogAction(self.c.Tr.DeleteIgnoredFiles)
					self.runDeleteIgnored(path, !file, wholeFolder, listed.Files)
					return nil
				},
			})
			return nil
		})
		return nil
	})
	return nil
}

// deleteQuestion says what will be deleted, its size, and what stays in the folder.
func (self *AllFilesController) deleteQuestion(path string, file bool, listed git_commands.IgnoredUnder, size int64, tracked []string) string {
	tr := self.c.Tr
	count := len(listed.Files)
	placeholders := map[string]string{"size": formatFileSize(size)}
	var text string
	if file {
		placeholders["path"] = promptmark.Path(path)
		text = tr.DeleteIgnoredFilePrompt
	} else {
		placeholders["where"] = promptmark.Folder(path)
		if path == "." {
			placeholders["where"] = tr.DeleteIgnoredRepository
		}
		placeholders["count"] = promptmark.Count(formatCount(count))
		text = tr.DeleteIgnoredFolderPrompt
		if count == 1 {
			text = tr.DeleteIgnoredFolderOnePrompt
		}
	}
	parts := []string{utils.ResolvePlaceholderString(text, placeholders)}

	if !file {
		switch len(tracked) {
		case 0:
		case 1:
			parts = append(parts, tr.DeleteIgnoredTrackedStay)
		default:
			parts = append(parts, utils.ResolvePlaceholderString(tr.DeleteIgnoredTrackedStays, map[string]string{
				"count": promptmark.Count(formatCount(len(tracked))),
			}))
		}
		if repositories := listed.Repositories; len(repositories) > 0 {
			text := tr.DeleteIgnoredReposStay
			if len(repositories) == 1 {
				text = tr.DeleteIgnoredRepoStays
			}
			parts = append(parts, utils.ResolvePlaceholderString(text, map[string]string{
				"count": promptmark.Count(formatCount(len(repositories))),
				"names": repositoryNames(tr, repositories),
			}))
		}
	}
	return strings.Join(parts, " ")
}

// repositoryNames names up to deleteNameLimit repositories, and says how many more there are.
func repositoryNames(tr *i18n.TranslationSet, repositories []string) string {
	shown := repositories
	if len(shown) > deleteNameLimit {
		shown = shown[:deleteNameLimit]
	}
	names := strings.Join(shown, ", ")
	if more := len(repositories) - len(shown); more > 0 {
		names += " " + utils.ResolvePlaceholderString(tr.DeleteIgnoredMoreNames, map[string]string{"count": strconv.Itoa(more)})
	}
	return names
}

// runDeleteIgnored lists the files again on a worker, removes those that are in both lists, and then the
// folders that are empty. It reports the result when it ends. first are the files that were asked about.
func (self *AllFilesController) runDeleteIgnored(path string, folder bool, wholeFolder bool, first []string) {
	ctx := self.context()
	run := &context.IgnoredDeletion{}
	ctx.Deleting = run
	worktree := self.c.Git().RepoPaths.WorktreePath()
	generation := self.c.State().GetRepoGeneration()
	workingTree := self.c.Git().WorkingTree

	_ = self.c.WithWaitingStatus(self.c.Tr.DeletingIgnoredFiles, func(gocui.Task) error {
		var result git_commands.DeleteResult
		listed, err := workingTree.IgnoredFilesUnder(path)
		if err == nil {
			both := git_commands.IntersectPaths(first, listed.Files)
			result = git_commands.DeleteIgnoredFiles(worktree, path, both, run.Stopped)
			if folder && !result.Stopped {
				err = git_commands.RemoveEmptyFolders(worktree, path, wholeFolder, both)
			}
		}
		self.c.OnUIThread(func() error {
			if ctx.Deleting == run {
				ctx.Deleting = nil
			}
			self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES}})
			if generation != self.c.State().GetRepoGeneration() {
				return nil
			}
			self.reportDeleteIgnored(result, err)
			return nil
		})
		return nil
	})
}

// reportDeleteIgnored says how many files were deleted. When it stopped, or some failed, it is an alert
// with the number left and the first error; otherwise a toast.
func (self *AllFilesController) reportDeleteIgnored(result git_commands.DeleteResult, folderErr error) {
	tr := self.c.Tr
	firstErr := result.Err
	if firstErr == nil {
		firstErr = folderErr
	}
	if !result.Stopped && firstErr == nil {
		self.c.Toast(deletedToast(tr, result.Deleted))
		return
	}
	lines := []string{utils.ResolvePlaceholderString(tr.DeleteIgnoredReport, map[string]string{
		"deleted": formatCount(result.Deleted),
		"left":    formatCount(result.Left),
	})}
	if result.Stopped {
		lines = append(lines, tr.DeleteIgnoredStopped)
	}
	if firstErr != nil {
		lines = append(lines, utils.ResolvePlaceholderString(tr.DeleteIgnoredFirstError, map[string]string{
			"error": firstErr.Error(),
		}))
	}
	self.c.Alert(tr.DeleteIgnoredFiles, strings.Join(lines, "\n"))
}

// deletedToast is the toast after a deletion, which says how many files went.
func deletedToast(tr *i18n.TranslationSet, count int) string {
	if count == 1 {
		return tr.DeletedOneFile
	}
	return utils.ResolvePlaceholderString(tr.DeletedFiles, map[string]string{"count": formatCount(count)})
}

// deletingEscapeEnabled and deletingEscapeDescription are the parts of QuitActions' EscapeEnabled and
// EscapeDescription while a deletion runs: Escape stops it from any pane, as the deletion keeps going in the
// background. Escape does this first (see QuitActions.Escape).
func (self *QuitActions) deletingEscapeEnabled() bool {
	return self.c.Contexts().AllFiles.Deleting != nil
}

func (self *QuitActions) deletingEscapeDescription() (string, bool) {
	if !self.deletingEscapeEnabled() {
		return "", false
	}
	return self.c.Tr.StopDeletingIgnored, true
}

// formatCount writes the number with a comma between every three digits, as in 1,234.
func formatCount(count int) string {
	digits := strconv.Itoa(count)
	var b strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(digit)
	}
	return b.String()
}

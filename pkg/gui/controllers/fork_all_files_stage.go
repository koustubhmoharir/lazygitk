package controllers

import (
	"strconv"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// Fork: Space in All files stages or unstages the selected files, folders and conflicts as Files does: the
// code is Files' (FilesController.pressWithLock), which reads the list's filters from this list. An ignored
// file or folder is the exception: Git doesn't track it, so Space asks first and then adds it with git add -f.
// A folder that isn't ignored never stages the ignored files in it, as git add doesn't.

// nodePath is the path of the node, with "." for the root of the list.
func nodePath(node *filetree.FileNode) string {
	if path := node.GetPath(); path != "" {
		return path
	}
	return "."
}

// isStageableIgnored reports whether the node is an ignored file, or an ignored folder, which Space stages
// after asking. A nested repository that is ignored is not one: it is refused as any nested repository is.
func (self *AllFilesController) isStageableIgnored(node *filetree.FileNode) bool {
	return self.isIgnoredFolder(node) || (isFileOnDisk(node) && node.File.ShortStatus == filetree.IgnoredStatus)
}

// hasChanges reports whether the node has a file that is changed or untracked. Unchanged files and ignored
// files don't count.
func hasChanges(node *filetree.FileNode) bool {
	return node.SomeFile(func(file *models.File) bool {
		return file.ShortStatus != filetree.UnchangedStatus && file.ShortStatus != filetree.IgnoredStatus
	})
}

// canToggleStage disables Space where Files would do nothing, and where an ignored item is mixed with others.
func (self *AllFilesController) canToggleStage(nodes []*filetree.FileNode) *types.DisabledReason {
	if len(nodes) == 1 && self.isStageableIgnored(nodes[0]) {
		return nil
	}
	if lo.SomeBy(nodes, self.isStageableIgnored) {
		return &types.DisabledReason{Text: self.c.Tr.StageIgnoredOnItsOwn}
	}
	if reason := self.files.canStageSelection(nodes); reason != nil {
		return reason
	}
	if lo.NoneBy(nodes, hasChanges) {
		return &types.DisabledReason{Text: self.c.Tr.NoChangesToStage}
	}
	return nil
}

// toggleStage is Space: an ignored item is asked about, and anything else is staged or unstaged as in Files.
func (self *AllFilesController) toggleStage(nodes []*filetree.FileNode) error {
	if len(nodes) == 1 && self.isStageableIgnored(nodes[0]) {
		return self.stageIgnored(nodes[0])
	}
	// As in Files, a conflict that is resolved in a menu opens it.
	if len(nodes) == 1 && self.files.conflictNeedsResolutionDialog(nodes[0].File) {
		return self.files.openConflictResolutionMenu(nodes[0].File)
	}
	if err := self.files.pressWithLock(self.context(), nodes); err != nil {
		return err
	}
	self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES}})
	return nil
}

// stageIgnored asks before it adds an ignored file, or the ignored files of a folder, to the index. The
// files of a folder are listed on a worker first, and nested repositories in it are left out.
func (self *AllFilesController) stageIgnored(node *filetree.FileNode) error {
	path := nodePath(node)
	folder := !isFileOnDisk(node)
	generation := self.c.State().GetRepoGeneration()
	workingTree := self.c.Git().WorkingTree

	self.c.OnWorker(func(gocui.Task) error {
		rule, found, err := workingTree.IgnoreRuleFor(path)
		var files []string
		if err == nil {
			if folder {
				var listed git_commands.IgnoredUnder
				listed, err = workingTree.IgnoredFilesUnder(path)
				files = listed.Files
			} else {
				files = []string{path}
			}
		}
		self.c.OnUIThread(func() error {
			if generation != self.c.State().GetRepoGeneration() {
				return nil
			}
			if err != nil {
				return err
			}
			if !found {
				self.c.ErrorToast(self.c.Tr.NoRuleIgnores)
				return nil
			}
			if folder && len(files) == 0 {
				self.c.ErrorToast(self.c.Tr.DeleteIgnoredNoneInIt)
				return nil
			}
			title, prompt := self.stageIgnoredQuestion(path, folder, rule, len(files))
			self.c.Confirm(types.ConfirmOpts{
				Title:  title,
				Prompt: prompt,
				HandleConfirm: func() error {
					self.c.LogAction(title)
					if err := workingTree.StageIgnoredFiles(files); err != nil {
						return err
					}
					self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES}})
					return nil
				},
			})
			return nil
		})
		return nil
	})
	return nil
}

// stageIgnoredQuestion returns the title and the question about staging an ignored file or folder, which
// names the rule that ignores it, and how many files a folder has.
func (self *AllFilesController) stageIgnoredQuestion(path string, folder bool, rule git_commands.IgnoreRule, count int) (string, string) {
	tr := self.c.Tr
	placeholders := map[string]string{
		"rule":   rule.Pattern,
		"source": displayRuleSource(self.c.Git().RepoPaths.WorktreePath(), homeFolder(), rule.Source),
		"line":   strconv.Itoa(rule.Line),
	}
	if !folder {
		placeholders["path"] = promptmark.Path(path)
		return tr.StageIgnoredFile, utils.ResolvePlaceholderString(tr.StageIgnoredFilePrompt, placeholders)
	}
	placeholders["path"] = promptmark.Folder(path)
	placeholders["count"] = promptmark.Count(formatCount(count))
	text := tr.StageIgnoredFolderPrompt
	if count == 1 {
		text = tr.StageIgnoredFolderOnePrompt
	}
	return tr.StageIgnoredFolder, utils.ResolvePlaceholderString(text, placeholders)
}

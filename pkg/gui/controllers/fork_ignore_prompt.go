package controllers

import (
	"strconv"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// Fork: the questions about ignoring or excluding a tracked file say whether its deletion from
// the repository is staged, which it is only when HEAD has the file. See AnyPathInHead.

// ignoreRule is the file that ignoring or excluding adds a path to.
type ignoreRule struct {
	// name is the file, as the questions name it.
	name string
	// deletePrompt is the question for a tracked file whose deletion is staged. It has a
	// {{.path}} placeholder.
	deletePrompt string
	// refusal is the error for .gitignore, which can't be ignored or excluded.
	refusal string
}

func (self *FilesController) gitignoreRule() ignoreRule {
	return ignoreRule{
		name:         ".gitignore",
		deletePrompt: self.c.Tr.IgnoreTrackedPrompt,
		refusal:      self.c.Tr.Actions.IgnoreFileErr,
	}
}

func (self *FilesController) excludeRule() ignoreRule {
	return ignoreRule{
		name:         ".git/info/exclude",
		deletePrompt: self.c.Tr.ExcludeTrackedPrompt,
		refusal:      self.c.Tr.Actions.ExcludeGitIgnoreErr,
	}
}

// trackedIgnorePrompt asks about ignoring the tracked files that node stands for: the file
// itself, the files of a folder, or the matching files of a filtered folder.
func (self *FilesController) trackedIgnorePrompt(list fileList, node *filetree.FileNode, rule ignoreRule) (string, error) {
	tr := self.c.Tr
	var trackedPaths []string
	var tracked int
	if err := node.ForEachFile(func(file *models.File) error {
		if file.Tracked {
			tracked++
			trackedPaths = append(trackedPaths, file.Path)
		}
		return nil
	}); err != nil {
		return "", err
	}
	inHead, err := self.c.Git().WorkingTree.AnyPathInHead(trackedPaths)
	if err != nil {
		return "", err
	}

	placeholders := map[string]string{"rule": rule.name, "path": promptmark.Folder(node.GetPath())}
	var text string
	switch {
	case !node.IsFile() && list.Glob() != nil:
		placeholders["count"] = promptmark.Count(strconv.Itoa(tracked))
		text = tr.IgnoreTrackedFilteredKeepPrompt
		if inHead {
			text = tr.IgnoreTrackedFilteredPrompt
		}
	case !node.IsFile():
		text = tr.IgnoreTrackedFolderKeepPrompt
		if inHead {
			text = tr.IgnoreTrackedFolderPrompt
		}
	default:
		placeholders["path"] = promptmark.Path(node.GetPath())
		text = tr.IgnoreTrackedKeepPrompt
		if inHead {
			// The rule's own deletion prompt names the rule and has no {{.rule}}.
			return utils.ResolvePlaceholderString(rule.deletePrompt, placeholders), nil
		}
	}
	return utils.ResolvePlaceholderString(text, placeholders), nil
}

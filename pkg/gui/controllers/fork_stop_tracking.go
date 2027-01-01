package controllers

import (
	"strconv"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// Fork: the i menu's "Stop tracking" (s) removes the files of the node from the index and
// keeps them on disk. It is offered for a file, for a folder and for the matching files of a
// filtered folder; the question says who loses a copy, and what was staged and exists nowhere
// else. Git's commands are in fork_stop_tracking.go.

// stopTrackingMenuItem is the item of the i menu that stops tracking the node's files. list is the list
// the node is from, which says whether a filtered folder is the one that is asked about.
func (self *FilesController) stopTrackingMenuItem(list fileList, node *filetree.FileNode) *types.MenuItem {
	return &types.MenuItem{
		LabelColumns:   []string{self.c.Tr.StopTracking},
		CommandID:      "file.stop-tracking",
		Verb:           "stop-tracking",
		OnPress:        func() error { return self.stopTracking(list, node) },
		Keys:           menuKey('s'),
		DisabledReason: self.stopTrackingDisabledReason(node),
	}
}

// inIndex reports whether the file is in the index, which is what stopping its tracking
// removes. Git's status reports a file staged as new as untracked, but it is in the index;
// a file staged for deletion is not.
func inIndex(file *models.File) bool {
	if file.HasMergeConflicts {
		return true
	}
	if len(file.ShortStatus) == 0 {
		return false
	}
	switch file.ShortStatus[0] {
	case 'D':
		return false
	case 'A':
		return true
	}
	return file.Tracked
}

// stopTrackingFiles returns the files of the node that are in the index.
func stopTrackingFiles(node *filetree.FileNode) ([]*models.File, error) {
	var files []*models.File
	err := node.ForEachFile(func(file *models.File) error {
		if inIndex(file) {
			files = append(files, file)
		}
		return nil
	})
	return files, err
}

func (self *FilesController) stopTrackingDisabledReason(node *filetree.FileNode) *types.DisabledReason {
	tr := self.c.Tr
	files, err := stopTrackingFiles(node)
	if err != nil {
		return &types.DisabledReason{Text: err.Error()}
	}
	if len(files) == 0 {
		if node.IsFile() {
			return &types.DisabledReason{Text: tr.StopTrackingNotTracked, Inapplicable: true}
		}
		return &types.DisabledReason{Text: tr.StopTrackingNoTrackedInFolder, Inapplicable: true}
	}
	for _, file := range files {
		if file.HasMergeConflicts {
			return &types.DisabledReason{Text: tr.ResolveConflictsFirst}
		}
		if file.IsSubmodule(self.c.Model().Submodules) {
			if node.IsFile() {
				return &types.DisabledReason{Text: tr.StopTrackingSubmodule}
			}
			return &types.DisabledReason{Text: tr.StopTrackingFolderSubmodule}
		}
	}
	return nil
}

func (self *FilesController) stopTracking(list fileList, node *filetree.FileNode) error {
	files, err := stopTrackingFiles(node)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return nil
	}
	prompt, err := self.stopTrackingPrompt(list, node, files)
	if err != nil {
		return err
	}
	paths := make([]string, len(files))
	for i, file := range files {
		paths[i] = file.Path
	}
	self.c.Confirm(types.ConfirmOpts{
		Title:  self.c.Tr.StopTracking,
		Prompt: prompt,
		HandleConfirm: func() error {
			self.c.LogAction(self.c.Tr.StopTracking)
			if err := self.c.Git().WorkingTree.StopTracking(paths); err != nil {
				return err
			}
			self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES}})
			return nil
		},
	})
	return nil
}

// stopTrackingPrompt asks about stopping the tracking of files, which are the files of the
// node that are in the index. It says whether HEAD has them, and whether a staged version
// exists nowhere else.
func (self *FilesController) stopTrackingPrompt(list fileList, node *filetree.FileNode, files []*models.File) (string, error) {
	tr := self.c.Tr
	paths := make([]string, len(files))
	for i, file := range files {
		paths[i] = file.Path
	}
	inHead, err := self.c.Git().WorkingTree.AnyPathInHead(paths)
	if err != nil {
		return "", err
	}
	lost, err := self.c.Git().WorkingTree.StagedVersionsLost(paths)
	if err != nil {
		return "", err
	}

	// A folder with one file in the index is asked about as that file, which is named.
	single := node.IsFile() || len(files) == 1
	placeholders := map[string]string{}
	var text string
	switch {
	case single:
		placeholders["path"] = promptmark.Path(files[0].Path)
		text = tr.StopTrackingPrompt
		if !inHead {
			text = tr.StopTrackingNoHeadPrompt
		}
	default:
		path := node.GetPath()
		if path == "" {
			path = "."
		}
		placeholders["count"] = promptmark.Count(strconv.Itoa(len(files)))
		placeholders["path"] = promptmark.Folder(path)
		filtered := !node.IsFile() && list.Glob() != nil
		switch {
		case filtered && inHead:
			text = tr.StopTrackingFilteredPrompt
		case filtered:
			text = tr.StopTrackingFilteredNoHeadPrompt
		case inHead:
			text = tr.StopTrackingFolderPrompt
		default:
			text = tr.StopTrackingFolderNoHeadPrompt
		}
	}
	prompt := utils.ResolvePlaceholderString(text, placeholders)

	switch {
	case len(lost) == 0:
	case single:
		prompt += " " + tr.StopTrackingLostOne
	case len(lost) == 1:
		prompt += " " + tr.StopTrackingLostFolderOne
	default:
		prompt += " " + utils.ResolvePlaceholderString(tr.StopTrackingLostMany, map[string]string{
			"count": promptmark.Count(strconv.Itoa(len(lost))),
		})
	}
	return prompt, nil
}

package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestDiscardPrompt(t *testing.T) {
	file := func(status, path string) *models.File {
		result := &models.File{Path: path}
		models.SetStatusFields(result, status)
		return result
	}
	folder := func(path string) *models.File {
		result := file("??", path)
		result.DirectoryKind = models.PlainDirectory
		return result
	}
	renamed := file("R ", "new")
	renamed.PreviousPath = "old"

	for _, tc := range []struct {
		name              string
		files             []*models.File
		unstagedAvailable bool
		want              string
	}{
		{"modified file", []*models.File{file(" M", "a")}, false, "Discard the changes to a?\n\nIt will go back to the last commit. This can't be undone."},
		{"untracked file", []*models.File{file("??", "a")}, false, "Discard the changes to a?\n\nIt is a new file and will be deleted. This can't be undone."},
		{"untracked directory", []*models.File{folder("a/")}, false, "Discard the changes to a/?\n\nIt is a new directory and will be deleted. This can't be undone."},
		{"staged new file", []*models.File{file("A ", "a")}, false, "Discard the changes to a?\n\nIt is a new file and will be deleted. This can't be undone."},
		{"renamed file", []*models.File{renamed}, false, "Discard the changes to new?\n\nIt will go back to the last commit. This can't be undone."},
		{"modified and new files", []*models.File{file(" M", "a"), file(" D", "b"), file("??", "c")}, false, "Discard the changes to 3 files?\n\n2 files will go back to the last commit. 1 new file will be deleted. This can't be undone."},
		{"only new entries", []*models.File{file("??", "a"), folder("b/")}, false, "Discard the changes to 2 files and directories?\n\n2 new files and directories will be deleted. This can't be undone."},
		{"conflicts", []*models.File{file("AA", "a"), file("AU", "b"), file("UD", "c"), file("DD", "d"), file("DU", "e"), file("UA", "f")}, false, "Discard the changes to 6 files?\n\n3 conflicted files will go back to the version of the current side. 3 conflicted files will be deleted, since the current side does not have them. This can't be undone."},
		{"unstaged changes on their own", []*models.File{file("MM", "a"), file("??", "b")}, true, "Discard the changes to 2 files?\n\n1 file will go back to the last commit. 1 new file will be deleted. This can't be undone.\n\nDiscarding only the unstaged changes will keep what is staged. 1 untracked file will be deleted."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			nodes := lo.Map(tc.files, func(file *models.File, _ int) *filetree.FileNode {
				return filetree.NewFileNode(&filetree.Node[models.File]{File: file})
			})
			assert.Equal(t, tc.want, promptmark.Strip(discardPrompt(i18n.EnglishTranslationSet(), nodes, tc.unstagedAvailable)))
		})
	}
}

package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/stretchr/testify/assert"
)

func TestUntrackedDiffReason(t *testing.T) {
	controller := &FilesController{c: &ControllerCommon{HelperCommon: &helpers.HelperCommon{Common: common.NewDummyCommon()}}}
	tr := controller.c.Tr

	file := filetree.NewFileNode(&filetree.Node[models.File]{File: &models.File{Path: "new.txt", DirectoryKind: models.NotADirectory}})
	folder := filetree.NewFileNode(&filetree.Node[models.File]{})

	assert.Equal(t, tr.UntrackedFileNoDiff, controller.untrackedDiffReason(file))
	assert.Equal(t, tr.UntrackedFolderNoDiff, controller.untrackedDiffReason(folder))
}

func TestFileDiffCopiedText(t *testing.T) {
	tr := common.NewDummyCommon().Tr
	files := []*models.File{{Path: "dir/a.txt"}, {Path: "b.txt"}}
	root := filetree.BuildTreeFromFiles(files, true, filetree.NodeSortComparator[models.File]("mixed", false))
	texts := map[string]string{}
	var visit func(node *filetree.Node[models.File])
	visit = func(node *filetree.Node[models.File]) {
		texts[node.GetPath()] = fileDiffCopiedText(tr, filetree.NewFileNode(node), node.GetPath() != "b.txt")
		for _, child := range node.Children {
			visit(child)
		}
	}
	for _, child := range root.Children {
		visit(child)
	}
	assert.Equal(t, map[string]string{
		".":         "Staged diff of all files copied",
		"dir":       "Staged diff of dir copied",
		"dir/a.txt": "Staged diff of a.txt copied",
		"b.txt":     "Unstaged diff of b.txt copied",
	}, texts)
}

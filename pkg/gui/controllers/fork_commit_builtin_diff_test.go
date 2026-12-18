package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

func TestFileDiffRevisionsOfAModifiedFile(t *testing.T) {
	file := &models.CommitFile{ChangeStatus: "M", Path: "a.txt"}

	oldSide, newSide := fileDiffRevisions(file, "parent", "commit", false)

	assert.Equal(t, types.FileRevision{Rev: "parent", Path: "a.txt"}, oldSide)
	assert.Equal(t, types.FileRevision{Rev: "commit", Path: "a.txt"}, newSide)
}

func TestFileDiffRevisionsOfARenamedFileReadsThePreviousPathBeforeTheCommit(t *testing.T) {
	file := &models.CommitFile{ChangeStatus: "R", PreviousPath: "old name.txt", Path: "new name.txt"}

	oldSide, newSide := fileDiffRevisions(file, "parent", "commit", false)

	assert.Equal(t, types.FileRevision{Rev: "parent", Path: "old name.txt"}, oldSide)
	assert.Equal(t, types.FileRevision{Rev: "commit", Path: "new name.txt"}, newSide)
}

func TestFileDiffRevisionsOfAReverseDiffSwapsTheSides(t *testing.T) {
	file := &models.CommitFile{ChangeStatus: "R", PreviousPath: "old name.txt", Path: "new name.txt"}

	oldSide, newSide := fileDiffRevisions(file, "parent", "commit", true)

	assert.Equal(t, types.FileRevision{Rev: "commit", Path: "new name.txt"}, oldSide)
	assert.Equal(t, types.FileRevision{Rev: "parent", Path: "old name.txt"}, newSide)
}

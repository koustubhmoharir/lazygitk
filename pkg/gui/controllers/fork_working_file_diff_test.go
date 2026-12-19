package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/stretchr/testify/assert"
)

func TestWorkingFileSides(t *testing.T) {
	plain := &models.File{Path: "a.txt"}
	renamed := &models.File{Path: "new name.txt", PreviousPath: "old name.txt"}

	tests := []struct {
		name       string
		file       *models.File
		comparison git_commands.WorkingFileComparison
		headUnborn bool
		wantOld    types.FileRevision
		wantNew    types.FileRevision
		wantStaged bool
	}{
		{
			name:       "Committed and Working compares HEAD with the file, and notes the index",
			file:       plain,
			comparison: git_commands.ComparisonCommittedWorking,
			wantOld:    types.FileRevision{Source: types.FileInHead, Path: "a.txt"},
			wantNew:    types.FileRevision{Source: types.FileInWorkingTree, Path: "a.txt"},
			wantStaged: true,
		},
		{
			name:       "Committed and Staged compares HEAD with the index",
			file:       plain,
			comparison: git_commands.ComparisonCommittedStaged,
			wantOld:    types.FileRevision{Source: types.FileInHead, Path: "a.txt"},
			wantNew:    types.FileRevision{Source: types.FileInIndex, Path: "a.txt"},
		},
		{
			name:       "Staged and Working compares the index with the file",
			file:       plain,
			comparison: git_commands.ComparisonStagedWorking,
			wantOld:    types.FileRevision{Source: types.FileInIndex, Path: "a.txt"},
			wantNew:    types.FileRevision{Source: types.FileInWorkingTree, Path: "a.txt"},
		},
		{
			name:       "a staged rename's committed version is under the previous path",
			file:       renamed,
			comparison: git_commands.ComparisonCommittedWorking,
			wantOld:    types.FileRevision{Source: types.FileInHead, Path: "old name.txt"},
			wantNew:    types.FileRevision{Source: types.FileInWorkingTree, Path: "new name.txt"},
			wantStaged: true,
		},
		{
			name:       "without commits the committed version is absent",
			file:       plain,
			comparison: git_commands.ComparisonCommittedStaged,
			headUnborn: true,
			wantOld:    types.FileRevision{Source: types.FileAbsent, Path: "a.txt"},
			wantNew:    types.FileRevision{Source: types.FileInIndex, Path: "a.txt"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldSide, newSide, staged := workingFileSides(tt.file, tt.comparison, tt.headUnborn)

			assert.Equal(t, tt.wantOld, oldSide)
			assert.Equal(t, tt.wantNew, newSide)
			if tt.wantStaged {
				assert.Equal(t, &types.FileRevision{Source: types.FileInIndex, Path: tt.file.Path}, staged)
			} else {
				assert.Nil(t, staged)
			}
		})
	}
}

func TestComparisonLabelsNameTheSidesInOrder(t *testing.T) {
	tr := i18n.EnglishTranslationSet()

	assert.Equal(t, "Committed ↔ Working", comparisonLabel(tr, git_commands.ComparisonCommittedWorking))
	assert.Equal(t, "Committed ↔ Staged", comparisonLabel(tr, git_commands.ComparisonCommittedStaged))
	assert.Equal(t, "Staged ↔ Working", comparisonLabel(tr, git_commands.ComparisonStagedWorking))
}

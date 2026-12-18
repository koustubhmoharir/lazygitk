package context

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/stretchr/testify/assert"
)

func TestShowsBuiltinDiff(t *testing.T) {
	tests := []struct {
		name        string
		builtin     bool
		fullListing bool
		file        *models.CommitFile
		want        bool
	}{
		{"a changed file in the changed-files listing", true, false, &models.CommitFile{Path: "a", ChangeStatus: "M"}, true},
		{"a deleted file in the changed-files listing", true, false, &models.CommitFile{Path: "a", ChangeStatus: "D"}, true},
		{"a renamed file in the changed-files listing", true, false, &models.CommitFile{Path: "b", PreviousPath: "a", ChangeStatus: "R"}, true},
		{"a changed file in the full listing keeps its content", true, true, &models.CommitFile{Path: "a", ChangeStatus: "M"}, false},
		{"a deleted file in the full listing keeps its content", true, true, &models.CommitFile{Path: "a", ChangeStatus: "D"}, false},
		{"a renamed file in the full listing keeps its content", true, true, &models.CommitFile{Path: "b", PreviousPath: "a", ChangeStatus: "R"}, false},
		{"an unchanged file in the full listing keeps its content", true, true, &models.CommitFile{Path: "a"}, false},
		{"a submodule keeps the submodule view", true, false, &models.CommitFile{Path: "sub", ChangeStatus: "M", Submodule: true}, false},
		{"a path with a control character keeps the other renderers", true, false, &models.CommitFile{Path: "a\tb", ChangeStatus: "M"}, false},
		{"a previous path with a control character keeps the other renderers", true, false, &models.CommitFile{Path: "b", PreviousPath: "a\x1b", ChangeStatus: "R"}, false},
		{"another renderer is current", false, false, &models.CommitFile{Path: "a", ChangeStatus: "M"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vm := filetree.NewCommitFileTreeViewModel(func() []*models.CommitFile { return nil }, common.NewDummyCommon(), false)
			vm.SetFullListing(tt.fullListing)
			ctx := &CommitFilesContext{
				CommitFileTreeViewModel: vm,
				builtinDiffSelected:     func() bool { return tt.builtin },
			}

			assert.Equal(t, tt.want, ctx.showsBuiltinDiff(fileNode(tt.file)))
		})
	}

	t.Run("a folder is never shown in the built-in view", func(t *testing.T) {
		vm := filetree.NewCommitFileTreeViewModel(func() []*models.CommitFile { return nil }, common.NewDummyCommon(), false)
		ctx := &CommitFilesContext{CommitFileTreeViewModel: vm, builtinDiffSelected: func() bool { return true }}
		assert.False(t, ctx.showsBuiltinDiff(fileNode(nil)))
	})
}

package presentation

import (
	"strings"
	"testing"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/xo/terminfo"
)

func toStringSlice(str string) []string {
	return strings.Split(strings.TrimSpace(str), "\n")
}

func TestRenderFileTree(t *testing.T) {
	scenarios := []struct {
		name            string
		root            *filetree.FileNode
		files           []*models.File
		collapsedPaths  []string
		showLineChanges bool
		showRootItem    bool
		expected        []string
	}{
		{
			name:     "nil node",
			files:    nil,
			expected: []string{},
		},
		{
			name: "leaf node",
			files: []*models.File{
				{Path: "test", ShortStatus: " M", HasStagedChanges: true},
			},
			showRootItem: true,
			expected:     []string{" M test"},
		},
		{
			name: "numstat",
			files: []*models.File{
				{Path: "test", ShortStatus: " M", HasStagedChanges: true, LinesAdded: 1, LinesDeleted: 1},
				{Path: "test2", ShortStatus: " M", HasStagedChanges: true, LinesAdded: 1},
				{Path: "test3", ShortStatus: " M", HasStagedChanges: true, LinesDeleted: 1},
				{Path: "test4", ShortStatus: " M", HasStagedChanges: true, LinesAdded: 0, LinesDeleted: 0},
			},
			showLineChanges: true,
			showRootItem:    true,
			expected: []string{
				"▼ /",
				"   M test +1 -1",
				"   M test2 +1",
				"   M test3 -1",
				"   M test4",
			},
		},
		{
			name: "directories that git status reports as a whole",
			files: []*models.File{
				{Path: "modules/sub", ShortStatus: "??", DirectoryKind: models.RemovedSubmodule},
				{Path: "nested", ShortStatus: "??", DirectoryKind: models.NestedRepository},
				{Path: "plain", ShortStatus: "??", DirectoryKind: models.PlainDirectory},
				{Path: "worktree", ShortStatus: "??", DirectoryKind: models.NestedRepository, IsWorktree: true},
			},
			expected: toStringSlice(
				`
▼ modules
  ?? sub (removed submodule)
?? nested (nested repository)
?? plain/
?? worktree (worktree)
`,
			),
		},
		{
			name: "big example",
			files: []*models.File{
				{Path: "dir1/file2", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "dir1/file3", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "dir2/dir2/file3", ShortStatus: " M", HasStagedChanges: true},
				{Path: "dir2/dir2/file4", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "dir2/file5", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "file1", ShortStatus: "M ", HasUnstagedChanges: true},
			},
			showRootItem: true,
			expected: toStringSlice(
				`
▼ /
  ▶ dir1
  ▼ dir2
    ▼ dir2
       M file3
      M  file4
    M  file5
  M  file1
`,
			),
			collapsedPaths: []string{"./dir1"},
		},
		{
			name: "big example without root item",
			files: []*models.File{
				{Path: "dir1/file2", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "dir1/file3", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "dir2/dir2/file3", ShortStatus: " M", HasStagedChanges: true},
				{Path: "dir2/dir2/file4", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "dir2/file5", ShortStatus: "M ", HasUnstagedChanges: true},
				{Path: "file1", ShortStatus: "M ", HasUnstagedChanges: true},
			},
			showRootItem: false,
			expected: toStringSlice(
				`
▶ dir1
▼ dir2
  ▼ dir2
     M file3
    M  file4
  M  file5
M  file1
`,
			),
			collapsedPaths: []string{"dir1"},
		},
	}

	oldColorLevel := color.ForceSetColorLevel(terminfo.ColorLevelNone)
	defer color.ForceSetColorLevel(oldColorLevel)

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			common := common.NewDummyCommon()
			common.UserConfig().Gui.ShowRootItemInFileTree = s.showRootItem
			viewModel := filetree.NewFileTree(func() []*models.File { return s.files }, common, true)
			viewModel.SetTree()
			for _, path := range s.collapsedPaths {
				viewModel.ToggleCollapsed(path)
			}
			result := RenderFileTree(viewModel, nil, false, s.showLineChanges, &config.CustomIconsConfig{}, s.showRootItem, common.Tr)
			assert.EqualValues(t, s.expected, result)
		})
	}
}

func TestRenderCommitFileTree(t *testing.T) {
	scenarios := []struct {
		name           string
		root           *filetree.FileNode
		files          []*models.CommitFile
		collapsedPaths []string
		showRootItem   bool
		expected       []string
	}{
		{
			name:     "nil node",
			files:    nil,
			expected: []string{},
		},
		{
			name: "leaf node",
			files: []*models.CommitFile{
				{Path: "test", ChangeStatus: "A"},
			},
			showRootItem: true,
			expected:     []string{"A test"},
		},
		{
			// Fork: files the commit did not change (full listing) have no status
			// letter, and their names line up with the changed files'.
			name: "unchanged file aligned with changed file",
			files: []*models.CommitFile{
				{Path: "changed", ChangeStatus: "M"},
				{Path: "untouched", ChangeStatus: ""},
			},
			showRootItem: false,
			expected:     []string{"M changed", "  untouched"},
		},
		{
			name: "renamed file",
			files: []*models.CommitFile{
				{Path: "new.txt", PreviousPath: "old.txt", ChangeStatus: "R"},
			},
			showRootItem: false,
			expected:     []string{"R old.txt → new.txt"},
		},
		{
			name: "big example",
			files: []*models.CommitFile{
				{Path: "dir1/file2", ChangeStatus: "M"},
				{Path: "dir1/file3", ChangeStatus: "A"},
				{Path: "dir2/dir2/file3", ChangeStatus: "D"},
				{Path: "dir2/dir2/file4", ChangeStatus: "M"},
				{Path: "dir2/file5", ChangeStatus: "M"},
				{Path: "file1", ChangeStatus: "M"},
			},
			showRootItem: true,
			expected: toStringSlice(
				`
▼ /
  ▶ dir1
  ▼ dir2
    ▼ dir2
      D file3
      M file4
    M file5
  M file1
`,
			),
			collapsedPaths: []string{"./dir1"},
		},
		{
			name: "big example without root item",
			files: []*models.CommitFile{
				{Path: "dir1/file2", ChangeStatus: "M"},
				{Path: "dir1/file3", ChangeStatus: "A"},
				{Path: "dir2/dir2/file3", ChangeStatus: "D"},
				{Path: "dir2/dir2/file4", ChangeStatus: "M"},
				{Path: "dir2/file5", ChangeStatus: "M"},
				{Path: "file1", ChangeStatus: "M"},
			},
			showRootItem: false,
			expected: toStringSlice(
				`
▶ dir1
▼ dir2
  ▼ dir2
    D file3
    M file4
  M file5
M file1
`,
			),
			collapsedPaths: []string{"dir1"},
		},
	}

	oldColorLevel := color.ForceSetColorLevel(terminfo.ColorLevelNone)
	defer color.ForceSetColorLevel(oldColorLevel)

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			hashPool := &utils.StringPool{}

			common := common.NewDummyCommon()
			common.UserConfig().Gui.ShowRootItemInFileTree = s.showRootItem
			viewModel := filetree.NewCommitFileTreeViewModel(func() []*models.CommitFile { return s.files }, common, true)
			viewModel.SetRef(models.NewCommit(hashPool, models.NewCommitOpts{Hash: "1234"}))
			viewModel.SetTree()
			for _, path := range s.collapsedPaths {
				viewModel.ToggleCollapsed(path)
			}
			patchBuilder := patch.NewPatchBuilder(
				utils.NewDummyLog(),
				func(from string, to string, reverse bool, filename string, previousPath string) (string, error) {
					return "", nil
				},
				nil,
			)
			patchBuilder.Start("from", "to", false, false)
			result := RenderCommitFileTree(viewModel, patchBuilder, nil, false, &config.CustomIconsConfig{})
			assert.EqualValues(t, s.expected, result)
		})
	}
}

// Fork: in the full listing a folder's status comes from its changed files only, so a
// folder whose changed files are all in the patch is whole even with unchanged files
// beside them, and a folder of unchanged files alone is unselected.
func TestCommitFilePatchStatusFullListing(t *testing.T) {
	files := []*models.CommitFile{
		{Path: "a/x.txt", ChangeStatus: "M"},
		{Path: "a/y.txt", ChangeStatus: "A"},
		{Path: "a/b/z.txt"},
		{Path: "top.txt"},
	}
	patchBuilder := patch.NewPatchBuilder(
		utils.NewDummyLog(),
		func(from string, to string, reverse bool, filename string, previousPath string) (string, error) {
			return "", nil
		},
		nil,
	)
	patchBuilder.Start("from", "to", false, false)

	newViewModel := func(fullListing bool) *filetree.CommitFileTreeViewModel {
		common := common.NewDummyCommon()
		viewModel := filetree.NewCommitFileTreeViewModel(func() []*models.CommitFile { return files }, common, true)
		viewModel.SetRef(models.NewCommit(&utils.StringPool{}, models.NewCommitOpts{Hash: "to"}))
		viewModel.SetFullListing(fullListing)
		viewModel.SetTree()
		return viewModel
	}
	nodeAt := func(viewModel *filetree.CommitFileTreeViewModel, internalPath string) *filetree.Node[models.CommitFile] {
		for _, node := range viewModel.GetAllItems() {
			if node.GetInternalPath() == internalPath {
				return node.Raw()
			}
		}
		t.Fatalf("no node at %q", internalPath)
		return nil
	}

	full := newViewModel(true)
	assert.NoError(t, patchBuilder.AddFileWhole("a/x.txt", ""))
	assert.NoError(t, patchBuilder.AddFileWhole("a/y.txt", ""))
	// All changed files of "a" are in the patch, but "a/b" also holds an unchanged file.
	assert.Equal(t, patch.WHOLE, commitFilePatchStatus(nodeAt(full, "./a"), full, patchBuilder))
	assert.Equal(t, patch.UNSELECTED, commitFilePatchStatus(nodeAt(full, "./a/b"), full, patchBuilder))
	assert.Equal(t, patch.UNSELECTED, commitFilePatchStatus(nodeAt(full, "./top.txt"), full, patchBuilder))
	assert.Equal(t, patch.WHOLE, commitFilePatchStatus(nodeAt(full, "./a/x.txt"), full, patchBuilder))

	// Only one of the changed files of "a" in the patch: that is a partial folder.
	patchBuilder.Reset()
	patchBuilder.Start("from", "to", false, false)
	assert.NoError(t, patchBuilder.AddFileWhole("a/x.txt", ""))
	assert.Equal(t, patch.PART, commitFilePatchStatus(nodeAt(full, "./a"), full, patchBuilder))
}

func TestMergeListIgnoresCustomPatchSelection(t *testing.T) {
	files := []*models.CommitFile{{Path: "dir/file", ChangeStatus: "MMM", MergeReview: true}}
	vm := filetree.NewCommitFileTreeViewModel(func() []*models.CommitFile { return files }, common.NewDummyCommon(), true)
	vm.SetRef(models.NewCommit(&utils.StringPool{}, models.NewCommitOpts{Hash: "to"}))
	vm.SetTree()
	builder := patch.NewPatchBuilder(utils.NewDummyLog(), func(string, string, bool, string, string) (string, error) { return "", nil }, nil)
	builder.Start("from", "to", false, false)
	assert.NoError(t, builder.AddFileWhole("dir/file", ""))
	for _, node := range vm.GetAllItems() {
		assert.Equal(t, patch.UNSELECTED, commitFilePatchStatus(node.Raw(), vm, builder))
	}
}

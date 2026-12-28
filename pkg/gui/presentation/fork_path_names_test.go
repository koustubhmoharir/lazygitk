package presentation

import (
	"testing"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/xo/terminfo"
)

// forceColours makes the styles write their escape codes, which they don't in a test that
// isn't run on a terminal.
func forceColours(t *testing.T) {
	t.Helper()
	previous := color.ForceSetColorLevel(terminfo.ColorLevelMillions)
	t.Cleanup(func() { color.ForceSetColorLevel(previous) })
}

func fileName(path string) string {
	return theme.Paths.File(path, theme.DefaultTextColor)
}

func folderName(path string) string {
	return theme.Paths.Folder(path, theme.DefaultTextColor)
}

// The names of the Files panel have the colours of paths, whatever is staged; the status
// letters and the folder arrows still show it.
func TestRenderFileTreeColours(t *testing.T) {
	forceColours(t)

	green, yellow, plain := style.FgGreen, style.FgYellow, theme.DefaultTextColor
	red := theme.UnstagedChangesColor
	unstaged := func(rest string) string { return plain.Sprint(" ") + red.Sprint("M") + plain.Sprint(" ") + rest }
	staged := func(letter string, rest string) string {
		return green.Sprint(letter) + green.Sprint(" ") + green.Sprint(" ") + rest
	}
	arrow := plain.Sprint(" → ")

	scenarios := []struct {
		name     string
		files    []*models.File
		expected []string
	}{
		{
			name:     "unstaged",
			files:    []*models.File{{Path: "a.go", ShortStatus: " M", HasUnstagedChanges: true}},
			expected: []string{unstaged(fileName("a.go"))},
		},
		{
			name:     "staged",
			files:    []*models.File{{Path: "a.go", ShortStatus: "M ", HasStagedChanges: true}},
			expected: []string{staged("M", fileName("a.go"))},
		},
		{
			name:     "partly staged",
			files:    []*models.File{{Path: "a.go", ShortStatus: "MM", HasStagedChanges: true, HasUnstagedChanges: true}},
			expected: []string{green.Sprint("M") + red.Sprint("M") + yellow.Sprint(" ") + fileName("a.go")},
		},
		{
			name:  "compressed folder row with a staged arrow",
			files: []*models.File{{Path: "pkg/gui/a.go", ShortStatus: "M ", HasStagedChanges: true}},
			expected: []string{
				green.Sprint("▼") + " " + plain.Sprint("pkg/") + folderName("gui"),
				"  " + staged("M", fileName("a.go")),
			},
		},
		{
			name:     "submodule",
			files:    []*models.File{{Path: "sub", ShortStatus: " M", HasUnstagedChanges: true}},
			expected: []string{unstaged(folderName("sub") + plain.Sprint(" (submodule)"))},
		},
		{
			name:     "plain directory",
			files:    []*models.File{{Path: "plain.d", ShortStatus: " M", HasUnstagedChanges: true, DirectoryKind: models.PlainDirectory}},
			expected: []string{unstaged(folderName("plain.d/"))},
		},
		{
			name: "rename inside a folder",
			// Another file, as the tree leaves out the folder of a lone file.
			files: []*models.File{
				{Path: "dir/new.go", PreviousPath: "dir/old.go", ShortStatus: "R ", HasStagedChanges: true},
				{Path: "z.go", ShortStatus: "M ", HasStagedChanges: true},
			},
			expected: []string{
				green.Sprint("▼") + " " + folderName("dir"),
				"  " + staged("R", fileName("old.go")+arrow+fileName("new.go")),
				staged("M", fileName("z.go")),
			},
		},
		{
			name: "rename across folders",
			// Another file, as the tree leaves out the folder of a lone file.
			files: []*models.File{
				{Path: "dir/new.go", PreviousPath: "other/old.go", ShortStatus: "R ", HasStagedChanges: true},
				{Path: "z.go", ShortStatus: "M ", HasStagedChanges: true},
			},
			expected: []string{
				green.Sprint("▼") + " " + folderName("dir"),
				"  " + staged("R", fileName("other/old.go")+arrow+fileName("new.go")),
				staged("M", fileName("z.go")),
			},
		},
		{
			name:     "a name that holds the arrow",
			files:    []*models.File{{Path: "v1.go → v2.md", ShortStatus: " M", HasUnstagedChanges: true}},
			expected: []string{unstaged(fileName("v1.go → v2.md"))},
		},
		{
			name:     "special characters",
			files:    []*models.File{{Path: "a\nb.go", ShortStatus: " M", HasUnstagedChanges: true}},
			expected: []string{unstaged(fileName(`a\nb.go`))},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			common := common.NewDummyCommon()
			common.UserConfig().Gui.ShowRootItemInFileTree = false
			viewModel := filetree.NewFileTree(func() []*models.File { return s.files }, common, true)
			viewModel.SetTree()
			submodules := []*models.SubmoduleConfig{{Name: "sub", Path: "sub"}}

			result := RenderFileTree(viewModel, submodules, false, false, &config.CustomIconsConfig{}, false, common.Tr)

			assert.Equal(t, s.expected, result)
		})
	}
}

// The names of a commit's files have the colours of paths, whatever is in the patch; the marks,
// the status letters and the folder arrows still show it.
func TestCommitFileLineColours(t *testing.T) {
	forceColours(t)

	green, yellow, plain := style.FgGreen, style.FgYellow, theme.DefaultTextColor
	files := []*models.CommitFile{
		{Path: "dir/a.go", ChangeStatus: "M"},
		{Path: "dir/new.go", PreviousPath: "dir/old.go", ChangeStatus: "R"},
		{Path: "dir/sub.d", ChangeStatus: "M"},
	}
	submodules := []*models.SubmoduleConfig{{Name: "sub", Path: "dir/sub.d"}}
	common := common.NewDummyCommon()
	common.UserConfig().Gui.ShowRootItemInFileTree = false
	viewModel := filetree.NewCommitFileTreeViewModel(func() []*models.CommitFile { return files }, common, true)
	viewModel.SetRef(models.NewCommit(&utils.StringPool{}, models.NewCommitOpts{Hash: "1234"}))
	viewModel.SetTree()
	line := func(internalPath string, status patch.PatchStatus) string {
		for _, node := range viewModel.GetAllItems() {
			if node.GetInternalPath() == internalPath {
				depth := 1
				if node.Raw().File == nil {
					depth = 0
				}
				return getCommitFileLine(false, depth, 0, node.Raw(), status, IsSubmoduleInCommit(node.Raw().File, submodules), false, &config.CustomIconsConfig{})
			}
		}
		t.Fatalf("no node at %q", internalPath)
		return ""
	}

	assert.Equal(t, green.Sprint("●")+" "+fileName("a.go"), line("dir/a.go", patch.WHOLE))
	assert.Equal(t, yellow.Sprint("◐")+" "+fileName("a.go"), line("dir/a.go", patch.PART))
	assert.Equal(t, getColorForChangeStatus("M").Sprint("M")+" "+fileName("a.go"), line("dir/a.go", patch.UNSELECTED))
	assert.Equal(t,
		green.Sprint("●")+" "+fileName("old.go")+plain.Sprint(" → ")+fileName("new.go"),
		line("dir/new.go", patch.WHOLE))
	assert.Equal(t, green.Sprint("●")+" "+folderName("sub.d"), line("dir/sub.d", patch.WHOLE))
	assert.Equal(t, yellow.Sprint("▼")+" "+folderName("dir"), line("dir", patch.PART))
}

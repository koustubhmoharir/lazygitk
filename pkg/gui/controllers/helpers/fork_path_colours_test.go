package helpers

import (
	"testing"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/samber/lo"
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

func fileLabel(path string) string {
	return theme.Paths.File(path, theme.DefaultTextColor)
}

func folderLabel(path string) string {
	return theme.Paths.Folder(path, theme.DefaultTextColor)
}

func TestRecentRepoColoursFolders(t *testing.T) {
	forceColours(t)

	helper := &ReposHelper{c: &HelperCommon{Common: common.NewDummyCommon()}}
	entry := recentRepoEntry{nameColumn: "repo", branchColumn: "main", dirColumn: "/srv/projects"}

	item := helper.recentRepoMenuItem(entry, recentRepoColumnWidths{name: 20, branch: 20, dir: 40})
	assert.Equal(t, folderLabel("repo"), item.LabelColumns[0])
	assert.Equal(t, folderLabel("/srv/projects"), item.LabelColumns[2])

	// The directory is styled after it is truncated, so the last part that is left is
	// coloured.
	entry.dirColumn = "/srv/a-long-directory/projects"
	item = helper.recentRepoMenuItem(entry, recentRepoColumnWidths{name: 20, branch: 20, dir: 22})
	assert.Equal(t, folderLabel("/srv/a-long…y/projects"), item.LabelColumns[2])
	assert.Contains(t, item.Tooltip, "/srv/a-long-directory/projects")
}

// filePathSuggestionUI is what making file path suggestions asks of the GUI. The files are
// stored by the test, so nothing is loaded.
type filePathSuggestionUI struct {
	types.IGuiCommon
	model *types.Model
}

func (u *filePathSuggestionUI) Model() *types.Model { return u.model }

func (u *filePathSuggestionUI) WithWaitingStatus(string, func(gocui.Task) error) error { return nil }

func TestFilePathSuggestionColours(t *testing.T) {
	forceColours(t)

	ui := &filePathSuggestionUI{model: &types.Model{
		Submodules: []*models.SubmoduleConfig{{Name: "sub", Path: "lib/sub"}},
	}}
	helper := NewSuggestionsHelper(&HelperCommon{Common: common.NewDummyCommon(), IGuiCommon: ui})
	helper.files.Store(newRepoPaths([]string{"lib/a.go", "lib/sub"}))

	suggestions := helper.GetFilePathSuggestionsFunc()("lib")

	labels := lo.SliceToMap(suggestions, func(s *types.Suggestion) (string, string) { return s.Value, s.StyleLabel(s.Label) })
	assert.Equal(t, map[string]string{
		"lib":      folderLabel("lib"),
		"lib/a.go": fileLabel("lib/a.go"),
		"lib/sub":  folderLabel("lib/sub"),
	}, labels)
}

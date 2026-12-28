package presentation

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/stretchr/testify/assert"
)

func TestSubmoduleNamesHaveTheFolderColour(t *testing.T) {
	forceColours(t)

	parent := &models.SubmoduleConfig{Name: "libs/outer"}
	nested := &models.SubmoduleConfig{Name: "inner", ParentModule: parent}

	assert.Equal(t,
		[][]string{
			{folderName("libs/outer")},
			{theme.DefaultTextColor.Sprint("  - ") + folderName("inner")},
		},
		GetSubmoduleListDisplayStrings([]*models.SubmoduleConfig{parent, nested}))
}

func TestWorktreeNamesHaveTheFolderColour(t *testing.T) {
	forceColours(t)

	tr := &i18n.TranslationSet{MissingWorktree: "(missing)"}

	assert.Equal(t, folderName("wt"), GetWorktreeDisplayString(tr, &models.Worktree{Name: "wt"})[1])
	assert.Equal(t, style.FgRed.Sprint("wt (missing)"),
		GetWorktreeDisplayString(tr, &models.Worktree{Name: "wt", IsPathMissing: true})[1])
}

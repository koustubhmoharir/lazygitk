package presentation

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
	"github.com/samber/lo"
)

// RemoteBranchNameColumn returns the column of GetRemoteBranchListDisplayStrings' rows that
// holds the name: after the icon, when icons are shown.
func RemoteBranchNameColumn() int {
	if icons.IsIconEnabled() {
		return 1
	}
	return 0
}

func GetRemoteBranchListDisplayStrings(branches []*models.RemoteBranch) [][]string {
	return lo.Map(branches, func(branch *models.RemoteBranch, _ int) []string {
		return getRemoteBranchDisplayStrings(branch)
	})
}

// getRemoteBranchDisplayStrings returns the display string of branch
func getRemoteBranchDisplayStrings(b *models.RemoteBranch) []string {
	textStyle := GetBranchTextStyle(b.Name)

	res := make([]string, 0, 2)
	if icons.IsIconEnabled() {
		res = append(res, textStyle.Sprint(icons.IconForRemoteBranch(b)))
	}
	res = append(res, textStyle.Sprint(b.Name))
	return res
}

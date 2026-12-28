package presentation

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/authors"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: displayCollapsedRow is displayCommit for a row of the simplified graph that
// stands for several commits (see models.Commit.Collapsed). Dots take the place of
// the hash, so that the selection and copied marks have something to colour. The
// other columns are blank but as wide as a commit's, because a column that is empty
// in every visible line is left out.
func displayCollapsedRow(
	common *common.Common,
	commit *models.Commit,
	hashColor style.TextStyle,
	willBeRebased bool,
	graphLine string,
	fullDescription bool,
	reservedWidths reservedColumnWidths,
) []string {
	blank := func(width int) string { return strings.Repeat(" ", width) }

	hashLength := common.UserConfig().Gui.CommitHashLength
	hashString := ""
	if dots := strings.Repeat("·", utils.StringWidth(getHashText(commit, hashLength))); dots != "" {
		hashString = hashColor.Sprint(dots)
	}

	iconString := ""
	if icons.IsIconEnabled() {
		iconString = blank(utils.StringWidth(icons.IconForCommit(commit)))
	}

	authorLength := common.UserConfig().Gui.CommitAuthorShortLength
	if fullDescription {
		authorLength = common.UserConfig().Gui.CommitAuthorLongLength
	}

	mark := ""
	if !willBeRebased {
		mark = style.FgYellow.Sprint("✓") + " "
	}

	return []string{
		iconString,
		utils.WithPadding(hashString, reservedWidths.hash, utils.AlignLeft),
		blank(reservedWidths.bisect),
		blank(reservedWidths.description),
		blank(reservedWidths.action),
		// The author is coloured, and its colour codes take up no width
		blank(utils.StringWidth(utils.Decolorise(authors.AuthorWithLength(commit.AuthorName, authorLength)))),
		graphLine + mark + style.AttrDim.Sprint(fmt.Sprintf(common.Tr.CollapsedCommitCount, commit.CollapsedCount)),
	}
}

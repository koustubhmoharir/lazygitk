package presentation

import (
	"strings"
	"testing"
	"time"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/graph"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestCollapsedRowDisplayStrings(t *testing.T) {
	hashPool := &utils.StringPool{}
	commit := func(hash string, parents ...string) *models.Commit {
		return models.NewCommit(hashPool, models.NewCommitOpts{
			Hash: hash, Name: "subject " + hash, AuthorName: "Jane Doe", Parents: parents,
		})
	}
	// m merges b into the line a1, a2, a3, which is collapsed
	a1, a3 := commit("a1", "a2"), commit("a3", "base")
	rows := []*models.Commit{
		commit("m", "a1", "b"),
		a1.Collapsed(a3, 3),
		commit("b", "base"),
		commit("base"),
	}

	cmn := common.NewDummyCommon()
	columns := GetCommitListDisplayStrings(
		cmn, rows, nil, "master", false, false, set.New[string](), "", "",
		"", "", time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), false, nil,
		0, len(rows), true, graph.BoxDrawingSymbols, git_commands.NewNullBisectInfo(),
	)
	lines, _ := utils.RenderDisplayStrings(columns, nil)
	for i, line := range lines {
		lines[i] = strings.TrimRight(utils.Decolorise(line), " ")
	}

	assert.Equal(t, []string{
		"m    JD ◎─╮ subject m",
		"··      ┊ │ 3 commits",
		"b    JD │ ○ subject b",
		"base JD ○─╯ subject base",
	}, lines)
}

package git_commands

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func TestGetLogCmdOfRange(t *testing.T) {
	loader := &CommitLoader{Common: common.NewDummyCommon(), cmd: oscommands.NewDummyCmdObjBuilder(oscommands.NewFakeRunner(t))}

	args := loader.getLogCmd(GetCommitsOptions{RefName: "newest", OldestCommit: "oldest"}).Args()

	assert.Equal(t, []string{"git", "log", "oldest^..newest"}, args[:3])
	assert.NotContains(t, args, "-300")
	assert.NotContains(t, args, "--all")
}

func TestStatusesOfRangeAreOverEveryRef(t *testing.T) {
	assert.Equal(t, "--all", GetCommitsOptions{RefName: "newest", OldestCommit: "oldest"}.statusRevision())
}

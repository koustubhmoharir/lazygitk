package git_commands

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func TestGetRefTips(t *testing.T) {
	root := initHistoricalRepo(t)
	light := branchPlacementTestCommit(t, root, "tracked", "1\n", "light")
	gitTest(t, root, "tag", "light")
	annotated := branchPlacementTestCommit(t, root, "tracked", "2\n", "annotated")
	gitTest(t, root, "tag", "-a", "annotated", "-m", "annotated")
	remote := branchPlacementTestCommit(t, root, "tracked", "3\n", "remote")
	gitTest(t, root, "update-ref", "refs/remotes/origin/main", remote)
	head := branchPlacementTestCommit(t, root, "tracked", "4\n", "head")
	gitTest(t, root, "update-ref", "refs/keep/only", light)
	gitTest(t, root, "config", "log.excludeDecoration", "refs/tags")

	builder := rootedTestBuilder{inner: oscommands.NewDummyOSCommand().Cmd, root: root}
	loader := &CommitLoader{Common: common.NewDummyCommon(), cmd: builder}
	tips, err := loader.GetRefTips()

	assert.NoError(t, err)
	// The order is that of the ref names
	assert.Equal(t, []string{head, remote, annotated, light}, tips)
}

package git_commands

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestUnmergedHeadCommitsAndHeadReaches(t *testing.T) {
	root := statusTestRepo(t)
	gitTest(t, root, "checkout", "-q", "feature")
	// master holds base, and feature holds base plus its own commit; other holds one commit that
	// HEAD does not reach.
	base := gitTest(t, root, "rev-parse", "master")
	other := gitTest(t, root, "rev-parse", "other")
	feature := gitTest(t, root, "rev-parse", "HEAD")

	osCommand := oscommands.NewDummyOSCommand()
	gitCommon := NewGitCommon(common.NewDummyCommon(), nil, rootedTestBuilder{inner: osCommand.Cmd, root: root}, osCommand, MockRepoPaths(root), nil, nil)
	commands := NewCommitCommands(gitCommon)

	commits, err := commands.UnmergedHeadCommits([]string{"refs/heads/master"})
	if assert.NoError(t, err) {
		assert.Equal(t, []*models.Commit{models.NewCommit(&utils.StringPool{}, models.NewCommitOpts{Hash: feature, Name: "feature commit"})}, commits)
	}

	// Without main refs, all of HEAD's history is listed, newest first.
	commits, err = commands.UnmergedHeadCommits(nil)
	if assert.NoError(t, err) {
		assert.Equal(t, []string{feature, base}, []string{commits[0].Hash(), commits[1].Hash()})
		assert.Len(t, commits, 2)
	}

	reached, err := commands.HeadReaches(base)
	assert.NoError(t, err)
	assert.True(t, reached)
	reached, err = commands.HeadReaches(other)
	assert.NoError(t, err)
	assert.False(t, reached)
	_, err = commands.HeadReaches("not-a-hash")
	assert.Error(t, err)
}

package git_commands

import (
	"slices"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

// A selection can hold more commits than a command line has room for, so their IDs go
// to stdin. These run real Git, which must treat them as it did as arguments.
func TestManyCommitHashesGoToStdin(t *testing.T) {
	// More than Linux takes in arguments, and far more than Windows does
	const count = 60_000

	root := initHistoricalRepo(t)
	base := branchPlacementTestCommit(t, root, "tracked", "base\n", "base")
	head := branchPlacementTestCommit(t, root, "tracked", "head\n", "head")
	missing := strings.Repeat("ab", 20)

	t.Run("existing hashes of a commit scope", func(t *testing.T) {
		loader := &CommitLoader{
			Common: common.NewDummyCommon(),
			cmd:    rootedTestBuilder{inner: oscommands.NewDummyOSCommand().Cmd, root: root},
		}
		hashes := append(slices.Repeat([]string{base}, count), missing, head, base)

		existing, err := loader.existingCommitScopeHashes(hashes)

		assert.NoError(t, err)
		assert.ElementsMatch(t, []string{base, head}, existing)

		existing, err = loader.existingCommitScopeHashes([]string{missing})
		assert.NoError(t, err)
		assert.Empty(t, existing)
	})

	t.Run("parents of history targets", func(t *testing.T) {
		commands, _ := historyTargetsCommands(t, root, nil)

		parents, err := commands.historyTargetParents(append(slices.Repeat([]string{head}, count), base))

		assert.NoError(t, err)
		// Only the commits given, not their history: --no-walk holds for stdin
		assert.Len(t, parents, 2)
		assert.Equal(t, []string{base}, parents[head])
		assert.Empty(t, parents[base])

		parents, err = commands.historyTargetParents([]string{head})
		assert.NoError(t, err)
		assert.Len(t, parents, 1)

		_, err = commands.historyTargetParents([]string{head, missing})
		assert.Error(t, err)
	})
}

func TestClassifySelectedCommitsSendsHashesToStdin(t *testing.T) {
	hash := strings.Repeat("ab", 20)
	runner := oscommands.NewFakeRunner(t).
		ExpectGitArgs([]string{"rev-list", "--no-walk", "--ignore-missing", "--stdin", "--"}, "", nil)
	commands := NewCommitCommands(buildGitCommon(commonDeps{runner: runner}))

	missing, _, err := commands.ClassifySelectedCommits([]string{hash})

	assert.NoError(t, err)
	assert.Equal(t, []string{hash}, missing)
	runner.CheckForMissingCalls()
}

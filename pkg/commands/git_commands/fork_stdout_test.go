package git_commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Git warns on stderr when a name could mean several refs, and still answers. The warning is not part of the
// answer.
func TestQueriesLeaveOutGitsWarnings(t *testing.T) {
	root, _, head := transactionHistory(t)
	gitTest(t, root, "tag", "same", head)
	gitTest(t, root, "branch", "same", head)
	t.Chdir(root)
	commands := &CommitCommands{GitCommon: transactionCommands(t, root).GitCommon}

	hash, err := commands.ResolveRefCommitHash("same")
	assert.NoError(t, err)
	assert.Equal(t, head, hash)

	header, err := commands.CommitHeader("same")
	assert.NoError(t, err)
	assert.Equal(t, head, header.Hash)
}

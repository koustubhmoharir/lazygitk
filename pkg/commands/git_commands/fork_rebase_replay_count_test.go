package git_commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCountCommitsAbove(t *testing.T) {
	root := initHistoricalRepo(t)
	base := branchPlacementTestCommit(t, root, "tracked", "base\n", "base")
	branchPlacementTestCommit(t, root, "tracked", "one\n", "one")
	branchPlacementTestCommit(t, root, "tracked", "two\n", "two")
	head := branchPlacementTestCommit(t, root, "tracked", "three\n", "three")

	commands := reachabilityTestCommands(t, root)

	count, err := commands.CountCommitsAbove(base)
	assert.NoError(t, err)
	assert.Equal(t, 3, count)

	count, err = commands.CountCommitsAbove(head)
	assert.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestCountCommitsAboveErrors(t *testing.T) {
	root := initHistoricalRepo(t)
	branchPlacementTestCommit(t, root, "tracked", "base\n", "base")
	commands := reachabilityTestCommands(t, root)

	_, err := commands.CountCommitsAbove("not-a-hash")
	assert.Error(t, err)

	missing := "0123456789012345678901234567890123456789"
	_, err = commands.CountCommitsAbove(missing)
	assert.Error(t, err)
}

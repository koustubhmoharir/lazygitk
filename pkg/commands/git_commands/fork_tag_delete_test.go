package git_commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// tagDeleteCommit makes a commit that only a side branch reaches, and then
// removes the branch, so that the commit is reachable from nothing.
func tagDeleteCommit(t *testing.T, root string) string {
	t.Helper()
	gitTest(t, root, "checkout", "-qb", "tag-side")
	commit := branchPlacementTestCommit(t, root, "tag-side-file", "side\n", "side")
	gitTest(t, root, "checkout", "-q", "master")
	gitTest(t, root, "branch", "-D", "tag-side")
	return commit
}

func tagDeleteCount(t *testing.T, root string, names ...string) int {
	t.Helper()
	count, err := NewTagCommands(transactionCommands(t, root).GitCommon).CountTagDeleteUnreachable(names)
	if err != nil {
		t.Fatal(err)
	}
	return count
}

func TestTagDeleteUnreachableCountsOnlyTheTagsCommits(t *testing.T) {
	root, _, _ := transactionHistory(t)
	commit := tagDeleteCommit(t, root)
	gitTest(t, root, "tag", "only-here", commit)
	assert.Equal(t, 1, tagDeleteCount(t, root, "only-here"))
}

func TestTagDeleteUnreachableKeptByBranchRemoteOrOtherTag(t *testing.T) {
	root, _, _ := transactionHistory(t)
	commit := tagDeleteCommit(t, root)
	gitTest(t, root, "tag", "first", commit)
	assert.Equal(t, 1, tagDeleteCount(t, root, "first"))

	gitTest(t, root, "tag", "second", commit)
	assert.Zero(t, tagDeleteCount(t, root, "first"), "another tag on the commit keeps it")

	gitTest(t, root, "tag", "-d", "second")
	gitTest(t, root, "update-ref", "refs/remotes/origin/feature", commit)
	assert.Zero(t, tagDeleteCount(t, root, "first"), "a remote-tracking branch keeps it")

	gitTest(t, root, "update-ref", "-d", "refs/remotes/origin/feature")
	gitTest(t, root, "branch", "kept", commit)
	assert.Zero(t, tagDeleteCount(t, root, "first"), "a local branch keeps it")
}

func TestTagDeleteUnreachableCountsTagsDeletedTogetherOnce(t *testing.T) {
	root, _, _ := transactionHistory(t)
	commit := tagDeleteCommit(t, root)
	gitTest(t, root, "tag", "one", commit)
	gitTest(t, root, "tag", "two", commit)
	assert.Equal(t, 1, tagDeleteCount(t, root, "one", "two"), "the commit is counted once")
	assert.Zero(t, tagDeleteCount(t, root, "one"), "the other tag still keeps it")
}

func TestTagDeleteUnreachableAnnotatedTag(t *testing.T) {
	root, _, _ := transactionHistory(t)
	commit := tagDeleteCommit(t, root)
	gitTest(t, root, "tag", "-a", "-m", "annotated", "annotated-only", commit)
	assert.Equal(t, 1, tagDeleteCount(t, root, "annotated-only"))

	gitTest(t, root, "branch", "kept", commit)
	assert.Zero(t, tagDeleteCount(t, root, "annotated-only"))
}

func TestTagDeleteUnreachableTagOfBlobOrTreeCountsNothing(t *testing.T) {
	root, _, _ := transactionHistory(t)
	blob := gitTest(t, root, "hash-object", "-w", "--stdin")
	gitTest(t, root, "tag", "blob-tag", blob)
	assert.Zero(t, tagDeleteCount(t, root, "blob-tag"))

	tree := gitTest(t, root, "write-tree")
	gitTest(t, root, "tag", "tree-tag", tree)
	assert.Zero(t, tagDeleteCount(t, root, "tree-tag"))
}

func TestTagDeleteUnreachableBranchWithSameNameAsTag(t *testing.T) {
	root, _, _ := transactionHistory(t)
	commit := tagDeleteCommit(t, root)
	gitTest(t, root, "tag", "same", commit)
	gitTest(t, root, "branch", "same", commit)
	assert.Zero(t, tagDeleteCount(t, root, "same"), "the branch refs/heads/same keeps the commit")

	gitTest(t, root, "branch", "-D", "same")
	gitTest(t, root, "branch", "same", "master")
	assert.Equal(t, 1, tagDeleteCount(t, root, "same"), "a branch of another commit with the name does not keep it")
}

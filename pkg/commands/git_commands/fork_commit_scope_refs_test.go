package git_commands

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

// scopeRefsTestRepo builds master with base, then branches feature and other each with a commit
// of their own. Tag v1 is annotated and points at feature.
func scopeRefsTestRepo(t *testing.T) string {
	t.Helper()
	root := initHistoricalRepo(t)
	gitTest(t, root, "symbolic-ref", "HEAD", "refs/heads/master")
	base := branchPlacementTestCommit(t, root, "tracked", "base\n", "base")
	gitTest(t, root, "checkout", "-q", "-b", "other", base)
	branchPlacementTestCommit(t, root, "tracked", "other\n", "other commit")
	gitTest(t, root, "checkout", "-q", "-b", "feature", base)
	branchPlacementTestCommit(t, root, "tracked", "feature\n", "feature commit")
	gitTest(t, root, "tag", "-a", "v1", "-m", "release", "feature")
	return root
}

// scopeRefsSubjects loads the commits of a scope of refs, with their ancestors, and returns
// their subjects.
func scopeRefsSubjects(t *testing.T, root string, refs ...string) []string {
	t.Helper()
	loader, mainBranches := statusTestLoader(t, root)
	commits, err := loader.GetCommits(GetCommitsOptions{
		RefName:      "HEAD",
		ScopeRefs:    refs,
		MainBranches: mainBranches,
		HashPool:     &utils.StringPool{},
	})
	if !assert.NoError(t, err) {
		return nil
	}
	subjects := []string{}
	for _, commit := range commits {
		subjects = append(subjects, commit.Name)
	}
	return subjects
}

func TestCommitScopeRefsShowsTheRefsCommitsWithTheirAncestors(t *testing.T) {
	root := scopeRefsTestRepo(t)

	// feature's ancestors are base and itself; other's are base and its own commit.
	assert.ElementsMatch(t, []string{"feature commit", "base"},
		scopeRefsSubjects(t, root, "refs/heads/feature"))
	assert.ElementsMatch(t, []string{"feature commit", "other commit", "base"},
		scopeRefsSubjects(t, root, "refs/heads/feature", "refs/heads/other"))
}

func TestCommitScopeRefsPeelsAnnotatedTags(t *testing.T) {
	root := scopeRefsTestRepo(t)

	assert.ElementsMatch(t, scopeRefsSubjects(t, root, "refs/heads/feature"),
		scopeRefsSubjects(t, root, "refs/tags/v1"))
}

func TestCommitScopeRefsLeavesOutMissingRefs(t *testing.T) {
	root := scopeRefsTestRepo(t)

	// A branch deleted since the scope was set shrinks the scope rather than failing the log.
	assert.ElementsMatch(t, scopeRefsSubjects(t, root, "refs/heads/feature"),
		scopeRefsSubjects(t, root, "refs/heads/feature", "refs/heads/gone"))
}

func TestCommitScopeRefsWithNoneLeftShowsNoCommits(t *testing.T) {
	root := scopeRefsTestRepo(t)

	assert.Empty(t, scopeRefsSubjects(t, root, "refs/heads/gone"))
}

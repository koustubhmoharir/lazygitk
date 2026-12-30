package git_commands

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// rebasedCommitsRepo has master at three commits, and a merge of a side branch
// on the top of the second one, so that a rebase of master onto the first commit
// replays four commits, one of them a merge.
func rebasedCommitsRepo(t *testing.T) (root, first string) {
	t.Helper()
	root, first, _ = transactionHistory(t)
	gitTest(t, root, "branch", "side", first)
	mergeFixtureCommit(t, root, "side", "side-one", "side\n", "side one")
	gitTest(t, root, "checkout", "-q", "master")
	writeTestFile(t, filepath.Join(root, "tracked"), []byte("three\n"), 0o644)
	gitTest(t, root, "commit", "-qam", "three")
	gitTest(t, root, "merge", "-q", "--no-ff", "-m", "merge side", "side")
	return root, first
}

// configureTracking makes master track origin/master, which is a remote-tracking
// branch in this repository, and points origin/master at the commit.
func configureTracking(t *testing.T, root, oid string) {
	t.Helper()
	gitTest(t, root, "remote", "add", "origin", root)
	gitTest(t, root, "config", "remote.origin.fetch", "+refs/heads/*:refs/remotes/origin/*")
	gitTest(t, root, "config", "branch.master.remote", "origin")
	gitTest(t, root, "config", "branch.master.merge", "refs/heads/master")
	gitTest(t, root, "update-ref", "refs/remotes/origin/master", oid)
}

func TestCountRebasedCommitsLinearAndMerges(t *testing.T) {
	root, first := rebasedCommitsRepo(t)
	commands := transactionCommands(t, root)
	counts, err := commands.CountRebasedCommits(first)
	if assert.NoError(t, err) {
		assert.Equal(t, RebasedCommits{Count: 4}, counts)
	}
	merges, err := commands.countRebasedMergeCommits(first)
	if assert.NoError(t, err) {
		assert.Equal(t, 1, merges)
	}
	counts, err = commands.CountRebasedCommits(gitTest(t, root, "rev-parse", "master^2"))
	if assert.NoError(t, err) {
		assert.Equal(t, 3, counts.Count, "commits of master that the side branch lacks")
	}
	counts, err = commands.CountRebasedCommits()
	if assert.NoError(t, err) {
		assert.Equal(t, 5, counts.Count, "without an exclusion, every commit of HEAD counts")
	}
}

func TestCountRebasedCommitsTrackingContainsNoneSomeAndAll(t *testing.T) {
	for _, tc := range []struct {
		name     string
		tracking func(t *testing.T, root string, first, second, third string)
		want     RebasedCommits
	}{
		{
			name: "none",
			tracking: func(t *testing.T, root string, first, second, third string) {
				configureTracking(t, root, first)
			},
			want: RebasedCommits{Count: 4, Published: 0, Tracking: "origin/master"},
		},
		{
			name: "some",
			tracking: func(t *testing.T, root string, first, second, third string) {
				configureTracking(t, root, second)
			},
			want: RebasedCommits{Count: 4, Published: 1, Tracking: "origin/master"},
		},
		{
			name: "all",
			tracking: func(t *testing.T, root string, first, second, third string) {
				configureTracking(t, root, "master")
			},
			want: RebasedCommits{Count: 4, Published: 4, Tracking: "origin/master"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, first := rebasedCommitsRepo(t)
			tc.tracking(t, root, first, gitTest(t, root, "rev-parse", "master~2"), gitTest(t, root, "rev-parse", "master~1"))
			counts, err := transactionCommands(t, root).CountRebasedCommits(first)
			if assert.NoError(t, err) {
				assert.Equal(t, tc.want, counts)
			}
		})
	}
}

func TestCountRebasedCommitsWithoutTrackingBranch(t *testing.T) {
	root, first := rebasedCommitsRepo(t)
	// A remote-tracking branch exists, but master does not track it.
	gitTest(t, root, "update-ref", "refs/remotes/origin/master", "master")
	counts, err := transactionCommands(t, root).CountRebasedCommits(first)
	if assert.NoError(t, err) {
		assert.Equal(t, RebasedCommits{Count: 4}, counts)
	}
}

func TestCountRebasedCommitsLocalTrackingIsNotPublished(t *testing.T) {
	root, first := rebasedCommitsRepo(t)
	gitTest(t, root, "config", "branch.master.remote", ".")
	gitTest(t, root, "config", "branch.master.merge", "refs/heads/side")
	counts, err := transactionCommands(t, root).CountRebasedCommits(first)
	if assert.NoError(t, err) {
		assert.Equal(t, RebasedCommits{Count: 4}, counts)
	}
}

func TestCountRebasedCommitsDetachedHead(t *testing.T) {
	root, first := rebasedCommitsRepo(t)
	configureTracking(t, root, first)
	gitTest(t, root, "checkout", "-q", "--detach", "master")
	counts, err := transactionCommands(t, root).CountRebasedCommits(first)
	if assert.NoError(t, err) {
		assert.Equal(t, RebasedCommits{Count: 4}, counts)
	}
}

func TestSelectedCommitRebasePlanCountsCommitsAndMerges(t *testing.T) {
	root, first := rebasedCommitsRepo(t)
	plan, err := selectedCommitRebaseCommands(t, root).PrepareSelectedCommitRebase(first, false)
	selectedRebaseRequireNoError(t, err)
	// first is an ancestor of master, so the rebase onto it is contained.
	assert.Equal(t, RebasedCommits{Count: 1, Published: 0, Tracking: "", Contained: true}, plan.Rebased())
	assert.True(t, plan.Contained())
	assert.Equal(t, 1, plan.MergeCommits())
}

func TestCountRebasedCommitsOntoReportsContainment(t *testing.T) {
	root, first := rebasedCommitsRepo(t)
	commands := transactionCommands(t, root)
	contained, err := commands.CountRebasedCommitsOnto(first)
	if assert.NoError(t, err) {
		assert.True(t, contained.Contained, "first is an ancestor of master")
		assert.Equal(t, 4, contained.Count)
	}
	// other is a commit that master does not contain.
	gitTest(t, root, "checkout", "-qb", "other", first)
	gitTest(t, root, "commit", "-q", "--allow-empty", "-m", "other")
	other := gitTest(t, root, "rev-parse", "HEAD")
	gitTest(t, root, "checkout", "-q", "master")
	notContained, err := commands.CountRebasedCommitsOnto(other)
	if assert.NoError(t, err) {
		assert.False(t, notContained.Contained)
		assert.Equal(t, 4, notContained.Count, "the commit that other has does not change what master replays")
	}
}

// The count of a single-line rebase must be the number of commits that Git rewrites.
func TestCountSingleLineRebaseMatchesGit(t *testing.T) {
	root, first := rebasedCommitsRepo(t)
	writeTestFile(t, filepath.Join(root, "tracked"), []byte("four\n"), 0o644)
	gitTest(t, root, "commit", "-qam", "four")
	old := gitTest(t, root, "rev-parse", "HEAD")
	configureTracking(t, root, gitTest(t, root, "rev-parse", "HEAD~1"))

	counts, err := transactionCommands(t, root).countSingleLineRebase(first)
	assert.NoError(t, err)

	gitTest(t, root, "rebase", "-q", "--no-fork-point", "--no-rebase-merges", first)
	rewritten := gitTest(t, root, "rev-list", "--count", "HEAD", "--not", old)
	// The commits on master stay; "side one" and "four" follow them. "side one" is on origin.
	assert.Equal(t, "2", rewritten)
	assert.Equal(t, RebasedCommits{Count: 2, Published: 1, Tracking: "origin/master", Contained: true}, counts)
}

// Without other commits beside the merged ones, only the merge commit goes away.
func TestCountSingleLineRebaseLeavesMergedLineAlone(t *testing.T) {
	root, _, _ := transactionHistory(t)
	base := gitTest(t, root, "rev-parse", "HEAD")
	gitTest(t, root, "branch", "side", base)
	mergeFixtureCommit(t, root, "side", "side-one", "side\n", "side one")
	gitTest(t, root, "checkout", "-q", "master")
	gitTest(t, root, "merge", "-q", "--no-ff", "-m", "merge side", "side")

	counts, err := transactionCommands(t, root).countSingleLineRebase(base)
	assert.NoError(t, err)
	assert.Equal(t, RebasedCommits{Contained: true}, counts)

	gitTest(t, root, "rebase", "-q", "--no-fork-point", "--no-rebase-merges", base)
	assert.Equal(t, gitTest(t, root, "rev-parse", "side"), gitTest(t, root, "rev-parse", "HEAD"))
}

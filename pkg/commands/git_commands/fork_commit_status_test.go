package git_commands

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

// statusTestRepo builds a repository where master (a main branch) holds base, HEAD is on
// feature with one commit of its own, and other has one commit that no main branch reaches.
// Without a remote, the rest is up to the test.
func statusTestRepo(t *testing.T) string {
	t.Helper()
	root := initHistoricalRepo(t)
	gitTest(t, root, "symbolic-ref", "HEAD", "refs/heads/master")
	base := branchPlacementTestCommit(t, root, "tracked", "base\n", "base")
	gitTest(t, root, "checkout", "-q", "-b", "other", base)
	branchPlacementTestCommit(t, root, "tracked", "other\n", "other commit")
	gitTest(t, root, "checkout", "-q", "-b", "feature", base)
	branchPlacementTestCommit(t, root, "tracked", "feature\n", "feature commit")
	return root
}

// statusTestLoader returns a loader on the real repository, and the main branches of it.
func statusTestLoader(t *testing.T, root string) (*CommitLoader, *MainBranches) {
	t.Helper()
	osCommand := oscommands.NewDummyOSCommand()
	cmn := common.NewDummyCommon()
	builder := rootedTestBuilder{inner: osCommand.Cmd, root: root}
	gitCommon := NewGitCommon(cmn, nil, builder, osCommand, MockRepoPaths(root), nil, nil)
	loader := NewCommitLoader(cmn, builder, func() models.WorkingTreeState { return models.WorkingTreeState{} }, gitCommon)
	return loader, NewMainBranches(cmn, builder)
}

// statusesBySubject loads the commits with opts and maps each commit's subject to its status.
func statusesBySubject(t *testing.T, root string, opts GetCommitsOptions) map[string]models.CommitStatus {
	t.Helper()
	loader, mainBranches := statusTestLoader(t, root)
	opts.MainBranches = mainBranches
	opts.HashPool = &utils.StringPool{}
	commits, err := loader.GetCommits(opts)
	if !assert.NoError(t, err) {
		return nil
	}
	statuses := map[string]models.CommitStatus{}
	for _, commit := range commits {
		statuses[commit.Name] = commit.Status
	}
	return statuses
}

func TestCommitStatusWholeGraphComputesStatusesOverEveryRef(t *testing.T) {
	scenarios := []struct {
		name     string
		setup    func(t *testing.T, root string)
		expected map[string]models.CommitStatus
	}{
		{
			name: "a commit only another branch reaches is unpushed when no remote-tracking ref reaches it",
			setup: func(t *testing.T, root string) {
				gitTest(t, root, "update-ref", "refs/remotes/origin/master", gitTest(t, root, "rev-parse", "master"))
			},
			expected: map[string]models.CommitStatus{
				"base":           models.StatusMerged,
				"other commit":   models.StatusUnpushed,
				"feature commit": models.StatusPushed, // no upstream: as a branch without one is shown
			},
		},
		{
			name: "a commit that a remote-tracking ref of its own reaches is pushed",
			setup: func(t *testing.T, root string) {
				gitTest(t, root, "update-ref", "refs/remotes/origin/master", gitTest(t, root, "rev-parse", "master"))
				gitTest(t, root, "update-ref", "refs/remotes/origin/other", gitTest(t, root, "rev-parse", "other"))
			},
			expected: map[string]models.CommitStatus{
				"base":           models.StatusMerged,
				"other commit":   models.StatusPushed,
				"feature commit": models.StatusPushed,
			},
		},
		{
			name: "the listed branch keeps its own rule: unpushed when its upstream does not reach it",
			setup: func(t *testing.T, root string) {
				gitTest(t, root, "update-ref", "refs/remotes/origin/master", gitTest(t, root, "rev-parse", "master"))
				gitTest(t, root, "update-ref", "refs/remotes/origin/feature", gitTest(t, root, "rev-parse", "master"))
				gitTest(t, root, "remote", "add", "origin", "https://example.invalid/origin.git")
				gitTest(t, root, "config", "branch.feature.remote", "origin")
				gitTest(t, root, "config", "branch.feature.merge", "refs/heads/feature")
			},
			expected: map[string]models.CommitStatus{
				"base":           models.StatusMerged,
				"other commit":   models.StatusUnpushed,
				"feature commit": models.StatusUnpushed,
			},
		},
		{
			name: "without any remote-tracking ref, commits of other branches are pushed as on a branch without upstream",
			setup: func(t *testing.T, root string) {
			},
			expected: map[string]models.CommitStatus{
				"base":           models.StatusMerged,
				"other commit":   models.StatusPushed,
				"feature commit": models.StatusPushed,
			},
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			root := statusTestRepo(t)
			s.setup(t, root)
			statuses := statusesBySubject(t, root, GetCommitsOptions{
				All:                true,
				RefName:            "HEAD",
				RefForPushedStatus: &models.Branch{Name: "feature"},
			})
			assert.Equal(t, s.expected, statuses)
		})
	}
}

func TestCommitStatusHeadOnlyListKeepsItsStatuses(t *testing.T) {
	root := statusTestRepo(t)
	gitTest(t, root, "update-ref", "refs/remotes/origin/master", gitTest(t, root, "rev-parse", "master"))
	statuses := statusesBySubject(t, root, GetCommitsOptions{
		RefName:            "HEAD",
		RefForPushedStatus: &models.Branch{Name: "feature"},
	})
	// The list walks HEAD only, so other's commit is not listed, and feature's commit (with no
	// upstream) is pushed as before.
	assert.Equal(t, map[string]models.CommitStatus{
		"base":           models.StatusMerged,
		"feature commit": models.StatusPushed,
	}, statuses)
}

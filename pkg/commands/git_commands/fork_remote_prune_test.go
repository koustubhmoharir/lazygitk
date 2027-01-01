package git_commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseRemotePruneDryRunTakesOnlyPruneLines(t *testing.T) {
	output := "Pruning origin\r\n" +
		"URL: /srv/repo.git\r\n" +
		" * [would prune] origin/feature/a\r\n" +
		"refs/remotes/origin/HEAD will become dangling after refs/remotes/origin/master is deleted\n" +
		" * [would prune] origin/keep/x/y\n" +
		" * [would prune] remotes/origin/ambiguous\n" +
		" * [pruned] origin/old\n"

	assert.Equal(t, []string{"origin/feature/a", "origin/keep/x/y", "remotes/origin/ambiguous"},
		parseRemotePruneDryRun(output))
}

func TestParseRemotePruneDryRunWithNothingToPrune(t *testing.T) {
	assert.Empty(t, parseRemotePruneDryRun("Pruning origin\nURL: /srv/repo.git\n"))
}

// remotePruneRepo makes a repository with one commit, which the remote-tracking
// branches of origin point to.
func remotePruneRepo(t *testing.T) (root string, first string, second string) {
	t.Helper()
	return transactionHistory(t)
}

func remotePruneCommands(t *testing.T, root string) *RemoteCommands {
	t.Helper()
	return NewRemoteCommands(transactionCommands(t, root).GitCommon)
}

func TestRemotePruneResolvesNamesToExistingRefs(t *testing.T) {
	root, _, commit := remotePruneRepo(t)
	gitTest(t, root, "update-ref", "refs/remotes/origin/feature/a", commit)
	gitTest(t, root, "update-ref", "refs/remotes/origin/keep/x/y", commit)
	gitTest(t, root, "update-ref", "refs/remotes/origin/ambiguous", commit)
	gitTest(t, root, "update-ref", "refs/heads/origin/ambiguous", commit)

	candidates, err := remotePruneCommands(t, root).resolveRemotePruneNames("origin", []string{
		"origin/feature/a",
		"origin/keep/x/y",
		"remotes/origin/ambiguous",
		"origin/missing",
		"upstream/feature/a",
	})
	noError(t, err)
	assert.Equal(t, []RemotePruneCandidate{
		{Ref: "refs/remotes/origin/ambiguous", OID: commit},
		{Ref: "refs/remotes/origin/feature/a", OID: commit},
		{Ref: "refs/remotes/origin/keep/x/y", OID: commit},
	}, candidates)
}

func TestRemotePruneDeletesListedRefs(t *testing.T) {
	root, _, commit := remotePruneRepo(t)
	gitTest(t, root, "update-ref", "refs/remotes/origin/feature/a", commit)
	gitTest(t, root, "update-ref", "refs/remotes/origin/keep/x/y", commit)
	gitTest(t, root, "update-ref", "refs/remotes/origin/feature/b", commit)
	gitTest(t, root, "branch", "kept", commit)
	candidates := []RemotePruneCandidate{
		{Ref: "refs/remotes/origin/feature/a", OID: commit},
		{Ref: "refs/remotes/origin/keep/x/y", OID: commit},
	}

	noError(t, remotePruneCommands(t, root).DeleteRemotePruneCandidates(candidates))

	assert.Empty(t, gitTest(t, root, "for-each-ref", "refs/remotes/origin/feature/a"))
	assert.Empty(t, gitTest(t, root, "for-each-ref", "refs/remotes/origin/keep/x/y"))
	assert.Equal(t, commit, gitTest(t, root, "rev-parse", "refs/remotes/origin/feature/b"), "a branch that is not listed stays")
	assert.Equal(t, commit, gitTest(t, root, "rev-parse", "refs/heads/kept"), "local branches stay")
}

func TestRemotePruneRefusesWhenARefMoved(t *testing.T) {
	root, first, second := remotePruneRepo(t)
	gitTest(t, root, "update-ref", "refs/remotes/origin/feature/a", first)
	gitTest(t, root, "update-ref", "refs/remotes/origin/feature/b", first)
	candidates := []RemotePruneCandidate{
		{Ref: "refs/remotes/origin/feature/a", OID: first},
		{Ref: "refs/remotes/origin/feature/b", OID: first},
	}
	// The second branch is fetched again after the question was asked.
	gitTest(t, root, "update-ref", "refs/remotes/origin/feature/b", second)

	assert.Error(t, remotePruneCommands(t, root).DeleteRemotePruneCandidates(candidates))

	assert.Equal(t, first, gitTest(t, root, "rev-parse", "refs/remotes/origin/feature/a"), "nothing is removed")
	assert.Equal(t, second, gitTest(t, root, "rev-parse", "refs/remotes/origin/feature/b"), "the moved branch stays")
}

func TestRemotePruneOfTheRemoteHeadBranch(t *testing.T) {
	root, _, commit := remotePruneRepo(t)
	gitTest(t, root, "update-ref", "refs/remotes/origin/master", commit)
	gitTest(t, root, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/master")

	candidates, err := remotePruneCommands(t, root).resolveRemotePruneNames("origin", []string{"origin/master"})
	noError(t, err)
	noError(t, remotePruneCommands(t, root).DeleteRemotePruneCandidates(candidates))

	// As Git's own prune does, the symbolic ref is left pointing at nothing.
	assert.Empty(t, gitTest(t, root, "for-each-ref", "refs/remotes/origin/master"))
	assert.Equal(t, "refs/remotes/origin/master", gitTest(t, root, "symbolic-ref", "refs/remotes/origin/HEAD"))
}

func TestRemotePruneCountsCommitsOnlyTheListedBranchesKeep(t *testing.T) {
	root, _, second := remotePruneRepo(t)
	// This commit is reached by nothing once its side branch is deleted, so only
	// the listed remote-tracking branch keeps it.
	onlyHere := tagDeleteCommit(t, root)
	gitTest(t, root, "update-ref", "refs/remotes/origin/feature/a", onlyHere)
	candidates := []RemotePruneCandidate{{Ref: "refs/remotes/origin/feature/a", OID: onlyHere}}

	count, err := remotePruneCommands(t, root).CountRemotePruneUnreachable(candidates)
	noError(t, err)
	assert.Equal(t, 1, count, "the commit that only the listed branch reaches")

	// The second commit is also on master, so pruning a branch at it loses nothing.
	candidates = []RemotePruneCandidate{{Ref: "refs/remotes/origin/feature/a", OID: second}}
	count, err = remotePruneCommands(t, root).CountRemotePruneUnreachable(candidates)
	noError(t, err)
	assert.Zero(t, count, "master keeps the second commit")
}

func noError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

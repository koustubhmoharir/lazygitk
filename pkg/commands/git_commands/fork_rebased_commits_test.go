package git_commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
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

// separateFilesRepo is like rebasedCommitsRepo, but every commit changes its own
// file, so that a drop of the second commit replays without conflicts.
func separateFilesRepo(t *testing.T) (root, first string) {
	t.Helper()
	root, first, _ = transactionHistory(t)
	gitTest(t, root, "branch", "side", first)
	branchPlacementTestCommit(t, root, "second.txt", "second\n", "second")
	branchPlacementTestCommit(t, root, "third.txt", "third\n", "third")
	gitTest(t, root, "checkout", "-q", "side")
	branchPlacementTestCommit(t, root, "side.txt", "side\n", "side one")
	gitTest(t, root, "checkout", "-q", "master")
	gitTest(t, root, "merge", "-q", "--no-ff", "-m", "merge side", "side")
	return root, first
}

// rewrittenDropEditor makes the first pick of a rebase with --rebase-merges a drop
// of the commit, by its short ID.
func rewrittenDropEditor(t *testing.T, short string) string {
	t.Helper()
	editor := filepath.Join(t.TempDir(), "drop-editor.sh")
	script := "#!/bin/sh\nset -eu\nsed -i \"s/^pick " + short + " /drop " + short + " /\" \"$1\"\n"
	if err := os.WriteFile(editor, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return editor
}

// TestCountRewrittenCommitsMatchesRebaseMerges drops the second commit of a history
// with a merged side branch, and checks the count against the commits that a real
// interactive rebase with --rebase-merges creates.
func TestCountRewrittenCommitsMatchesRebaseMerges(t *testing.T) {
	root, first := separateFilesRepo(t)
	second := gitTest(t, root, "rev-parse", "HEAD~2")
	old := gitTest(t, root, "rev-parse", "HEAD")

	counts, err := transactionCommands(t, root).CountRewrittenCommits([]string{second})
	if assert.NoError(t, err) {
		assert.Equal(t, withoutKept(RewrittenCommits{Others: 2, Count: 3}), withoutKept(counts), "third and the merge are rewritten; side-one is not")
	}

	rebase := exec.Command("git", "rebase", "-q", "-i", "--rebase-merges", "--no-fork-point", first)
	rebase.Dir = root
	rebase.Env = append(os.Environ(), "GIT_SEQUENCE_EDITOR="+rewrittenDropEditor(t, second[:7]))
	if output, err := rebase.CombinedOutput(); err != nil {
		t.Fatalf("rebase: %v\n%s", err, output)
	}
	created := gitTest(t, root, "rev-list", "--count", "HEAD", "--not", old)
	assert.Equal(t, strconv.Itoa(counts.Others), created, "commits created by the rebase")
}

// withoutKept clears the parents that stay, for comparisons of the other counts.
func withoutKept(counts RewrittenCommits) RewrittenCommits {
	counts.keptParents = nil
	return counts
}

func TestCountRewrittenCommitsPublishedCountsChangedAndRewritten(t *testing.T) {
	root, _ := separateFilesRepo(t)
	second := gitTest(t, root, "rev-parse", "HEAD~2")
	third := gitTest(t, root, "rev-parse", "HEAD~1")
	merge := gitTest(t, root, "rev-parse", "HEAD")
	commands := transactionCommands(t, root)

	configureTracking(t, root, merge)
	counts, err := commands.CountRewrittenCommits([]string{second})
	if assert.NoError(t, err) {
		assert.Equal(t, withoutKept(RewrittenCommits{Others: 2, Count: 3, Published: 3, Tracking: "origin/master"}), withoutKept(counts))
	}

	gitTest(t, root, "update-ref", "refs/remotes/origin/master", second)
	counts, err = commands.CountRewrittenCommits([]string{second})
	if assert.NoError(t, err) {
		assert.Equal(t, withoutKept(RewrittenCommits{Others: 2, Count: 3, Published: 1, Tracking: "origin/master"}), withoutKept(counts), "only the dropped commit is on origin")
	}
	assert.Equal(t, RebasedCommits{Count: 3, Published: 1, Tracking: "origin/master"}, counts.Pushed())

	gitTest(t, root, "update-ref", "refs/remotes/origin/master", third)
	counts, err = commands.CountRewrittenCommits([]string{second, third})
	if assert.NoError(t, err) {
		assert.Equal(t, 2, counts.Published, "second and third are on origin and both are changed")
		assert.Equal(t, 3, counts.Count, "the merge is the only rewritten commit beside the two")
	}
}

func TestCountRewrittenCommitsWithoutDescendantsOrTracking(t *testing.T) {
	root, _ := rebasedCommitsRepo(t)
	merge := gitTest(t, root, "rev-parse", "HEAD")
	counts, err := transactionCommands(t, root).CountRewrittenCommits([]string{merge})
	if assert.NoError(t, err) {
		assert.Equal(t, withoutKept(RewrittenCommits{Count: 1}), withoutKept(counts), "the newest commit has nothing after it, and there is no tracking branch")
	}
}

func TestCountRewrittenCommitsOfSeveralSelectedCommits(t *testing.T) {
	root, _ := rebasedCommitsRepo(t)
	second := gitTest(t, root, "rev-parse", "HEAD~2")
	third := gitTest(t, root, "rev-parse", "HEAD~1")
	counts, err := transactionCommands(t, root).CountRewrittenCommits([]string{second, third})
	if assert.NoError(t, err) {
		assert.Equal(t, withoutKept(RewrittenCommits{Others: 1, Count: 3}), withoutKept(counts), "the merge is rewritten; the selected commits are not counted twice")
	}
}

// Merging a commit's line brings in its commits; the merge itself is not one of them.
func TestCountMergedCommitsOfTwoAndOctopusMerges(t *testing.T) {
	root, first := rebasedCommitsRepo(t)
	gitTest(t, root, "checkout", "-qb", "octo-a", first)
	branchPlacementTestCommit(t, root, "octo-a-file", "a\n", "octo a")
	gitTest(t, root, "checkout", "-qb", "octo-b", first)
	branchPlacementTestCommit(t, root, "octo-b-file", "b\n", "octo b")
	gitTest(t, root, "checkout", "-q", "master")

	commands := transactionCommands(t, root)
	merge := gitTest(t, root, "rev-parse", "HEAD")
	counts, err := commands.CountMergedCommits(merge, RewrittenCommits{})
	if assert.NoError(t, err) {
		assert.Equal(t, MergedCommits{Count: 1, Leaving: 1, Tip: gitTest(t, root, "rev-parse", "side")}, counts)
	}

	gitTest(t, root, "merge", "-q", "--no-ff", "-m", "octopus", "octo-a", "octo-b")
	octopus := gitTest(t, root, "rev-parse", "HEAD")
	counts, err = commands.CountMergedCommits(octopus, RewrittenCommits{})
	if assert.NoError(t, err) {
		assert.Equal(t, MergedCommits{Count: 2, Leaving: 2}, counts, "an octopus merge names no single tip")
	}

	counts, err = commands.CountMergedCommits(gitTest(t, root, "rev-parse", "HEAD~2"), RewrittenCommits{})
	if assert.NoError(t, err) {
		assert.Equal(t, MergedCommits{}, counts, "an ordinary commit merged nothing")
	}
}

// rewrittenDeleteMergeEditor makes a rebase with --rebase-merges drop a merge, by
// deleting its merge line from the todo list, as lazygit does.
func rewrittenDeleteMergeEditor(t *testing.T, short string) string {
	t.Helper()
	editor := filepath.Join(t.TempDir(), "delete-merge-editor.sh")
	script := "#!/bin/sh\nset -eu\nsed -i \"/^merge -C " + short + " /d\" \"$1\"\n"
	if err := os.WriteFile(editor, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return editor
}

// mergeDropCases builds histories where dropping the merge at HEAD~2 (M1) of a
// side branch leaves all, none, or some of the commits that it merged.
func mergeDropCases(t *testing.T) map[string]struct {
	root, base, merge string
	leaving, total    int
} {
	t.Helper()
	cases := map[string]struct {
		root, base, merge string
		leaving, total    int
	}{}

	// All leave: one merged commit, nothing else reaches it.
	root, _ := separateFilesRepo(t)
	cases["all"] = struct {
		root, base, merge string
		leaving, total    int
	}{root, gitTest(t, root, "rev-parse", "HEAD~3"), gitTest(t, root, "rev-parse", "HEAD"), 1, 1}

	// None leave: a later merge of the same side branch brings the commits again.
	root, first, _ := transactionHistory(t)
	gitTest(t, root, "branch", "side", first)
	gitTest(t, root, "checkout", "-q", "side")
	branchPlacementTestCommit(t, root, "s1.txt", "s1\n", "side one")
	gitTest(t, root, "checkout", "-q", "master")
	gitTest(t, root, "merge", "-q", "--no-ff", "-m", "merge one", "side")
	merge1 := gitTest(t, root, "rev-parse", "HEAD")
	branchPlacementTestCommit(t, root, "after.txt", "after\n", "after one")
	gitTest(t, root, "checkout", "-q", "side")
	branchPlacementTestCommit(t, root, "s2.txt", "s2\n", "side two")
	gitTest(t, root, "checkout", "-q", "master")
	gitTest(t, root, "merge", "-q", "--no-ff", "-m", "merge two", "side")
	cases["none"] = struct {
		root, base, merge string
		leaving, total    int
	}{root, first, merge1, 0, 1}

	// Some leave: the second commit of the side branch leaves, the first stays
	// because a later merge brings in a branch that starts at it.
	root, first, _ = transactionHistory(t)
	gitTest(t, root, "branch", "side", first)
	gitTest(t, root, "checkout", "-q", "side")
	branchPlacementTestCommit(t, root, "s1.txt", "s1\n", "side one")
	s1 := gitTest(t, root, "rev-parse", "HEAD")
	branchPlacementTestCommit(t, root, "s2.txt", "s2\n", "side two")
	gitTest(t, root, "checkout", "-q", "master")
	gitTest(t, root, "merge", "-q", "--no-ff", "-m", "merge side", "side")
	merge1 = gitTest(t, root, "rev-parse", "HEAD")
	gitTest(t, root, "branch", "twig", s1)
	gitTest(t, root, "checkout", "-q", "twig")
	branchPlacementTestCommit(t, root, "t1.txt", "t1\n", "twig one")
	gitTest(t, root, "checkout", "-q", "master")
	branchPlacementTestCommit(t, root, "after.txt", "after\n", "after one")
	gitTest(t, root, "merge", "-q", "--no-ff", "-m", "merge twig", "twig")
	cases["some"] = struct {
		root, base, merge string
		leaving, total    int
	}{root, first, merge1, 1, 2}
	return cases
}

// leavingByRebase drops the merge with a real interactive rebase and counts the
// commits it merged that the rebased branch no longer reaches.
func leavingByRebase(t *testing.T, root, base, merge string) int {
	t.Helper()
	rebase := exec.Command("git", "rebase", "-q", "-i", "--rebase-merges", "--no-fork-point", base)
	rebase.Dir = root
	rebase.Env = append(os.Environ(), "GIT_SEQUENCE_EDITOR="+rewrittenDeleteMergeEditor(t, merge[:7]))
	if output, err := rebase.CombinedOutput(); err != nil {
		t.Fatalf("rebase: %v\n%s", err, output)
	}
	// The merged commits are those of the merge that its first parent does not reach.
	leaving := gitTest(t, root, "rev-list", merge, "--not", merge+"^1", "HEAD")
	return len(strings.Fields(leaving)) - 1 // the merge commit itself is not in HEAD either
}

// TestCountMergedCommitsLeavingMatchesRebase checks the leaving count against what a
// real rebase with --rebase-merges does when it drops the merge.
func TestCountMergedCommitsLeavingMatchesRebase(t *testing.T) {
	for name, tc := range mergeDropCases(t) {
		t.Run(name, func(t *testing.T) {
			commands := transactionCommands(t, tc.root)
			counts, err := commands.CountRewrittenCommits([]string{tc.merge})
			if !assert.NoError(t, err) {
				return
			}
			merged, err := commands.CountMergedCommits(tc.merge, counts)
			if !assert.NoError(t, err) {
				return
			}
			assert.Equal(t, tc.total, merged.Count, "merged commits")
			assert.Equal(t, tc.leaving, merged.Leaving, "merged commits that leave with the merge")
			assert.Equal(t, tc.leaving, leavingByRebase(t, tc.root, tc.base, tc.merge), "what the rebase drops")
		})
	}
}

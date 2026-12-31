package git_commands

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// resetFactsRepo has master at main1 and branch side with two commits after base.
// side's first commit changes the file that master changed too, so picking or merging
// it conflicts; side's second commit adds g, which applies cleanly.
func resetFactsRepo(t *testing.T) (root, base, side string) {
	t.Helper()
	root = initHistoricalRepo(t)
	writeTestFile(t, filepath.Join(root, "f"), []byte("l1\nl2\nl3\n"), 0o644)
	gitTest(t, root, "add", "f")
	gitTest(t, root, "commit", "-qm", "base")
	base = gitTest(t, root, "rev-parse", "HEAD")
	gitTest(t, root, "checkout", "-qb", "side")
	writeTestFile(t, filepath.Join(root, "f"), []byte("side1\nl2\nl3\n"), 0o644)
	gitTest(t, root, "commit", "-qam", "side1")
	writeTestFile(t, filepath.Join(root, "g"), []byte("side2\n"), 0o644)
	gitTest(t, root, "add", "g")
	gitTest(t, root, "commit", "-qm", "side2")
	side = gitTest(t, root, "rev-parse", "HEAD")
	gitTest(t, root, "checkout", "-q", "master")
	writeTestFile(t, filepath.Join(root, "f"), []byte("main1\nl2\nl3\n"), 0o644)
	gitTest(t, root, "commit", "-qam", "main1")
	return root, base, side
}

func resetFactsOf(t *testing.T, root, ref string) ResetFacts {
	t.Helper()
	commands, target := branchActionResetTarget(t, root, ref, gitTest(t, root, "rev-parse", ref))
	facts, err := commands.ResetFactsFor(target)
	resetNoError(t, err)
	return facts
}

func TestResetFactsUnreachableCommitsCountOnlyWhatNoBranchKeeps(t *testing.T) {
	root, _, _ := resetFactsRepo(t)
	// topic has two commits that no other branch reaches; main has none of them.
	gitTest(t, root, "checkout", "-qb", "topic")
	writeTestFile(t, filepath.Join(root, "t1"), []byte("t1\n"), 0o644)
	gitTest(t, root, "add", "t1")
	gitTest(t, root, "commit", "-qm", "t1")
	writeTestFile(t, filepath.Join(root, "t2"), []byte("t2\n"), 0o644)
	gitTest(t, root, "add", "t2")
	gitTest(t, root, "commit", "-qm", "t2")
	topicTip := gitTest(t, root, "rev-parse", "HEAD")
	gitTest(t, root, "checkout", "-q", "master")

	t.Run("a branch reset away from unique commits counts them", func(t *testing.T) {
		gitTest(t, root, "checkout", "-q", "topic")
		commands, target := branchActionResetTarget(t, root, "refs/heads/master", gitTest(t, root, "rev-parse", "master"))
		facts, err := commands.ResetFactsFor(target)
		resetNoError(t, err)
		assert.Equal(t, 2, facts.Unreachable)
	})

	t.Run("a commit that another branch keeps is not counted", func(t *testing.T) {
		gitTest(t, root, "branch", "keeper", topicTip)
		gitTest(t, root, "checkout", "-q", "topic")
		facts := resetFactsOf(t, root, "refs/heads/master")
		assert.Equal(t, 0, facts.Unreachable)
		gitTest(t, root, "branch", "-q", "-D", "keeper")
	})

	t.Run("a detached HEAD counts its own unique commits", func(t *testing.T) {
		// No branch may keep the commits: topic is deleted for this case and made again after.
		gitTest(t, root, "checkout", "-q", "--detach", topicTip)
		gitTest(t, root, "branch", "-q", "-D", "topic")
		facts := resetFactsOf(t, root, "refs/heads/master")
		assert.Equal(t, 2, facts.Unreachable)
		gitTest(t, root, "branch", "topic", topicTip)
	})

	t.Run("resetting to the commit HEAD is at counts nothing", func(t *testing.T) {
		gitTest(t, root, "checkout", "-q", "topic")
		facts := resetFactsOf(t, root, "refs/heads/topic")
		assert.Equal(t, 0, facts.Unreachable)
	})
}

func TestResetFactsReadTheOperationGitSeesAndWhatItRefuses(t *testing.T) {
	type expectation struct {
		operation, softRefused string
		softEnds               bool
	}
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, root string)
		want  expectation
	}{
		{
			name: "no operation",
			setup: func(t *testing.T, root string) {
			},
			want: expectation{},
		},
		{
			name: "a conflicted merge",
			setup: func(t *testing.T, root string) {
				_, _ = gitTestRun(root, "merge", "-q", "side")
			},
			want: expectation{operation: "merge", softRefused: "merge"},
		},
		{
			name: "a clean merge that is not yet committed is still a merge",
			setup: func(t *testing.T, root string) {
				gitTest(t, root, "checkout", "-qb", "clean", "HEAD~1")
				writeTestFile(t, filepath.Join(root, "c"), []byte("c\n"), 0o644)
				gitTest(t, root, "add", "c")
				gitTest(t, root, "commit", "-qm", "clean")
				gitTest(t, root, "checkout", "-q", "master")
				gitTest(t, root, "merge", "--no-commit", "-q", "clean")
			},
			want: expectation{operation: "merge", softRefused: "merge"},
		},
		{
			name: "a single conflicted cherry-pick",
			setup: func(t *testing.T, root string) {
				_, _ = gitTestRun(root, "cherry-pick", "side~1")
			},
			want: expectation{operation: "cherry-pick", softRefused: "conflicts"},
		},
		{
			name: "a resolved single cherry-pick, which soft ends",
			setup: func(t *testing.T, root string) {
				_, _ = gitTestRun(root, "cherry-pick", "side~1")
				writeTestFile(t, filepath.Join(root, "f"), []byte("resolved\nl2\nl3\n"), 0o644)
				gitTest(t, root, "add", "f")
			},
			want: expectation{operation: "cherry-pick", softEnds: true},
		},
		{
			name: "a cherry-pick with a pick still to make, which no reset ends",
			setup: func(t *testing.T, root string) {
				_, _ = gitTestRun(root, "cherry-pick", "side~2..side")
			},
			want: expectation{softRefused: "conflicts"},
		},
		{
			name: "a single conflicted revert",
			setup: func(t *testing.T, root string) {
				gitTest(t, root, "checkout", "-q", "side")
				gitTest(t, root, "checkout", "-q", "master")
				_, _ = gitTestRun(root, "revert", "--no-edit", "side~1")
			},
			want: expectation{operation: "revert", softRefused: "conflicts"},
		},
		{
			name: "a rebase with conflicts is not a reset's to end",
			setup: func(t *testing.T, root string) {
				gitTest(t, root, "checkout", "-q", "side")
				_, _ = gitTestRun(root, "rebase", "master")
			},
			want: expectation{softRefused: "conflicts"},
		},
		{
			name: "conflicts without an operation",
			setup: func(t *testing.T, root string) {
				writeTestFile(t, filepath.Join(root, "f"), []byte("stashed\nl2\nl3\n"), 0o644)
				gitTest(t, root, "stash", "-q")
				writeTestFile(t, filepath.Join(root, "f"), []byte("other\nl2\nl3\n"), 0o644)
				gitTest(t, root, "commit", "-qam", "other")
				_, _ = gitTestRun(root, "stash", "pop")
			},
			want: expectation{softRefused: "conflicts"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, _, _ := resetFactsRepo(t)
			tc.setup(t, root)
			facts := resetFactsOf(t, root, "refs/heads/side")
			assert.Equal(t, tc.want.operation, facts.Operation, "operation")
			assert.Equal(t, tc.want.softRefused, facts.SoftRefused, "soft refusal")
			assert.Equal(t, tc.want.softEnds, facts.SoftEnds, "soft ends")
			assert.Equal(t, tc.want.operation, facts.Ends("mixed"), "mixed ends")
			assert.Equal(t, tc.want.operation, facts.Ends("hard"), "hard ends")
			softWant := ""
			if tc.want.softEnds {
				softWant = tc.want.operation
			}
			assert.Equal(t, softWant, facts.Ends("soft"), "soft ends the operation")
		})
	}
}

// gitTestRun runs git and returns its output and error, for commands that Git expects to stop.
func gitTestRun(root string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func TestResetFactsTrackedStagedAndSequencer(t *testing.T) {
	root, _, _ := resetFactsRepo(t)
	writeTestFile(t, filepath.Join(root, "untracked"), []byte("u\n"), 0o644)
	facts := resetFactsOf(t, root, "refs/heads/side")
	assert.False(t, facts.TrackedChanges, "untracked files are not tracked changes")
	assert.False(t, facts.StagedChanges)

	writeTestFile(t, filepath.Join(root, "f"), []byte("worked\nl2\nl3\n"), 0o644)
	facts = resetFactsOf(t, root, "refs/heads/side")
	assert.True(t, facts.TrackedChanges)
	assert.False(t, facts.StagedChanges)

	gitTest(t, root, "add", "f")
	facts = resetFactsOf(t, root, "refs/heads/side")
	assert.True(t, facts.TrackedChanges)
	assert.True(t, facts.StagedChanges)

	// Git refuses a sequence in the todo without a pick; a pick that is left after
	// the current one is what keeps the operation in progress.
	todo := filepath.Join(root, ".git", "sequencer", "todo")
	assert.NoError(t, os.MkdirAll(filepath.Dir(todo), 0o755))
	assert.NoError(t, os.WriteFile(todo, []byte("pick aaaaaaa one\npick bbbbbbb two\n"), 0o644))
	assert.NoError(t, os.WriteFile(filepath.Join(root, ".git", "CHERRY_PICK_HEAD"), []byte(gitTest(t, root, "rev-parse", "HEAD")+"\n"), 0o644))
	facts = resetFactsOf(t, root, "refs/heads/side")
	assert.Equal(t, "", facts.Operation, "a pick is still to be made after the current one")
	assert.NoError(t, os.WriteFile(todo, []byte("pick aaaaaaa one\n"), 0o644))
	facts = resetFactsOf(t, root, "refs/heads/side")
	assert.Equal(t, "cherry-pick", facts.Operation)
}

func TestResetFactsChangedForAskedFacts(t *testing.T) {
	for _, tc := range []struct {
		name  string
		asked ResetFacts
		fresh ResetFacts
		mode  string
		want  bool
	}{
		{name: "same facts", asked: ResetFacts{Unreachable: 2}, fresh: ResetFacts{Unreachable: 2}, mode: "soft"},
		{name: "fewer unreachable commits are not a change", asked: ResetFacts{Unreachable: 2}, fresh: ResetFacts{Unreachable: 1}, mode: "hard"},
		{name: "more unreachable commits are", asked: ResetFacts{Unreachable: 2}, fresh: ResetFacts{Unreachable: 3}, mode: "mixed", want: true},
		{name: "tracked changes that appeared for a hard reset", fresh: ResetFacts{TrackedChanges: true}, mode: "hard", want: true},
		{name: "tracked changes that appeared for a mixed reset are not asked about", fresh: ResetFacts{TrackedChanges: true}, mode: "mixed"},
		{name: "tracked changes that went away", asked: ResetFacts{TrackedChanges: true}, mode: "hard"},
		{name: "a merge that started", fresh: ResetFacts{Operation: "merge", SoftRefused: "merge"}, mode: "mixed", want: true},
		{name: "a merge that ended", asked: ResetFacts{Operation: "merge"}, mode: "hard", want: true},
		{name: "a cherry-pick that soft also ends", asked: ResetFacts{Operation: "cherry-pick", SoftEnds: true}, fresh: ResetFacts{Operation: "cherry-pick"}, mode: "soft", want: true},
		{name: "a cherry-pick that soft does not end is the same for mixed", asked: ResetFacts{Operation: "cherry-pick", SoftEnds: true}, fresh: ResetFacts{Operation: "cherry-pick"}, mode: "mixed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.asked.ChangedFor(tc.mode, tc.fresh))
		})
	}
}

func TestBranchActionResetCommandRefusesFactsThatChangedAfterTheQuestion(t *testing.T) {
	t.Run("more unreachable commits than asked", func(t *testing.T) {
		root, _, _ := resetFactsRepo(t)
		// topic's commit t1 is kept by keeper, so asking costs no commit; deleting keeper
		// after the question makes t1 unreachable from any branch.
		gitTest(t, root, "checkout", "-qb", "topic")
		writeTestFile(t, filepath.Join(root, "t1"), []byte("t1\n"), 0o644)
		gitTest(t, root, "add", "t1")
		gitTest(t, root, "commit", "-qm", "t1")
		gitTest(t, root, "branch", "keeper")
		commands, target := branchActionResetTarget(t, root, "refs/heads/master", gitTest(t, root, "rev-parse", "master"))
		asked, err := commands.ResetFactsFor(target)
		resetNoError(t, err)
		assert.Equal(t, 0, asked.Unreachable)
		gitTest(t, root, "branch", "-q", "-D", "keeper")

		_, err = commands.BranchActionResetCommand(target, "mixed", "", false, &asked)
		var changed *ResetFactsChangedError
		if assert.ErrorAs(t, err, &changed) {
			assert.Equal(t, 1, changed.Fresh.Unreachable)
		}
		assert.Equal(t, gitTest(t, root, "rev-parse", "topic"), gitTest(t, root, "rev-parse", "HEAD"))
	})

	t.Run("soft reset that Git refuses during a merge", func(t *testing.T) {
		root, _, _ := resetFactsRepo(t)
		commands, target := branchActionResetTarget(t, root, "refs/heads/side", gitTest(t, root, "rev-parse", "side"))
		_, _ = gitTestRun(root, "merge", "-q", "side")
		_, err := commands.BranchActionResetCommand(target, "soft", "", false, &ResetFacts{})
		var refused *ResetRefusedError
		if assert.ErrorAs(t, err, &refused) {
			assert.Equal(t, "merge", refused.Reason)
		}
	})

	t.Run("nil facts skip the check", func(t *testing.T) {
		root, _, _ := resetFactsRepo(t)
		commands, target := branchActionResetTarget(t, root, "refs/heads/side", gitTest(t, root, "rev-parse", "side"))
		_, _ = gitTestRun(root, "merge", "-q", "side")
		_, err := commands.BranchActionResetCommand(target, "soft", "", false, nil)
		assert.False(t, errors.As(err, new(*ResetRefusedError)))
	})
}

func TestPrepareBranchActionHeadRefusesAnUnbornBranch(t *testing.T) {
	root := initHistoricalRepo(t)
	gitTest(t, root, "checkout", "-q", "--orphan", "fresh")
	_, err := transactionCommands(t, root).PrepareBranchActionHead()
	assert.ErrorIs(t, err, ErrResetNoCommit)
}

func TestPrepareBranchActionHeadNamesTheCommitNotTheBranch(t *testing.T) {
	root, _, _ := resetFactsRepo(t)
	target, err := transactionCommands(t, root).PrepareBranchActionHead()
	resetNoError(t, err)
	assert.Equal(t, "refs/heads/master", target.HeadRef())
	assert.Equal(t, gitTest(t, root, "rev-parse", "HEAD"), target.SourceRef())
	assert.Equal(t, gitTest(t, root, "rev-parse", "HEAD"), target.SourceOID())
}

// A staged submodule commit is reset by a mixed reset and lost by a hard one, even
// where the configuration hides submodules from diffs.
func TestResetFactsCountAStagedSubmoduleCommit(t *testing.T) {
	root, _, _ := resetFactsRepo(t)
	gitTest(t, root, "config", "diff.ignoreSubmodules", "all")
	gitTest(t, root, "update-index", "--add", "--cacheinfo", "160000,"+gitTest(t, root, "rev-parse", "HEAD")+",lib")
	facts := resetFactsOf(t, root, "refs/heads/master")
	assert.True(t, facts.StagedChanges)
	assert.True(t, facts.TrackedChanges)
}

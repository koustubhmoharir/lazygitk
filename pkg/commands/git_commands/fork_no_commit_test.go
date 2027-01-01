package git_commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

// noCommitBase commits base.txt on main and leaves main checked out.
func noCommitBase(t *testing.T) (root, base string) {
	t.Helper()
	root = initHistoricalRepo(t)
	base = capturedCherryPickCommit(t, root, "base.txt", "base\n", "base", capturedCherryPickDate)
	gitTest(t, root, "branch", "-q", "-M", "main")
	return root, base
}

// noCommitPickPlan prepares the cherry-pick of the commits, as c n does, in the order given.
func noCommitPickPlan(t *testing.T, root string, oids ...string) (*RebaseCommands, CherryPickPlan) {
	t.Helper()
	commands := capturedCherryPickCommands(t, root)
	plan, err := commands.PrepareCherryPickPlan(oids)
	noErrorOrFail(t, err)
	return commands, plan.WithoutCommit()
}

// noCommitPick runs the cherry-pick without committing, as the controller does.
func noCommitPick(t *testing.T, commands *RebaseCommands, plan CherryPickPlan) NoCommitResult {
	t.Helper()
	cmd, err := commands.CherryPickCommand(plan)
	noErrorOrFail(t, err)
	result, err := commands.RunWithoutCommit(cmd, NoCommitCherryPick, noCommitRequested(plan.Commits()))
	noErrorOrFail(t, err)
	return result
}

func noCommitRequested(commits []CherryPickCommit) []NoCommitCommit {
	requested := make([]NoCommitCommit, len(commits))
	for i, commit := range commits {
		requested[i] = NoCommitCommit{Hash: commit.OID, Subject: commit.Subject}
	}
	return requested
}

// noCommitAssertNoState checks that the pick or revert left no state to continue.
func noCommitAssertNoState(t *testing.T, root string) {
	t.Helper()
	for _, path := range []string{"sequencer", "CHERRY_PICK_HEAD", "REVERT_HEAD"} {
		_, err := os.Stat(filepath.Join(root, ".git", path))
		assert.True(t, os.IsNotExist(err), "%s must not be left behind", path)
	}
}

func noCommitSubjects(commits []NoCommitCommit) []string {
	subjects := make([]string, len(commits))
	for i, commit := range commits {
		subjects[i] = commit.Subject
	}
	return subjects
}

func TestCherryPickWithoutCommitStagesOneCommit(t *testing.T) {
	root, _ := noCommitBase(t)
	one := capturedCherryPickCommit(t, root, "one.txt", "one\n", "one", capturedCherryPickDate)
	gitTest(t, root, "reset", "-q", "--hard", "HEAD~1")
	head := gitTest(t, root, "rev-parse", "HEAD")

	commands, plan := noCommitPickPlan(t, root, one)
	result := noCommitPick(t, commands, plan)

	assert.False(t, result.Stopped)
	assert.False(t, result.Conflicts)
	assert.True(t, result.IndexChanged)
	assert.Equal(t, 1, result.Applied)
	assert.Equal(t, head, gitTest(t, root, "rev-parse", "HEAD"), "no commit is made")
	assert.Equal(t, "one.txt", gitTest(t, root, "diff", "--cached", "--name-only"))
	noCommitAssertNoState(t, root)
}

func TestCherryPickWithoutCommitStagesSeveralCommits(t *testing.T) {
	root, _ := noCommitBase(t)
	gitTest(t, root, "checkout", "-qb", "side")
	first := capturedCherryPickCommit(t, root, "one.txt", "one\n", "one", capturedCherryPickDate)
	second := capturedCherryPickCommit(t, root, "two.txt", "two\n", "two", capturedCherryPickDate)
	gitTest(t, root, "checkout", "-q", "main")

	commands, plan := noCommitPickPlan(t, root, second, first)
	result := noCommitPick(t, commands, plan)

	assert.False(t, result.Stopped)
	assert.Equal(t, 2, result.Applied)
	assert.Equal(t, "one.txt\ntwo.txt", gitTest(t, root, "diff", "--cached", "--name-only"))
	noCommitAssertNoState(t, root)
}

func TestCherryPickWithoutCommitKeepsStagedChangesInOtherFiles(t *testing.T) {
	root, _ := noCommitBase(t)
	gitTest(t, root, "checkout", "-qb", "side")
	pick := capturedCherryPickCommit(t, root, "one.txt", "one\n", "one", capturedCherryPickDate)
	gitTest(t, root, "checkout", "-q", "main")
	stopTrackingStage(t, root, "other.txt", "staged\n")

	commands, plan := noCommitPickPlan(t, root, pick)
	result := noCommitPick(t, commands, plan)

	assert.False(t, result.Stopped)
	assert.Equal(t, "one.txt\nother.txt", gitTest(t, root, "diff", "--cached", "--name-only"))
	noCommitAssertNoState(t, root)
}

func TestCherryPickWithoutCommitOfAMergeUsesTheMainline(t *testing.T) {
	root, base := noCommitBase(t)
	gitTest(t, root, "checkout", "-qb", "feature", base)
	feature := capturedCherryPickCommit(t, root, "feature.txt", "feature\n", "feature", capturedCherryPickDate)
	gitTest(t, root, "checkout", "-q", "main")
	capturedCherryPickCommit(t, root, "main.txt", "main\n", "main", capturedCherryPickDate)
	gitTest(t, root, "merge", "-q", "--no-ff", "-m", "merge feature", feature)
	merge := gitTest(t, root, "rev-parse", "HEAD")
	gitTest(t, root, "reset", "-q", "--hard", "HEAD~2")

	commands := capturedCherryPickCommands(t, root)
	plan, err := commands.PrepareCherryPickPlan([]string{merge})
	noErrorOrFail(t, err)
	plan, err = plan.WithMainline(1)
	noErrorOrFail(t, err)
	plan = plan.WithoutCommit()
	result := noCommitPick(t, commands, plan)

	assert.False(t, result.Stopped)
	// The mainline is the first parent, so the changes are those of feature.
	assert.Equal(t, "feature.txt", gitTest(t, root, "diff", "--cached", "--name-only"))
	noCommitAssertNoState(t, root)
}

func TestCherryPickWithoutCommitNamesNothingChangedWhenTheChangesExist(t *testing.T) {
	root, _ := noCommitBase(t)
	gitTest(t, root, "checkout", "-qb", "side")
	pick := capturedCherryPickCommit(t, root, "same.txt", "same\n", "same", capturedCherryPickDate)
	gitTest(t, root, "checkout", "-q", "main")
	capturedCherryPickCommit(t, root, "same.txt", "same\n", "same on main", capturedCherryPickDate)

	commands, plan := noCommitPickPlan(t, root, pick)
	result := noCommitPick(t, commands, plan)

	assert.False(t, result.Stopped)
	assert.False(t, result.IndexChanged)
	noCommitAssertNoState(t, root)
}

// noCommitConflictFixture builds side with the commits c1 (one.txt), c2 (base.txt) and c3
// (three.txt) on a branch from base, and main with base.txt changed, so that c2 conflicts.
// It returns the commits of side in order, and leaves main checked out.
func noCommitConflictFixture(t *testing.T) (root string, commits []string) {
	t.Helper()
	root, base := noCommitBase(t)
	gitTest(t, root, "checkout", "-qb", "side", base)
	one := capturedCherryPickCommit(t, root, "one.txt", "one\n", "c1 one", capturedCherryPickDate)
	two := capturedCherryPickCommit(t, root, "base.txt", "side\n", "c2 base", capturedCherryPickDate)
	three := capturedCherryPickCommit(t, root, "three.txt", "three\n", "c3 three", capturedCherryPickDate)
	gitTest(t, root, "checkout", "-q", "main")
	capturedCherryPickCommit(t, root, "base.txt", "main\n", "main base", capturedCherryPickDate)
	return root, []string{one, two, three}
}

func TestCherryPickWithoutCommitConflictInTheMiddle(t *testing.T) {
	root, commits := noCommitConflictFixture(t)
	head := gitTest(t, root, "rev-parse", "HEAD")
	commands, plan := noCommitPickPlan(t, root, commits...)

	result := noCommitPick(t, commands, plan)

	assert.True(t, result.Stopped)
	assert.True(t, result.Conflicts)
	assert.Equal(t, 1, result.Applied)
	assert.Equal(t, []string{"c2 base", "c3 three"}, noCommitSubjects(result.NotApplied))
	assert.Equal(t, head, gitTest(t, root, "rev-parse", "HEAD"))
	assert.NotEmpty(t, gitTest(t, root, "ls-files", "-u"), "the conflict stays in the index")
	noCommitAssertNoState(t, root)
}

func TestCherryPickWithoutCommitConflictInTheFirst(t *testing.T) {
	root, commits := noCommitConflictFixture(t)
	commands, plan := noCommitPickPlan(t, root, commits[1], commits[2])

	result := noCommitPick(t, commands, plan)

	assert.True(t, result.Conflicts)
	assert.Equal(t, 0, result.Applied)
	assert.Equal(t, []string{"c2 base", "c3 three"}, noCommitSubjects(result.NotApplied))
	noCommitAssertNoState(t, root)
}

func TestCherryPickWithoutCommitConflictInTheLast(t *testing.T) {
	root, commits := noCommitConflictFixture(t)
	commands, plan := noCommitPickPlan(t, root, commits[0], commits[1])

	result := noCommitPick(t, commands, plan)

	assert.True(t, result.Conflicts)
	assert.Equal(t, 1, result.Applied)
	assert.Equal(t, []string{"c2 base"}, noCommitSubjects(result.NotApplied))
	noCommitAssertNoState(t, root)
}

func TestCherryPickWithoutCommitConflictOfOneCommitLeavesNoState(t *testing.T) {
	root, commits := noCommitConflictFixture(t)
	commands, plan := noCommitPickPlan(t, root, commits[1])

	result := noCommitPick(t, commands, plan)

	assert.True(t, result.Conflicts)
	assert.Equal(t, 0, result.Applied)
	assert.Equal(t, []string{"c2 base"}, noCommitSubjects(result.NotApplied))
	noCommitAssertNoState(t, root)
}

func TestCherryPickWithoutCommitRefusedByUnstagedChangesInTheFirst(t *testing.T) {
	root, commits := noCommitConflictFixture(t)
	// main's base.txt is changed by a commit, so the unstaged change is on top of it.
	stopTrackingWrite(t, root, "base.txt", "unstaged\n")
	commands, plan := noCommitPickPlan(t, root, commits[1], commits[2])

	result := noCommitPick(t, commands, plan)

	assert.True(t, result.Stopped)
	assert.False(t, result.Conflicts)
	assert.Equal(t, 0, result.Applied)
	assert.Equal(t, []string{"c2 base", "c3 three"}, noCommitSubjects(result.NotApplied))
	assert.Contains(t, result.GitSaid, "base.txt")
	assert.Equal(t, "unstaged\n", readTestFile(t, root, "base.txt"))
	assert.False(t, result.IndexChanged)
	noCommitAssertNoState(t, root)
}

func TestCherryPickWithoutCommitRefusedByUnstagedChangesInALaterCommit(t *testing.T) {
	root, commits := noCommitConflictFixture(t)
	stopTrackingWrite(t, root, "base.txt", "unstaged\n")
	// c1 is applied before c2, which is refused, because the plan is in ancestry order.
	commands, plan := noCommitPickPlan(t, root, commits[0], commits[1])

	result := noCommitPick(t, commands, plan)

	assert.True(t, result.Stopped)
	assert.False(t, result.Conflicts)
	assert.Equal(t, 1, result.Applied)
	assert.Equal(t, []string{"c2 base"}, noCommitSubjects(result.NotApplied))
	assert.Equal(t, "one.txt", gitTest(t, root, "diff", "--cached", "--name-only"))
	assert.Equal(t, "unstaged\n", readTestFile(t, root, "base.txt"))
	noCommitAssertNoState(t, root)
}

func TestRevertWithoutCommitStagesSeveralCommits(t *testing.T) {
	root, _ := noCommitBase(t)
	one := capturedCherryPickCommit(t, root, "one.txt", "one\n", "one", capturedCherryPickDate)
	two := capturedCherryPickCommit(t, root, "two.txt", "two\n", "two", capturedCherryPickDate)
	head := gitTest(t, root, "rev-parse", "HEAD")
	commits := noCommitCommands(t, root)

	cmd := commits.RevertWithoutCommit([]string{two, one}, false)
	result, err := commits.RunWithoutCommit(cmd, NoCommitRevert, []NoCommitCommit{{Hash: two, Subject: "two"}, {Hash: one, Subject: "one"}})
	noErrorOrFail(t, err)

	assert.False(t, result.Stopped)
	assert.True(t, result.IndexChanged)
	assert.Equal(t, 2, result.Applied)
	assert.Equal(t, head, gitTest(t, root, "rev-parse", "HEAD"))
	assert.Equal(t, "one.txt\ntwo.txt", gitTest(t, root, "diff", "--cached", "--name-only", "--diff-filter=D"))
	noCommitAssertNoState(t, root)
}

func TestRevertWithoutCommitConflictKeepsTheOrderGiven(t *testing.T) {
	root := initHistoricalRepo(t)
	capturedCherryPickCommit(t, root, "base.txt", "base\n", "base", capturedCherryPickDate)
	create := capturedCherryPickCommit(t, root, "a.txt", "1\n", "create a", capturedCherryPickDate)
	modify := capturedCherryPickCommit(t, root, "a.txt", "2\n", "modify a", capturedCherryPickDate)
	create2 := capturedCherryPickCommit(t, root, "b.txt", "z\n", "create b", capturedCherryPickDate)
	commits := noCommitCommands(t, root)

	// create a conflicts, since a was modified after it. Given first, create b is reverted first.
	given := []string{create2, create, modify}
	requested := []NoCommitCommit{{Hash: create2, Subject: "create b"}, {Hash: create, Subject: "create a"}, {Hash: modify, Subject: "modify a"}}
	result, err := commits.RunWithoutCommit(commits.RevertWithoutCommit(given, false), NoCommitRevert, requested)
	noErrorOrFail(t, err)

	assert.True(t, result.Conflicts)
	assert.Equal(t, 1, result.Applied)
	assert.Equal(t, []string{"create a", "modify a"}, noCommitSubjects(result.NotApplied))
	noCommitAssertNoState(t, root)
}

func TestRevertWithoutCommitConflictInTheFirst(t *testing.T) {
	root := initHistoricalRepo(t)
	capturedCherryPickCommit(t, root, "base.txt", "base\n", "base", capturedCherryPickDate)
	create := capturedCherryPickCommit(t, root, "a.txt", "1\n", "create a", capturedCherryPickDate)
	modify := capturedCherryPickCommit(t, root, "a.txt", "2\n", "modify a", capturedCherryPickDate)
	commits := noCommitCommands(t, root)

	requested := []NoCommitCommit{{Hash: create, Subject: "create a"}, {Hash: modify, Subject: "modify a"}}
	result, err := commits.RunWithoutCommit(commits.RevertWithoutCommit([]string{create, modify}, false), NoCommitRevert, requested)
	noErrorOrFail(t, err)

	assert.True(t, result.Conflicts)
	assert.Equal(t, 0, result.Applied)
	assert.Equal(t, []string{"create a", "modify a"}, noCommitSubjects(result.NotApplied))
	noCommitAssertNoState(t, root)
}

func TestRevertWithoutCommitSucceedsWithNothingChanged(t *testing.T) {
	root := initHistoricalRepo(t)
	capturedCherryPickCommit(t, root, "base.txt", "base\n", "base", capturedCherryPickDate)
	add := capturedCherryPickCommit(t, root, "x.txt", "x\n", "add x", capturedCherryPickDate)
	gitTest(t, root, "rm", "-q", "x.txt")
	gitTest(t, root, "commit", "-qm", "remove x")
	commits := noCommitCommands(t, root)

	result, err := commits.RunWithoutCommit(commits.RevertWithoutCommit([]string{add}, false), NoCommitRevert, []NoCommitCommit{{Hash: add, Subject: "add x"}})
	noErrorOrFail(t, err)

	assert.False(t, result.Stopped)
	assert.False(t, result.IndexChanged)
	noCommitAssertNoState(t, root)
}

func TestRevertWithoutCommitRefusedByUnstagedChanges(t *testing.T) {
	root := initHistoricalRepo(t)
	capturedCherryPickCommit(t, root, "base.txt", "base\n", "base", capturedCherryPickDate)
	add := capturedCherryPickCommit(t, root, "x.txt", "x\n", "add x", capturedCherryPickDate)
	stopTrackingWrite(t, root, "x.txt", "unstaged\n")
	commits := noCommitCommands(t, root)

	result, err := commits.RunWithoutCommit(commits.RevertWithoutCommit([]string{add}, false), NoCommitRevert, []NoCommitCommit{{Hash: add, Subject: "add x"}})
	noErrorOrFail(t, err)

	assert.True(t, result.Stopped)
	assert.False(t, result.Conflicts)
	assert.Equal(t, 0, result.Applied)
	assert.NotEmpty(t, result.GitSaid)
	assert.Equal(t, "unstaged\n", readTestFile(t, root, "x.txt"))
	noCommitAssertNoState(t, root)
}

func TestRevertWithoutCommitOfAMergeRevertsTheChangesOfTheSecondParent(t *testing.T) {
	root, base := noCommitBase(t)
	gitTest(t, root, "checkout", "-qb", "feature", base)
	capturedCherryPickCommit(t, root, "feature.txt", "feature\n", "feature", capturedCherryPickDate)
	gitTest(t, root, "checkout", "-q", "main")
	capturedCherryPickCommit(t, root, "main.txt", "main\n", "main", capturedCherryPickDate)
	gitTest(t, root, "merge", "-q", "--no-ff", "-m", "merge feature", "feature")
	merge := gitTest(t, root, "rev-parse", "HEAD")
	commits := noCommitCommands(t, root)

	result, err := commits.RunWithoutCommit(commits.RevertWithoutCommit([]string{merge}, true), NoCommitRevert, []NoCommitCommit{{Hash: merge, Subject: "merge feature"}})
	noErrorOrFail(t, err)

	assert.False(t, result.Stopped)
	assert.Equal(t, "feature.txt", gitTest(t, root, "diff", "--cached", "--name-only", "--diff-filter=D"))
	noCommitAssertNoState(t, root)
}

func TestNoCommitStateIsNotRemovedFromAMergeInProgress(t *testing.T) {
	root, base := noCommitBase(t)
	gitTest(t, root, "checkout", "-qb", "feature", base)
	capturedCherryPickCommit(t, root, "base.txt", "feature\n", "feature base", capturedCherryPickDate)
	gitTest(t, root, "checkout", "-q", "main")
	capturedCherryPickCommit(t, root, "base.txt", "main\n", "main base", capturedCherryPickDate)
	output, _ := exec.Command("git", "-C", root, "merge", "feature").CombinedOutput()
	assert.Contains(t, string(output), "CONFLICT")
	commits := noCommitCommands(t, root)

	assert.NoError(t, commits.quitNoCommitState(NoCommitCherryPick))
	assert.NoError(t, commits.quitNoCommitState(NoCommitRevert))
	assert.FileExists(t, filepath.Join(root, ".git", "MERGE_HEAD"))
}

func noCommitCommands(t *testing.T, root string) *CommitCommands {
	t.Helper()
	osCommand := oscommands.NewDummyOSCommand()
	gitCommon := NewGitCommon(common.NewDummyCommon(), nil, rootedTestBuilder{inner: osCommand.Cmd, root: root}, osCommand, MockRepoPaths(root), nil)
	return NewCommitCommands(gitCommon)
}

// Git refuses a second pick while the files of the first are unmerged. Those conflicts are not
// the second pick's.
func TestCherryPickWithoutCommitRefusedByUnmergedFiles(t *testing.T) {
	root := initHistoricalRepo(t)
	writeTestFile(t, filepath.Join(root, "file"), []byte("base\n"), 0o644)
	gitTest(t, root, "add", "-A")
	gitTest(t, root, "commit", "-qm", "base")
	gitTest(t, root, "checkout", "-qb", "source")
	writeTestFile(t, filepath.Join(root, "file"), []byte("source\n"), 0o644)
	gitTest(t, root, "commit", "-qam", "source")
	oid := strings.TrimSpace(gitTest(t, root, "rev-parse", "HEAD"))
	gitTest(t, root, "checkout", "-q", "-")
	writeTestFile(t, filepath.Join(root, "file"), []byte("other\n"), 0o644)
	gitTest(t, root, "commit", "-qam", "other")

	commands, plan := noCommitPickPlan(t, root, oid)
	assert.True(t, noCommitPick(t, commands, plan).Conflicts)

	result := noCommitPick(t, commands, plan)
	assert.False(t, result.Conflicts)
	assert.True(t, result.Stopped)
	assert.Zero(t, result.Applied)
	assert.False(t, result.IndexChanged)
	assert.NotEmpty(t, result.GitSaid)
	noCommitAssertNoState(t, root)
}

package git_commands

import (
	"errors"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func historyTargetsCommands(t *testing.T, root string, mainBranches []string) (*RebaseCommands, *MainBranches) {
	t.Helper()
	osCommand := oscommands.NewDummyOSCommand()
	cmn := common.NewDummyCommon()
	cmn.UserConfig().Git.MainBranches = mainBranches
	builder := rootedTestBuilder{inner: osCommand.Cmd, root: root}
	gitCommon := NewGitCommon(cmn, nil, builder, osCommand, MockRepoPaths(root), nil)
	return NewRebaseCommands(gitCommon, nil, nil), NewMainBranches(cmn, builder)
}

func historyTargetOIDs(targets HistoryTargets) []string {
	oids := make([]string, len(targets.Commits))
	for i, commit := range targets.Commits {
		oids[i] = commit.Hash()
	}
	return oids
}

func TestResolveHistoryTargetsLinear(t *testing.T) {
	root := initHistoricalRepo(t)
	a := selectedCommitRebaseCommit(t, root, "f", "a\n", "a")
	b := selectedCommitRebaseCommit(t, root, "f", "b\n", "b")
	c := selectedCommitRebaseCommit(t, root, "f", "c\n", "c")
	commands, _ := historyTargetsCommands(t, root, nil)

	targets, err := commands.ResolveHistoryTargets([]string{b})
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, 1, targets.Count)
	assert.Equal(t, []string{b, a}, historyTargetOIDs(targets))
	assert.Equal(t, "b", targets.Commits[0].Name)
	assert.Equal(t, c, targets.HeadOID)
	assert.Equal(t, "refs/heads/"+gitTest(t, root, "branch", "--show-current"), targets.HeadRef)
	assert.False(t, targets.TargetsHead())

	targets, err = commands.ResolveHistoryTargets([]string{c})
	selectedRebaseRequireNoError(t, err)
	assert.True(t, targets.TargetsHead())
	assert.Equal(t, []string{c, b}, historyTargetOIDs(targets))

	// An uppercase ID names the same commit.
	targets, err = commands.ResolveHistoryTargets([]string{"  "[:0] + upperOID(c)})
	selectedRebaseRequireNoError(t, err)
	assert.True(t, targets.TargetsHead())
}

func upperOID(oid string) string {
	out := []byte(oid)
	for i, ch := range out {
		if ch >= 'a' && ch <= 'f' {
			out[i] = ch - 'a' + 'A'
		}
	}
	return string(out)
}

func TestResolveHistoryTargetsRootHasNoBase(t *testing.T) {
	root := initHistoricalRepo(t)
	first := selectedCommitRebaseCommit(t, root, "f", "a\n", "a")
	selectedCommitRebaseCommit(t, root, "f", "b\n", "b")
	commands, _ := historyTargetsCommands(t, root, nil)

	targets, err := commands.ResolveHistoryTargets([]string{first})
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, []string{first}, historyTargetOIDs(targets))
	assert.True(t, targets.Commits[0].IsFirstCommit())
	assert.Len(t, targets.Commits, 1)
}

func TestResolveHistoryTargetsRange(t *testing.T) {
	root := initHistoricalRepo(t)
	a := selectedCommitRebaseCommit(t, root, "f", "a\n", "a")
	b := selectedCommitRebaseCommit(t, root, "f", "b\n", "b")
	c := selectedCommitRebaseCommit(t, root, "f", "c\n", "c")
	d := selectedCommitRebaseCommit(t, root, "f", "d\n", "d")
	commands, _ := historyTargetsCommands(t, root, nil)

	// The order of the selection does not matter: Git's order does.
	targets, err := commands.ResolveHistoryTargets([]string{c, d})
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, 2, targets.Count)
	assert.Equal(t, []string{d, c, b}, historyTargetOIDs(targets))
	assert.False(t, targets.TargetsHead())
	assert.NotContains(t, historyTargetOIDs(targets), a)
}

func TestResolveHistoryTargetsRejectsInvalidAndDuplicates(t *testing.T) {
	root := initHistoricalRepo(t)
	a := selectedCommitRebaseCommit(t, root, "f", "a\n", "a")
	commands, _ := historyTargetsCommands(t, root, nil)

	_, err := commands.ResolveHistoryTargets([]string{"HEAD"})
	assert.Error(t, err)
	_, err = commands.ResolveHistoryTargets([]string{a, a})
	assert.Error(t, err)
	_, err = commands.ResolveHistoryTargets(nil)
	assert.Error(t, err)
}

func TestResolveHistoryTargetsMergeCommit(t *testing.T) {
	root := initHistoricalRepo(t)
	base := selectedCommitRebaseCommit(t, root, "f", "base\n", "base")
	mainBranch := gitTest(t, root, "branch", "--show-current")
	gitTest(t, root, "checkout", "-qb", "side", base)
	side := selectedCommitRebaseCommit(t, root, "side", "side\n", "side")
	gitTest(t, root, "checkout", "-q", mainBranch)
	selectedCommitRebaseCommit(t, root, "main", "main\n", "main")
	gitTest(t, root, "merge", "-q", "--no-ff", "-m", "merge side", side)
	merge := gitTest(t, root, "rev-parse", "HEAD")
	commands, _ := historyTargetsCommands(t, root, nil)

	targets, err := commands.ResolveHistoryTargets([]string{merge})
	selectedRebaseRequireNoError(t, err)
	assert.True(t, targets.Commits[0].IsMerge())
	assert.True(t, targets.TargetsHead())
	// A merge's base is its first parent, the commit on the checked-out branch.
	assert.Equal(t, gitTest(t, root, "rev-parse", merge+"^1"), targets.Commits[1].Hash())

	// The side branch's commit is not in the history of HEAD through the first parent alone, but it
	// is in HEAD's history, so a target on the other side of the merge resolves against the merge base.
	targets, err = commands.ResolveHistoryTargets([]string{side})
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, []string{side, base}, historyTargetOIDs(targets))

	// Two targets on both sides of the merge: their first parents' merge base is the base.
	targets, err = commands.ResolveHistoryTargets([]string{side, merge})
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, 2, targets.Count)
	assert.Equal(t, []string{merge, side, base}, historyTargetOIDs(targets))
}

func TestResolveHistoryTargetsRefusesCommitOnAnotherBranch(t *testing.T) {
	root := initHistoricalRepo(t)
	base := selectedCommitRebaseCommit(t, root, "f", "base\n", "base")
	mainBranch := gitTest(t, root, "branch", "--show-current")
	gitTest(t, root, "checkout", "-qb", "other", base)
	right := selectedCommitRebaseCommit(t, root, "right", "right\n", "right")
	rightTwo := selectedCommitRebaseCommit(t, root, "right", "right two\n", "right two")
	gitTest(t, root, "checkout", "-q", mainBranch)
	selectedCommitRebaseCommit(t, root, "f", "one\n", "one")
	commands, _ := historyTargetsCommands(t, root, nil)

	_, err := commands.ResolveHistoryTargets([]string{right})
	var notInHead *CommitsNotInHeadError
	if assert.ErrorAs(t, err, &notInHead) {
		assert.Equal(t, []string{right}, notInHead.OIDs)
	}

	_, err = commands.ResolveHistoryTargets([]string{rightTwo, base})
	if assert.ErrorAs(t, err, &notInHead) {
		assert.Equal(t, []string{rightTwo}, notInHead.OIDs)
	}
}

func TestResolveHistoryTargetsIgnoresNewerCommitsOnAnotherBranch(t *testing.T) {
	root := initHistoricalRepo(t)
	a := selectedCommitRebaseCommit(t, root, "f", "a\n", "a")
	b := selectedCommitRebaseCommit(t, root, "f", "b\n", "b")
	mainBranch := gitTest(t, root, "branch", "--show-current")
	gitTest(t, root, "checkout", "-qb", "newer", b)
	newer := selectedCommitRebaseCommit(t, root, "n", "n\n", "newer")
	gitTest(t, root, "checkout", "-q", mainBranch)
	commands, _ := historyTargetsCommands(t, root, nil)

	// The newest commit of another branch is not in HEAD's history, so it is refused, and
	// the oldest commit of HEAD's branch is rebased from its own parent.
	_, err := commands.ResolveHistoryTargets([]string{newer})
	assert.True(t, errors.As(err, new(*CommitsNotInHeadError)))

	targets, err := commands.ResolveHistoryTargets([]string{b})
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, []string{b, a}, historyTargetOIDs(targets))
}

func TestCurrentBranchCommitsStopsAtMainBranch(t *testing.T) {
	root := initHistoricalRepo(t)
	base := selectedCommitRebaseCommit(t, root, "f", "base\n", "base")
	mainBranch := gitTest(t, root, "branch", "--show-current")
	selectedCommitRebaseCommit(t, root, "f", "main\n", "main")
	gitTest(t, root, "checkout", "-qb", "topic", base)
	one := selectedCommitRebaseCommit(t, root, "t", "one\n", "one")
	two := selectedCommitRebaseCommit(t, root, "t", "two\n", "two")
	commands, mains := historyTargetsCommands(t, root, []string{mainBranch})

	oids, baseOID, err := commands.CurrentBranchCommits(mains)
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, []string{two, one}, oids)
	assert.Equal(t, base, baseOID)

	// HEAD on the main branch has no commits of its own.
	gitTest(t, root, "checkout", "-q", mainBranch)
	_, _, err = commands.CurrentBranchCommits(mains)
	assert.ErrorIs(t, err, ErrNoOwnCommits)
	assertNoOwnCommitsReason(t, err, NoOwnCommitsOnMain)
}

// assertNoOwnCommitsReason checks that err is ErrNoOwnCommits for the given reason.
func assertNoOwnCommitsReason(t *testing.T, err error, reason NoOwnCommitsReason) {
	t.Helper()
	var noOwn *NoOwnCommitsError
	if assert.ErrorAs(t, err, &noOwn) {
		assert.Equal(t, reason, noOwn.Reason)
	}
}

func TestCurrentBranchCommitsUnbornHead(t *testing.T) {
	root := t.TempDir()
	gitTest(t, root, "init", "-q")
	commands, mains := historyTargetsCommands(t, root, nil)

	_, _, err := commands.CurrentBranchCommits(mains)
	assert.ErrorIs(t, err, ErrRebaseUnbornHead)
}

func TestCurrentBranchCommitsStopsAtMergeCommit(t *testing.T) {
	root := initHistoricalRepo(t)
	base := selectedCommitRebaseCommit(t, root, "f", "base\n", "base")
	mainBranch := gitTest(t, root, "branch", "--show-current")
	gitTest(t, root, "checkout", "-qb", "topic", base)
	one := selectedCommitRebaseCommit(t, root, "t", "one\n", "one")
	gitTest(t, root, "checkout", "-qb", "feature", base)
	feature := selectedCommitRebaseCommit(t, root, "g", "feature\n", "feature")
	gitTest(t, root, "checkout", "-q", "topic")
	gitTest(t, root, "merge", "-q", "--no-ff", "-m", "merge feature", feature)
	merge := gitTest(t, root, "rev-parse", "HEAD")
	three := selectedCommitRebaseCommit(t, root, "t", "three\n", "three")
	commands, mains := historyTargetsCommands(t, root, []string{mainBranch})

	oids, baseOID, err := commands.CurrentBranchCommits(mains)
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, []string{three}, oids)
	assert.Equal(t, merge, baseOID)
	assert.NotContains(t, oids, one)

	// A HEAD that is itself a merge has no own commits.
	gitTest(t, root, "reset", "-q", "--hard", merge)
	_, _, err = commands.CurrentBranchCommits(mains)
	assert.ErrorIs(t, err, ErrNoOwnCommits)
	assertNoOwnCommitsReason(t, err, NoOwnCommitsHeadMerge)
}

func TestCurrentBranchCommitsWithoutMainBranchReachesRoot(t *testing.T) {
	root := initHistoricalRepo(t)
	selectedCommitRebaseCommit(t, root, "f", "base\n", "base")
	selectedCommitRebaseCommit(t, root, "f", "two\n", "two")
	commands, mains := historyTargetsCommands(t, root, nil)

	_, _, err := commands.CurrentBranchCommits(mains)
	assert.ErrorIs(t, err, ErrNoOwnCommits)
	assertNoOwnCommitsReason(t, err, NoOwnCommitsRoot)
}

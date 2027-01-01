package controllers

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_config"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

// compareKeysRepo has master at b, after a, and feature at c, which branches from
// a, so that feature and master have diverged. HEAD is master.
func compareKeysRepo(t *testing.T) (git *commands.GitCommand, root string, a, b, c string) {
	t.Helper()
	root = t.TempDir()
	run := func(args ...string) string {
		return compareKeysGit(t, root, args...)
	}
	run("init", "-q")
	run("symbolic-ref", "HEAD", "refs/heads/master")
	run("config", "user.name", "Test")
	run("config", "user.email", "test@example.invalid")
	commit := func(name string) string {
		if err := os.WriteFile(filepath.Join(root, "file"), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
		run("add", "file")
		run("commit", "-qm", name)
		return run("rev-parse", "HEAD")
	}
	commit("base")
	a = run("rev-parse", "HEAD")
	run("branch", "feature")
	b = commit("master two")
	run("checkout", "-q", "feature")
	c = commit("feature")
	run("checkout", "-q", "master")
	osCmd := oscommands.NewDummyOSCommand()
	git = commands.NewGitCommandAux(common.NewDummyCommon(), nil, osCmd, git_config.NewFakeGitConfig(nil), git_commands.MockRepoPaths(root))
	return git, root, a, b, c
}

// compareKeysGit runs git in root and returns its trimmed output.
func compareKeysGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestSinceSplitRefusals(t *testing.T) {
	git, root, a, b, feature := compareKeysRepo(t)
	tr := common.NewDummyCommon().Tr

	_, err := sinceSplitComparison(git.Diff, tr, git_commands.HistoricalDiffCommit{OID: b, Ref: "refs/heads/master"})
	assert.EqualError(t, err, "master is the current branch. Select another one to see its changes since they split.")

	_, err = sinceSplitComparison(git.Diff, tr, git_commands.HistoricalDiffCommit{OID: a})
	assert.EqualError(t, err, "The current branch, master, already contains "+a[:8]+", so it has no changes of its own.")

	compareKeysGit(t, root, "checkout", "-q", "--detach")
	_, err = sinceSplitComparison(git.Diff, tr, git_commands.HistoricalDiffCommit{OID: a})
	assert.EqualError(t, err, "HEAD already contains "+a[:8]+", so it has no changes of its own.")
	compareKeysGit(t, root, "checkout", "-q", "master")

	compareKeysGit(t, root, "checkout", "-q", "--orphan", "unrelated")
	compareKeysGit(t, root, "commit", "-q", "--allow-empty", "-m", "unrelated")
	unrelated := compareKeysGit(t, root, "rev-parse", "HEAD")
	compareKeysGit(t, root, "checkout", "-q", "master")
	_, err = sinceSplitComparison(git.Diff, tr, git_commands.HistoricalDiffCommit{OID: unrelated, Ref: "refs/heads/unrelated"})
	assert.EqualError(t, err, "unrelated and the current branch, master, have no common history.")

	comparison, err := sinceSplitComparison(git.Diff, tr, git_commands.HistoricalDiffCommit{OID: feature, Ref: "refs/heads/feature"})
	assert.NoError(t, err)
	assert.Equal(t, a, comparison.Left, "from the common base")
	assert.Equal(t, feature, comparison.Right)
	assert.Equal(t, "feature since it split from master", comparison.Label())
}

func TestOrderComparisonPutsTheDescendantRight(t *testing.T) {
	git, _, a, b, c := compareKeysRepo(t)
	tr := common.NewDummyCommon().Tr
	ancestor := git_commands.HistoricalDiffCommit{OID: a}
	master := git_commands.HistoricalDiffCommit{OID: b, Ref: "refs/heads/master"}
	feature := git_commands.HistoricalDiffCommit{OID: c, Ref: "refs/heads/feature"}

	left, right, related, err := orderComparison(git.Diff, tr, master, ancestor)
	assert.NoError(t, err)
	assert.True(t, related)
	assert.Equal(t, ancestor, left)
	assert.Equal(t, master, right)

	left, right, related, err = orderComparison(git.Diff, tr, ancestor, master)
	assert.NoError(t, err)
	assert.True(t, related)
	assert.Equal(t, ancestor, left)
	assert.Equal(t, master, right)

	left, right, related, err = orderComparison(git.Diff, tr, master, feature)
	assert.NoError(t, err)
	assert.False(t, related, "diverged commits keep the given left side")
	assert.Equal(t, master, left)
	assert.Equal(t, feature, right)

	_, _, _, err = orderComparison(git.Diff, tr, master, git_commands.HistoricalDiffCommit{OID: b, Ref: "refs/tags/v1"})
	assert.EqualError(t, err, "master and v1 are the same commit, so there is nothing to compare.")
}

func TestInListOrderPutsTheTopRowFirst(t *testing.T) {
	pool := &utils.StringPool{}
	commits := []*models.Commit{
		models.NewCommit(pool, models.NewCommitOpts{Hash: "1111"}),
		models.NewCommit(pool, models.NewCommitOpts{Hash: "2222"}),
		models.NewCommit(pool, models.NewCommitOpts{Hash: "3333"}),
	}
	hashes := inListOrder([]string{"3333", "9999", "1111"}, commits)
	assert.Equal(t, []string{"1111", "3333", "9999"}, hashes, "commits the list does not show sort last")
}

func TestPairReasonCountsTheSelection(t *testing.T) {
	texts := pairTexts{title: "t", selectTwo: "pick two", count: "%d branches are selected. Only two can be compared."}
	assert.Equal(t, "pick two", pairReason(texts, 1).Text)
	assert.Equal(t, "pick two", pairReason(texts, 0).Text)
	assert.Equal(t, "3 branches are selected. Only two can be compared.", pairReason(texts, 3).Text)
}

func TestComparisonNameShowsRefOrShortHash(t *testing.T) {
	assert.Equal(t, "origin/main", comparisonName(git_commands.HistoricalDiffCommit{OID: "0123456789abcdef", Ref: "refs/remotes/origin/main"}))
	assert.Equal(t, utils.ShortHash("0123456789abcdef"), comparisonName(git_commands.HistoricalDiffCommit{OID: "0123456789abcdef"}))
}

package git_commands

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

// The history search session (controllers/helpers/fork_history_search.go) is tested
// here through the loader, as it uses it: its tips, the search from the uncovered
// tips, and the log filtered to the hashes found. The session's own state is in
// modes/filtering, and its UI side is covered by the integration tests.

// sessionRepoCommit commits a file with content, with the message as its subject.
func sessionRepoCommit(t *testing.T, root, file, content, message string) string {
	t.Helper()
	writeTestFile(t, root+"/"+file, []byte(content), 0o644)
	gitTest(t, root, "add", "--", file)
	gitTest(t, root, "commit", "-qm", message)
	return gitTest(t, root, "rev-parse", "HEAD")
}

// sessionLoader returns a loader whose commands are those of osCommand.
func sessionLoader(t *testing.T, root string) (*CommitLoader, *oscommands.OSCommand, *MainBranches) {
	t.Helper()
	osCommand := oscommands.NewDummyOSCommand()
	cmn := common.NewDummyCommon()
	builder := rootedTestBuilder{inner: osCommand.Cmd, root: root}
	gitCommon := NewGitCommon(cmn, nil, builder, osCommand, MockRepoPaths(root), nil)
	loader := NewCommitLoader(cmn, builder, func() models.WorkingTreeState { return models.WorkingTreeState{} }, gitCommon)
	return loader, osCommand, NewMainBranches(cmn, builder)
}

// sessionSearch runs a search from the uncovered tips, as the session does, and adds what it
// finds to found. It returns the subjects found by this run.
func sessionSearch(t *testing.T, loader *CommitLoader, opts GetCommitsOptions, tips []string, covered []string, found map[string]bool) []string {
	t.Helper()
	subjects := []string{}
	opts.HashPool = &utils.StringPool{}
	fresh := []string{}
	for _, tip := range tips {
		if !slices.Contains(covered, tip) {
			fresh = append(fresh, tip)
		}
	}
	err := loader.StreamHistorySearch(opts, fresh, covered, func(commit *models.Commit) bool {
		found[commit.Hash()] = true
		subjects = append(subjects, commit.Name)
		return false
	})
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	return subjects
}

// sessionList is the list that a refresh shows: the log with the message and author filters
// and without the text, keeping the commits the session found.
func sessionList(t *testing.T, root string, opts GetCommitsOptions, found map[string]bool) []string {
	t.Helper()
	loader, _, mainBranches := sessionLoader(t, root)
	logOpts := GetCommitsOptions{
		FilterMessage: opts.FilterMessage,
		FilterAuthor:  opts.FilterAuthor,
		RefName:       "HEAD",
		MainBranches:  mainBranches,
		HashPool:      &utils.StringPool{},
	}
	commits, err := loader.GetCommits(logOpts)
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	subjects := []string{}
	for _, commit := range commits {
		if found[commit.Hash()] {
			subjects = append(subjects, commit.Name)
		}
	}
	return subjects
}

func sessionTips(t *testing.T, root string) []string {
	t.Helper()
	loader, _, _ := sessionLoader(t, root)
	tips, err := loader.HistorySearchTips("HEAD", false)
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	return tips
}

func TestHistorySearchTipsOfTheRefAndOfAllRefs(t *testing.T) {
	root := initHistoricalRepo(t)
	gitTest(t, root, "symbolic-ref", "HEAD", "refs/heads/master")
	base := sessionRepoCommit(t, root, "a", "1\n", "base")
	gitTest(t, root, "checkout", "-q", "-b", "side", base)
	side := sessionRepoCommit(t, root, "b", "2\n", "side")
	gitTest(t, root, "checkout", "-q", "master")

	loader, _, _ := sessionLoader(t, root)
	tips, err := loader.HistorySearchTips("HEAD", false)
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	assert.Equal(t, []string{base}, tips)

	tips, err = loader.HistorySearchTips("refs/heads/side", false)
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	assert.Equal(t, []string{side}, tips)

	tips, err = loader.HistorySearchTips("HEAD", true)
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	assert.ElementsMatch(t, []string{base, side}, tips)
}

func TestHistorySearchTipsOfAnUnbornHeadAreEmpty(t *testing.T) {
	root := initHistoricalRepo(t)
	loader, _, _ := sessionLoader(t, root)
	tips, err := loader.HistorySearchTips("HEAD", false)
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	assert.Empty(t, tips)

	tips, err = loader.HistorySearchTips("HEAD", true)
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	assert.Empty(t, tips)
}

func TestHistorySearchWithoutTipsRunsNothing(t *testing.T) {
	root := initHistoricalRepo(t)
	loader, _, _ := sessionLoader(t, root)
	called := false
	err := loader.StreamHistorySearch(GetCommitsOptions{FilterText: "x"}, nil, nil, func(*models.Commit) bool {
		called = true
		return false
	})
	assert.NoError(t, err)
	assert.False(t, called)
}

// sessionScenarioRepo has one commit that adds "needle", then one that does not match.
func sessionScenarioRepo(t *testing.T) string {
	t.Helper()
	root := initHistoricalRepo(t)
	gitTest(t, root, "symbolic-ref", "HEAD", "refs/heads/master")
	sessionRepoCommit(t, root, "a", "needle\n", "add needle")
	sessionRepoCommit(t, root, "b", "plain\n", "plain")
	return root
}

func TestHistorySearchSecondRunCoversOnlyNewCommits(t *testing.T) {
	root := sessionScenarioRepo(t)
	opts := GetCommitsOptions{FilterText: "needle"}
	loader, _, _ := sessionLoader(t, root)
	found := map[string]bool{}

	first := sessionTips(t, root)
	assert.Equal(t, []string{"add needle"}, sessionSearch(t, loader, opts, first, nil, found))

	// A new commit that adds the text, and one that does not.
	sessionRepoCommit(t, root, "c", "needle again\n", "add needle again")
	sessionRepoCommit(t, root, "d", "other\n", "other")
	second := sessionTips(t, root)
	assert.Equal(t, []string{"add needle again"}, sessionSearch(t, loader, opts, second, first, found),
		"only the commits not reachable from the covered tip are searched")
	assert.Equal(t, []string{"add needle again", "add needle"}, sessionList(t, root, opts, found))
}

func TestHistorySearchAmendedCommitIsSearchedAndTheOldOneVanishes(t *testing.T) {
	root := sessionScenarioRepo(t)
	opts := GetCommitsOptions{FilterText: "needle"}
	loader, _, _ := sessionLoader(t, root)
	found := map[string]bool{}
	first := sessionTips(t, root)
	sessionSearch(t, loader, opts, first, nil, found)

	sessionRepoCommit(t, root, "c", "needle v2\n", "add needle again")
	oldHash := gitTest(t, root, "rev-parse", "HEAD")
	writeTestFile(t, root+"/c", []byte("needle v3\n"), 0o644)
	gitTest(t, root, "add", "--", "c")
	gitTest(t, root, "commit", "-q", "--amend", "-m", "add needle amended")
	second := sessionTips(t, root)
	assert.NotEqual(t, oldHash, second[0])

	covered := first
	assert.Equal(t, []string{"add needle amended"}, sessionSearch(t, loader, opts, second, covered, found))
	list := sessionList(t, root, opts, found)
	assert.Equal(t, []string{"add needle amended", "add needle"}, list)
	assert.NotContains(t, list, "add needle again")
}

func TestHistorySearchResetDropsFoundCommit(t *testing.T) {
	root := sessionScenarioRepo(t)
	opts := GetCommitsOptions{FilterText: "needle"}
	loader, _, _ := sessionLoader(t, root)
	found := map[string]bool{}
	first := sessionTips(t, root)
	sessionSearch(t, loader, opts, first, nil, found)

	sessionRepoCommit(t, root, "c", "needle again\n", "add needle again")
	second := sessionTips(t, root)
	sessionSearch(t, loader, opts, second, first, found)
	assert.Equal(t, []string{"add needle again", "add needle"}, sessionList(t, root, opts, found))

	gitTest(t, root, "reset", "-q", "--hard", "HEAD~1")
	assert.Equal(t, []string{"add needle"}, sessionList(t, root, opts, found))
}

func TestHistorySearchNewCommitsThatDoNotMatchAddNothing(t *testing.T) {
	root := sessionScenarioRepo(t)
	opts := GetCommitsOptions{FilterText: "needle"}
	loader, _, _ := sessionLoader(t, root)
	found := map[string]bool{}
	first := sessionTips(t, root)
	sessionSearch(t, loader, opts, first, nil, found)
	before := sessionList(t, root, opts, found)

	sessionRepoCommit(t, root, "e", "nothing\n", "nothing here")
	second := sessionTips(t, root)
	assert.Empty(t, sessionSearch(t, loader, opts, second, first, found))
	assert.Equal(t, before, sessionList(t, root, opts, found), "the new commit does not match, so it is not in the list")
	assert.Len(t, found, 1)
}

func TestHistorySearchWithGarbageCollectedCoveredTip(t *testing.T) {
	root := initHistoricalRepo(t)
	gitTest(t, root, "symbolic-ref", "HEAD", "refs/heads/master")
	base := sessionRepoCommit(t, root, "a", "needle\n", "add needle")
	gitTest(t, root, "checkout", "-q", "-b", "gone", base)
	gone := sessionRepoCommit(t, root, "b", "gone\n", "on gone")
	gitTest(t, root, "checkout", "-q", "master")
	opts := GetCommitsOptions{FilterText: "needle"}
	loader, _, _ := sessionLoader(t, root)
	found := map[string]bool{}
	covered := []string{base, gone}
	sessionSearch(t, loader, opts, covered, nil, found)

	// The branch that had the tip goes, and the commit is pruned.
	gitTest(t, root, "branch", "-D", "gone")
	gitTest(t, root, "reflog", "expire", "--expire=now", "--all")
	gitTest(t, root, "gc", "--prune=now", "-q")
	_, err := exec.Command("git", "-C", root, "cat-file", "-e", gone).CombinedOutput()
	if !assert.Error(t, err, "the commit must be gone for the test to mean anything") {
		t.FailNow()
	}

	sessionRepoCommit(t, root, "c", "needle again\n", "add needle again")
	tips := sessionTips(t, root)
	assert.Equal(t, []string{"add needle again"}, sessionSearch(t, loader, opts, tips, covered, found))
	assert.Equal(t, []string{"add needle again", "add needle"}, sessionList(t, root, opts, found))
}

// manyCommitsRepo makes commits that alternately add and remove a word, so that a search for
// the word finds every one of them, and the output of the search is long.
func manyCommitsRepo(t *testing.T, count int) string {
	t.Helper()
	root := initHistoricalRepo(t)
	gitTest(t, root, "symbolic-ref", "HEAD", "refs/heads/master")
	var stream strings.Builder
	for i := 1; i <= count; i++ {
		content := "marker\n"
		if i%2 == 0 {
			content = ""
		}
		fmt.Fprintf(&stream, "commit refs/heads/master\nmark :%d\ncommitter T <t@example.invalid> %d +0000\n", i, 1600000000+i)
		message := fmt.Sprintf("commit number %d", i)
		fmt.Fprintf(&stream, "data %d\n%s\n", len(message), message)
		if i > 1 {
			fmt.Fprintf(&stream, "from :%d\n", i-1)
		}
		fmt.Fprintf(&stream, "M 100644 inline f.txt\ndata %d\n%s\n", len(content), content)
	}
	gitTestWithStdin(t, root, stream.String(), "fast-import", "--quiet")
	gitTest(t, root, "reset", "-q", "--hard")
	return root
}

// A search is stopped below the GUI: its command is found by its arguments among the running
// commands, and stopped, and it returns ErrCommandStopped, with what it found so far.
func TestHistorySearchStopEndsItsCommand(t *testing.T) {
	const count = 3000
	root := manyCommitsRepo(t, count)
	loader, osCommand, _ := sessionLoader(t, root)
	opts := GetCommitsOptions{FilterText: "marker", HashPool: &utils.StringPool{}}
	tips := sessionTips(t, root)

	argv := HistorySearchArgs(opts)
	stoppedCommands := 0
	found := 0
	err := loader.StreamHistorySearch(opts, tips, nil, func(*models.Commit) bool {
		found++
		if found == 1 {
			// The search is still writing its output here, as the output is longer than the pipe.
			for _, command := range osCommand.RunningCommands().List() {
				if slices.Equal(command.Args, argv) {
					stoppedCommands++
					osCommand.RunningCommands().Stop(command.Id)
				}
			}
		}
		return false
	})
	assert.Equal(t, 1, stoppedCommands, "the running search is found by its arguments")
	assert.ErrorIs(t, err, oscommands.ErrCommandStopped)
	assert.Less(t, found, count, "the search stopped before the end")
}

func TestHistorySearchFindsEveryCommitOfTheManyCommitsRepo(t *testing.T) {
	const count = 50
	root := manyCommitsRepo(t, count)
	loader, _, _ := sessionLoader(t, root)
	found := map[string]bool{}
	subjects := sessionSearch(t, loader, GetCommitsOptions{FilterText: "marker"}, sessionTips(t, root), nil, found)
	assert.Len(t, subjects, count, "every commit adds or removes the marker")
}

// A search that fails is not one that found nothing: its tips must not count as searched.
func TestHistorySearchReportsAFailingCommand(t *testing.T) {
	root := manyCommitsRepo(t, 1)
	loader, _, _ := sessionLoader(t, root)
	opts := GetCommitsOptions{FilterText: "marker", HashPool: &utils.StringPool{}}

	err := loader.StreamHistorySearch(opts, []string{"no-such-revision"}, nil, func(*models.Commit) bool { return false })
	assert.ErrorContains(t, err, "no-such-revision")
}

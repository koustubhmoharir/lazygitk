package helpers

import (
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/hosting_service"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stefanhaller/git-todo-parser/todo"
	"github.com/stretchr/testify/assert"
)

func TestCaptureLocalCommitSelectionRange(t *testing.T) {
	testCases := []struct {
		name          string
		commits       []*models.Commit
		selectedIdx   int
		rangeStartIdx int
		expected      *localCommitSelectionRange
	}{
		{
			name:          "captures selected commit and range start",
			commits:       makeCommits("a", "b"),
			selectedIdx:   1,
			rangeStartIdx: 0,
			expected: &localCommitSelectionRange{
				selectedHash:   "b",
				rangeStartHash: "a",
				mode:           traits.RangeSelectModeSticky,
			},
		},
		{
			name:          "ignores invalid range start index",
			commits:       makeCommits("a"),
			selectedIdx:   0,
			rangeStartIdx: 1,
			expected:      nil,
		},
		{
			name:          "ignores empty selected hash",
			commits:       append(makeCommits("a"), makeTodoCommit(todo.UpdateRef)),
			selectedIdx:   1,
			rangeStartIdx: 0,
			expected:      nil,
		},
		{
			name:          "ignores empty range start hash",
			commits:       append(makeCommits("a"), makeTodoCommit(todo.Exec)),
			selectedIdx:   0,
			rangeStartIdx: 1,
			expected:      nil,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			selectionRange := captureLocalCommitSelectionRange(
				testCase.commits,
				testCase.selectedIdx,
				testCase.rangeStartIdx,
				traits.RangeSelectModeSticky,
			)

			assert.Equal(t, testCase.expected, selectionRange)
		})
	}
}

func TestFindLocalCommitSelectionRange(t *testing.T) {
	type expectation struct {
		selectedIdx   int
		rangeStartIdx int
		found         bool
	}

	selectionRange := localCommitSelectionRange{
		selectedHash:   "b",
		rangeStartHash: "c",
		mode:           traits.RangeSelectModeSticky,
	}

	testCases := []struct {
		name     string
		commits  []*models.Commit
		expected expectation
	}{
		{
			name:    "finds selection after commits are inserted above it",
			commits: makeCommits("new", "a", "b", "c"),
			expected: expectation{
				selectedIdx:   2,
				rangeStartIdx: 3,
				found:         true,
			},
		},
		{
			name:    "finds selection that did not move",
			commits: makeCommits("a", "b", "c"),
			expected: expectation{
				selectedIdx:   1,
				rangeStartIdx: 2,
				found:         true,
			},
		},
		{
			name:     "reports not found when a hash is missing",
			commits:  makeCommits("a", "b"),
			expected: expectation{},
		},
		{
			name: "skips todo entries with the same hash as a selected commit",
			commits: []*models.Commit{
				makeTodoCommitWithHash("b", todo.Revert),
				makeCommits("a")[0],
				makeCommits("b")[0],
				makeCommits("c")[0],
			},
			expected: expectation{
				selectedIdx:   2,
				rangeStartIdx: 3,
				found:         true,
			},
		},
		{
			name: "falls back to a todo entry when the selected commit became one",
			commits: []*models.Commit{
				makeTodoCommitWithHash("b", todo.Pick),
				makeCommits("c")[0],
			},
			expected: expectation{
				selectedIdx:   0,
				rangeStartIdx: 1,
				found:         true,
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			selectedIdx, rangeStartIdx, found := findLocalCommitSelectionRange(testCase.commits, &selectionRange)
			actual := expectation{
				selectedIdx:   selectedIdx,
				rangeStartIdx: rangeStartIdx,
				found:         found,
			}

			assert.Equal(t, testCase.expected, actual)
		})
	}
}

func TestFindNewConflictedCommit(t *testing.T) {
	testCases := []struct {
		name            string
		previousCommits []*models.Commit
		commits         []*models.Commit
		expectedIdx     *int
	}{
		{
			name:            "finds a newly conflicted commit",
			previousCommits: makeCommits("a", "b"),
			commits: []*models.Commit{
				makeCommits("a")[0],
				makeConflictedCommit("b"),
			},
			expectedIdx: lo.ToPtr(1),
		},
		{
			name: "finds a different conflicted commit",
			previousCommits: []*models.Commit{
				makeConflictedCommit("a"),
			},
			commits: []*models.Commit{
				makeConflictedCommit("b"),
			},
			expectedIdx: lo.ToPtr(0),
		},
		{
			name: "ignores the same conflicted commit",
			previousCommits: []*models.Commit{
				makeConflictedCommit("a"),
			},
			commits: []*models.Commit{
				makeConflictedCommit("a"),
			},
			expectedIdx: nil,
		},
		{
			name:            "reports not found when there is no conflict",
			previousCommits: makeCommits("a"),
			commits:         makeCommits("a", "b"),
			expectedIdx:     nil,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			idx := findNewConflictedCommit(testCase.previousCommits, testCase.commits)

			assert.Equal(t, testCase.expectedIdx != nil, idx != nil)
			if idx != nil {
				assert.Equal(t, *testCase.expectedIdx, *idx)
			}
		})
	}
}

func TestGetGithubBaseRemote(t *testing.T) {
	cases := []struct {
		name             string
		githubRemotes    []githubRemoteInfo
		configuredRemote string
		expected         string
	}{
		{
			name:             "configured remote wins",
			githubRemotes:    makeGithubRemoteInfoList("origin", "upstream", "fork"),
			configuredRemote: "fork",
			expected:         "fork",
		},
		{
			name:             "configured remote not in github remotes returns nil",
			githubRemotes:    makeGithubRemoteInfoList("origin"),
			configuredRemote: "missing",
			expected:         "",
		},
		{
			name:             "single github remote is auto-picked",
			githubRemotes:    makeGithubRemoteInfoList("myremote"),
			configuredRemote: "",
			expected:         "myremote",
		},
		{
			name:             "upstream is preferred when multiple github remotes exist",
			githubRemotes:    makeGithubRemoteInfoList("origin", "upstream", "fork"),
			configuredRemote: "",
			expected:         "upstream",
		},
		{
			name:             "no upstream and multiple remotes returns nil",
			githubRemotes:    makeGithubRemoteInfoList("origin", "fork"),
			configuredRemote: "",
			expected:         "",
		},
		{
			name:             "empty list returns nil",
			githubRemotes:    nil,
			configuredRemote: "",
			expected:         "",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result := getGithubBaseRemote(c.githubRemotes, c.configuredRemote)
			if c.expected == "" {
				assert.Nil(t, result)
			} else {
				assert.NotNil(t, result)
				assert.Equal(t, c.expected, result.remote.Name)
			}
		})
	}
}

func TestGetAuthenticatedGithubRemotes(t *testing.T) {
	githubRemotes := []githubRemoteInfo{
		makeGithubRemoteInfo("origin", "github.com"),
		makeGithubRemoteInfo("fork", "github.com"),
		makeGithubRemoteInfo("enterprise", "ghe.example.com"),
		makeGithubRemoteInfo("missing-auth", "no-token.example.com"),
	}

	callsByHost := map[string]int{}
	result := getAuthenticatedGithubRemotes(githubRemotes, func(host string) string {
		callsByHost[host]++
		switch host {
		case "github.com":
			return "github-token"
		case "ghe.example.com":
			return "ghe-token"
		default:
			return ""
		}
	})

	assert.Equal(t, []githubRemoteInfo{
		makeAuthenticatedGithubRemoteInfo("origin", "github.com", "github-token"),
		makeAuthenticatedGithubRemoteInfo("fork", "github.com", "github-token"),
		makeAuthenticatedGithubRemoteInfo("enterprise", "ghe.example.com", "ghe-token"),
	}, result)
	// Two remotes share github.com; the lookup runs only once.
	assert.Equal(t, map[string]int{
		"github.com":           1,
		"ghe.example.com":      1,
		"no-token.example.com": 1,
	}, callsByHost)
}

func TestMarkWorktreeFiles(t *testing.T) {
	worktreePath := filepath.Join("/", "path", "to", "repo")
	worktrees := []*models.Worktree{
		{Path: worktreePath},
		{Path: filepath.Join(worktreePath, "worktree1")},
		{Path: filepath.Join(worktreePath, "dir", "worktree2")},
		{Path: filepath.Join("/", "path", "to", "worktree3")},
	}

	t.Run("marks the files that are worktrees", func(t *testing.T) {
		files := []*models.File{
			{Path: "file"},
			{Path: "worktree1"},
			{Path: "dir/worktree2"},
			{Path: "dir"},
		}

		assert.True(t, markWorktreeFiles(files, worktrees, worktreePath))
		assert.Equal(t, []*models.File{
			{Path: "file"},
			{Path: "worktree1", IsWorktree: true},
			{Path: "dir/worktree2", IsWorktree: true},
			{Path: "dir"},
		}, files)
	})

	t.Run("reports no change when there is nothing to mark", func(t *testing.T) {
		files := []*models.File{{Path: "file"}, {Path: "dir"}}

		assert.False(t, markWorktreeFiles(files, worktrees, worktreePath))
	})

	t.Run("unmarks a file whose worktree is gone", func(t *testing.T) {
		files := []*models.File{{Path: "worktree1", IsWorktree: true}}

		assert.True(t, markWorktreeFiles(files, nil, worktreePath))
		assert.Equal(t, []*models.File{{Path: "worktree1"}}, files)
	})
}

func makeGithubRemoteInfoList(names ...string) []githubRemoteInfo {
	return lo.Map(names, func(name string, _ int) githubRemoteInfo {
		return makeGithubRemoteInfo(name, name)
	})
}

func makeGithubRemoteInfo(name string, webDomain string) githubRemoteInfo {
	return githubRemoteInfo{
		remote: &models.Remote{Name: name},
		serviceInfo: hosting_service.ServiceInfo{
			RepoName:  name,
			WebDomain: webDomain,
		},
	}
}

func makeAuthenticatedGithubRemoteInfo(name string, webDomain string, authToken string) githubRemoteInfo {
	info := makeGithubRemoteInfo(name, webDomain)
	info.authToken = authToken
	return info
}

func makeCommits(hashes ...string) []*models.Commit {
	hashPool := &utils.StringPool{}
	return lo.Map(hashes, func(hash string, _ int) *models.Commit {
		return models.NewCommit(hashPool, models.NewCommitOpts{Hash: hash})
	})
}

func makeTodoCommit(action todo.TodoCommand) *models.Commit {
	return models.NewCommit(&utils.StringPool{}, models.NewCommitOpts{Action: action})
}

func makeTodoCommitWithHash(hash string, action todo.TodoCommand) *models.Commit {
	return models.NewCommit(&utils.StringPool{}, models.NewCommitOpts{Hash: hash, Action: action})
}

func makeConflictedCommit(hash string) *models.Commit {
	return models.NewCommit(&utils.StringPool{}, models.NewCommitOpts{Hash: hash, Status: models.StatusConflicted})
}

// refreshCallbackState is the repo-generation source for the refresh tests.
type refreshCallbackState struct {
	types.IStateAccessor
	generation int
}

func (s *refreshCallbackState) GetRepoGeneration() int { return s.generation }

// refreshCallbackUI runs workers inline and queues UI-thread work in FIFO
// order, so a test can drain it and observe what ran before what.
type refreshCallbackUI struct {
	types.IGuiCommon
	git        *commands.GitCommand
	model      types.Model
	state      *refreshCallbackState
	queue      []func() error
	statusView string
}

func (u *refreshCallbackUI) Git() *commands.GitCommand { return u.git }
func (u *refreshCallbackUI) Model() *types.Model       { return &u.model }
func (u *refreshCallbackUI) State() types.IStateAccessor {
	return u.state
}
func (u *refreshCallbackUI) Views() types.Views              { return types.Views{} }
func (u *refreshCallbackUI) InDemo() bool                    { return false }
func (u *refreshCallbackUI) GetConfig() config.AppConfigurer { return refreshCallbackConfig{} }

// refreshCallbackConfig supplies only the debug flag the refresh reads.
type refreshCallbackConfig struct {
	config.AppConfigurer
}

func (refreshCallbackConfig) GetDebug() bool { return false }

func (u *refreshCallbackUI) SetViewContent(_ *gocui.View, content string) {
	u.statusView = content
}
func (u *refreshCallbackUI) OnUIThread(f func() error)           { u.queue = append(u.queue, f) }
func (u *refreshCallbackUI) OnUIThreadBackground(f func() error) { u.queue = append(u.queue, f) }
func (u *refreshCallbackUI) OnWorker(f func(gocui.Task) error)   { _ = f(nil) }
func (u *refreshCallbackUI) OnWorkerBackground(f func(gocui.Task) error) {
	_ = f(nil)
}

// drain runs the queued UI-thread work in order, including work queued while
// draining.
func (u *refreshCallbackUI) drain(t *testing.T) {
	t.Helper()
	for len(u.queue) > 0 {
		f := u.queue[0]
		u.queue = u.queue[1:]
		if err := f(); err != nil {
			t.Fatal(err)
		}
	}
}

// newRefreshCallbackFixture wires a RefreshHelper to a real temp repo, with a
// STATUS-only refresh so the only scope work is the status view update.
func newRefreshCallbackFixture(t *testing.T) (*RefreshHelper, *refreshCallbackUI) {
	t.Helper()
	f := newNamedCheckoutFixture(t)
	ui := &refreshCallbackUI{
		git: &commands.GitCommand{
			Status:    git_commands.NewStatusCommands(f.ui.git.Branch.GitCommon),
			RepoPaths: f.ui.git.RepoPaths,
		},
		state: &refreshCallbackState{generation: 1},
	}
	ui.model.Branches = []*models.Branch{{Name: "main"}}
	c := &HelperCommon{Common: f.c.Common, IGuiCommon: ui}
	helper := NewRefreshHelper(c, &RefsHelper{c: c}, nil, nil, &WorktreeHelper{c: c}, nil)
	return helper, ui
}

func TestRefreshThenIfRepoUnchangedRunsAfterScopeUpdates(t *testing.T) {
	helper, ui := newRefreshCallbackFixture(t)

	ran := false
	statusAtCallback := ""
	helper.Refresh(types.RefreshOptions{
		Scope: []types.RefreshableView{types.STATUS},
		ThenIfRepoUnchanged: func() {
			ran = true
			statusAtCallback = ui.statusView
		},
	})
	assert.False(t, ran, "callback must be queued, not run inline")

	ui.drain(t)

	assert.True(t, ran)
	assert.Contains(t, statusAtCallback, "main", "callback should observe the refreshed status")
}

func TestRefreshThenIfRepoUnchangedSkippedWhenRepoChanged(t *testing.T) {
	helper, ui := newRefreshCallbackFixture(t)

	ran := false
	helper.Refresh(types.RefreshOptions{
		Scope:               []types.RefreshableView{types.STATUS},
		ThenIfRepoUnchanged: func() { ran = true },
	})

	// A repo switch lands while the refresh's queued work is still pending.
	ui.state.generation++
	ui.drain(t)

	assert.False(t, ran)
	assert.Empty(t, ui.statusView, "the scope's own stale update must be dropped too")
}

func TestRefreshThenIfRepoUnchangedWithDontBlockRepoSwitch(t *testing.T) {
	helper, ui := newRefreshCallbackFixture(t)

	ran := false
	assert.NotPanics(t, func() {
		helper.Refresh(types.RefreshOptions{
			Scope:               []types.RefreshableView{types.STATUS},
			DontBlockRepoSwitch: true,
			ThenIfRepoUnchanged: func() { ran = true },
		})
	})
	ui.drain(t)

	assert.True(t, ran)
}

func TestFindHeadCommitIdx(t *testing.T) {
	hashPool := &utils.StringPool{}
	commit := func(hash string, action todo.TodoCommand) *models.Commit {
		return models.NewCommit(hashPool, models.NewCommitOpts{Hash: hash, Action: action})
	}

	testCases := []struct {
		name     string
		commits  []*models.Commit
		headHash string
		expected int
	}{
		{
			name:     "HEAD below a newer commit of another branch is found by hash",
			commits:  []*models.Commit{commit("aaa", models.ActionNone), commit("bbb", models.ActionNone), commit("ccc", models.ActionNone)},
			headHash: "bbb",
			expected: 1,
		},
		{
			name:     "HEAD not in the list",
			commits:  []*models.Commit{commit("aaa", models.ActionNone), commit("bbb", models.ActionNone)},
			headHash: "ccc",
			expected: -1,
		},
		{
			name:     "TODO row with the same hash is skipped",
			commits:  []*models.Commit{commit("aaa", todo.Pick), commit("aaa", models.ActionNone)},
			headHash: "aaa",
			expected: 1,
		},
		{
			name:     "empty list",
			commits:  nil,
			headHash: "aaa",
			expected: -1,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.expected, findHeadCommitIdx(testCase.commits, testCase.headHash))
		})
	}
}

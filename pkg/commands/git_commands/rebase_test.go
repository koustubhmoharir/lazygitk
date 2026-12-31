package git_commands

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/go-errors/errors"
	"github.com/jesseduffield/lazygit/pkg/app/daemon"
	"github.com/jesseduffield/lazygit/pkg/commands/git_config"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestRebaseRebaseBranch(t *testing.T) {
	type scenario struct {
		testName   string
		arg        string
		gitVersion *GitVersion
		runner     *oscommands.FakeCmdObjRunner
		test       func(error)
	}

	scenarios := []scenario{
		{
			testName:   "successful rebase",
			arg:        "master",
			gitVersion: &GitVersion{2, 26, 0, ""},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"status", "--porcelain=v1", "-z", "--untracked-files=no", "--ignore-submodules=untracked"}, "", nil).
				ExpectGitArgs([]string{"ls-tree", "-r", "-z", "--name-only", "master^{commit}"}, "", nil).
				ExpectGitArgs([]string{"log", "--format=", "--name-only", "--no-renames", "--root", "-m", "-z", "master^{commit}..HEAD^{commit}", "--"}, "", nil).
				ExpectGitArgs([]string{"ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "--no-empty-directory", "-z"}, "", nil).
				ExpectGitArgs([]string{"config", "--type=bool", "--get", "core.ignoreCase"}, "false\n", nil).
				ExpectGitArgs([]string{"rebase", "--interactive", "--no-autostash", "--keep-empty", "--no-autosquash", "--rebase-merges", "master"}, "", nil),
			test: func(err error) {
				assert.NoError(t, err)
			},
		},
		{
			testName:   "unsuccessful rebase",
			arg:        "master",
			gitVersion: &GitVersion{2, 26, 0, ""},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"status", "--porcelain=v1", "-z", "--untracked-files=no", "--ignore-submodules=untracked"}, "", nil).
				ExpectGitArgs([]string{"ls-tree", "-r", "-z", "--name-only", "master^{commit}"}, "", nil).
				ExpectGitArgs([]string{"log", "--format=", "--name-only", "--no-renames", "--root", "-m", "-z", "master^{commit}..HEAD^{commit}", "--"}, "", nil).
				ExpectGitArgs([]string{"ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "--no-empty-directory", "-z"}, "", nil).
				ExpectGitArgs([]string{"config", "--type=bool", "--get", "core.ignoreCase"}, "false\n", nil).
				ExpectGitArgs([]string{"rebase", "--interactive", "--no-autostash", "--keep-empty", "--no-autosquash", "--rebase-merges", "master"}, "", errors.New("error")),
			test: func(err error) {
				assert.Error(t, err)
			},
		},
		{
			testName:   "successful rebase (< 2.26.0)",
			arg:        "master",
			gitVersion: &GitVersion{2, 25, 5, ""},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"status", "--porcelain=v1", "-z", "--untracked-files=no", "--ignore-submodules=untracked"}, "", nil).
				ExpectGitArgs([]string{"ls-tree", "-r", "-z", "--name-only", "master^{commit}"}, "", nil).
				ExpectGitArgs([]string{"log", "--format=", "--name-only", "--no-renames", "--root", "-m", "-z", "master^{commit}..HEAD^{commit}", "--"}, "", nil).
				ExpectGitArgs([]string{"ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "--no-empty-directory", "-z"}, "", nil).
				ExpectGitArgs([]string{"config", "--type=bool", "--get", "core.ignoreCase"}, "false\n", nil).
				ExpectGitArgs([]string{"rebase", "--interactive", "--no-autostash", "--keep-empty", "--no-autosquash", "--rebase-merges", "master"}, "", nil),
			test: func(err error) {
				assert.NoError(t, err)
			},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildRebaseCommands(commonDeps{runner: s.runner, gitVersion: s.gitVersion})
			s.test(instance.RebaseBranch(s.arg))
		})
	}
}

// TestRebaseSkipEditorCommand confirms that SkipEditorCommand injects
// environment variables that suppress an interactive editor
func TestRebaseSkipEditorCommand(t *testing.T) {
	cmdArgs := []string{"git", "blah"}
	runner := oscommands.NewFakeRunner(t).ExpectFunc("matches editor env var", func(cmdObj *oscommands.CmdObj) bool {
		assert.EqualValues(t, cmdArgs, cmdObj.Args())
		envVars := cmdObj.GetEnvVars()
		for _, regexStr := range []string{
			`^VISUAL=.*$`,
			`^EDITOR=.*$`,
			`^GIT_EDITOR=.*$`,
			`^GIT_SEQUENCE_EDITOR=.*$`,
			"^" + daemon.DaemonKindEnvKey + "=" + strconv.Itoa(int(daemon.DaemonKindExitImmediately)) + "$",
		} {
			foundMatch := lo.ContainsBy(envVars, func(envVar string) bool {
				return regexp.MustCompile(regexStr).MatchString(envVar)
			})
			if !foundMatch {
				return false
			}
		}
		return true
	}, "", nil)
	instance := buildRebaseCommands(commonDeps{runner: runner})
	err := instance.runSkipEditorCommand(instance.cmd.New(cmdArgs))
	assert.NoError(t, err)
	runner.CheckForMissingCalls()
}

func TestRebaseDiscardOldFileChanges(t *testing.T) {
	type scenario struct {
		testName               string
		gitConfigMockResponses map[string]string
		commitOpts             []models.NewCommitOpts
		commitIndex            int
		fileName               []string
		runner                 *oscommands.FakeCmdObjRunner
		test                   func(error)
	}

	scenarios := []scenario{
		{
			testName:               "returns error when index outside of range of commits",
			gitConfigMockResponses: nil,
			commitOpts:             []models.NewCommitOpts{},
			commitIndex:            0,
			fileName:               []string{"test999.txt"},
			runner:                 oscommands.NewFakeRunner(t),
			test: func(err error) {
				assert.Error(t, err)
			},
		},
		{
			testName:               "returns error when using gpg",
			gitConfigMockResponses: map[string]string{"commit.gpgSign": "true"},
			commitOpts:             []models.NewCommitOpts{{Name: "commit", Hash: "123456"}},
			commitIndex:            0,
			fileName:               []string{"test999.txt"},
			runner:                 oscommands.NewFakeRunner(t),
			test: func(err error) {
				assert.Error(t, err)
			},
		},
		{
			testName:               "checks out file if it already existed",
			gitConfigMockResponses: nil,
			commitOpts: []models.NewCommitOpts{
				{Name: "commit", Hash: "123456", Parents: []string{"abcdef"}},
				{Name: "commit2", Hash: "abcdef"},
			},
			commitIndex: 0,
			fileName:    []string{"test999.txt"},
			runner: oscommands.NewFakeRunner(t).
				ExpectGitArgs([]string{"status", "--porcelain=v1", "-z", "--untracked-files=no", "--ignore-submodules=untracked"}, "", nil).
				ExpectGitArgs([]string{"ls-tree", "-r", "-z", "--name-only", "abcdef^{commit}"}, "", nil).
				ExpectGitArgs([]string{"log", "--format=", "--name-only", "--no-renames", "--root", "-m", "-z", "abcdef^{commit}..HEAD^{commit}", "--"}, "", nil).
				ExpectGitArgs([]string{"ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "--no-empty-directory", "-z"}, "", nil).
				ExpectGitArgs([]string{"config", "--type=bool", "--get", "core.ignoreCase"}, "false\n", nil).
				ExpectGitArgs([]string{"rebase", "--interactive", "--no-autostash", "--keep-empty", "--no-autosquash", "--rebase-merges", "abcdef"}, "", nil).
				ExpectGitArgs([]string{"ls-tree", "--name-only", "HEAD^", "--", "test999.txt"}, "test999.txt\n", nil).
				ExpectGitArgs([]string{"checkout", "HEAD^", "--", "test999.txt"}, "", nil).
				ExpectGitArgs([]string{"commit", "--amend", "--no-edit", "--allow-empty", "--allow-empty-message"}, "", nil).
				ExpectGitArgs([]string{"rebase", "--continue"}, "", nil),
			test: func(err error) {
				assert.NoError(t, err)
			},
		},
		// test for when the file was created within the commit requires a refactor to support proper mocks
		// currently we'd need to mock out the os.Remove function and that's gonna introduce tech debt
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			instance := buildRebaseCommands(commonDeps{
				runner:     s.runner,
				gitVersion: &GitVersion{2, 26, 0, ""},
				gitConfig:  git_config.NewFakeGitConfig(s.gitConfigMockResponses),
			})

			hashPool := &utils.StringPool{}
			commits := lo.Map(s.commitOpts,
				func(opts models.NewCommitOpts, _ int) *models.Commit { return models.NewCommit(hashPool, opts) })

			s.test(instance.DiscardOldFileChanges(commits, s.commitIndex, s.fileName))
			s.runner.CheckForMissingCalls()
		})
	}
}

// A commit index outside the commits list must be refused with an error, from both
// bounds, before any Git command runs. The runner has no expectations, so a command
// that reached Git would fail the test.
func TestRebaseCommitIndexOutsideCommitsIsRejected(t *testing.T) {
	pool := &utils.StringPool{}
	commits := []*models.Commit{
		models.NewCommit(pool, models.NewCommitOpts{Hash: "1111111111111111111111111111111111111111"}),
		models.NewCommit(pool, models.NewCommitOpts{Hash: "2222222222222222222222222222222222222222"}),
	}
	deps := commonDeps{runner: oscommands.NewFakeRunner(t), gitConfig: git_config.NewFakeGitConfig(nil)}
	rebase := buildRebaseCommands(deps)

	for _, index := range []int{-1, len(commits)} {
		t.Run("BeginInteractiveRebaseForCommit "+strconv.Itoa(index), func(t *testing.T) {
			assert.Error(t, rebase.BeginInteractiveRebaseForCommit(commits, index, false))
		})
	}
	for _, span := range [][2]int{{-1, 0}, {0, -1}, {-1, -1}, {0, len(commits)}, {len(commits), len(commits)}} {
		t.Run("BeginInteractiveRebaseForCommitRange "+strconv.Itoa(span[0])+".."+strconv.Itoa(span[1]), func(t *testing.T) {
			assert.Error(t, rebase.BeginInteractiveRebaseForCommitRange(commits, span[0], span[1], false))
		})
	}
}

package helpers

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_config"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

type rebaseSigningContinuationUI struct {
	*subprocessRebaseUI
	queuedWorkers       int
	commands            [][]string
	subprocessErr       error
	lockRetriesDisabled []bool
	cmds                []*oscommands.CmdObj
	runner              *oscommands.FakeCmdObjRunner
}

func (ui *rebaseSigningContinuationUI) RunSubprocess(cmd *oscommands.CmdObj) (bool, error) {
	ui.commands = append(ui.commands, cmd.Args())
	ui.cmds = append(ui.cmds, cmd)
	ui.lockRetriesDisabled = append(ui.lockRetriesDisabled, cmd.LockRetriesDisabled())
	return ui.subprocessErr == nil, ui.subprocessErr
}

func (ui *rebaseSigningContinuationUI) Refresh(opts types.RefreshOptions) {
	ui.refreshes = append(ui.refreshes, opts)
}

func (ui *rebaseSigningContinuationUI) LogAction(string) {}

// OnUIThread drops the callback: settleOperationFinished queues one on every
// path, and these tests only check how the continuation is run.
func (ui *rebaseSigningContinuationUI) OnUIThread(func() error) {}

func (ui *rebaseSigningContinuationUI) LogCommand(string, bool) {}

func (ui *rebaseSigningContinuationUI) Model() *types.Model { return &types.Model{} }

func (ui *rebaseSigningContinuationUI) WithWaitingStatus(_ string, _ func(gocui.Task) error) error {
	ui.queuedWorkers++
	return nil
}

func newRebaseSigningContinuationHelper(t *testing.T, overrideGpg bool) (*MergeAndRebaseHelper, *rebaseSigningContinuationUI) {
	t.Helper()
	root := t.TempDir()
	gitDir := filepath.Join(root, ".git")
	if !assert.NoError(t, os.MkdirAll(filepath.Join(gitDir, "rebase-merge"), 0o700)) {
		t.FailNow()
	}

	cmn := common.NewDummyCommon()
	cmn.UserConfig().Git.OverrideGpg = overrideGpg
	runner := oscommands.NewFakeRunner(t)
	backend := git_commands.NewGitCommon(cmn, nil, oscommands.NewDummyCmdObjBuilder(runner), oscommands.NewDummyOSCommand(), git_commands.MockRepoPaths(root), nil, nil)
	gitConfig := git_commands.NewConfigCommands(cmn, git_config.NewFakeGitConfig(map[string]string{"commit.gpgSign": "true"}))
	baseUI := &subprocessRebaseUI{
		git:   &commands.GitCommand{Status: git_commands.NewStatusCommands(backend), Rebase: git_commands.NewRebaseCommands(backend, nil, nil), Config: gitConfig, RepoPaths: git_commands.MockRepoPaths(root)},
		state: &subprocessRebaseState{repo: &subprocessRebaseRepoState{}},
	}
	// The continue reads the rebase's todo list through the commit loader, to look for exec lines.
	baseUI.git.Loaders.CommitLoader = git_commands.NewCommitLoader(cmn, nil, baseUI.git.Status.WorkingTreeState, backend)
	ui := &rebaseSigningContinuationUI{subprocessRebaseUI: baseUI, subprocessErr: errors.New("signing prompt failed"), runner: runner}
	helper := NewMergeAndRebaseHelper(&HelperCommon{Common: cmn, IGuiCommon: ui})
	return helper, ui
}

// expectUnmergedQuery makes the fake runner answer the conflict query that runs
// after a failed rebase subprocess.
func expectUnmergedQuery(ui *rebaseSigningContinuationUI, output string) {
	ui.runner.ExpectGitArgs([]string{"diff", "--name-only", "--diff-filter=U", "-z", "--"}, output, nil)
}

func TestRebaseSigningContinueRoutesThroughSubprocess(t *testing.T) {
	helper, ui := newRebaseSigningContinuationHelper(t, false)
	expectUnmergedQuery(ui, "")
	// The second query is the one PromptsToReturn runs below, as gui.go does after a subprocess.
	expectUnmergedQuery(ui, "")
	err := helper.ContinueRebase()
	assert.EqualError(t, err, "signing prompt failed")
	assert.True(t, ui.cmds[0].PromptsToReturn(false, errors.New("signing prompt failed")), "a failure without conflicts waits for Enter")
	ui.runner.CheckForMissingCalls()
	if !assert.Len(t, ui.commands, 1) {
		return
	}
	assert.Equal(t, []string{"git", "rebase", "--continue"}, ui.commands[0])
	assert.Equal(t, []bool{true}, ui.lockRetriesDisabled)
	assert.Zero(t, ui.queuedWorkers)
	assert.Len(t, ui.refreshes, 1)
	assert.True(t, ui.state.repo.started)
}

func TestRebaseSigningSkipRoutesThroughSubprocess(t *testing.T) {
	helper, ui := newRebaseSigningContinuationHelper(t, false)
	expectUnmergedQuery(ui, "")
	err := helper.genericMergeCommand(REBASE_OPTION_SKIP)
	assert.EqualError(t, err, "signing prompt failed")
	if !assert.Len(t, ui.commands, 1) {
		return
	}
	assert.Equal(t, []string{"git", "rebase", "--skip"}, ui.commands[0])
	assert.Equal(t, []bool{true}, ui.lockRetriesDisabled)
	assert.Zero(t, ui.queuedWorkers)
	assert.Len(t, ui.refreshes, 1)
	assert.True(t, ui.state.repo.started)
}

func TestRebaseSigningContinueConflictOpensMenu(t *testing.T) {
	helper, ui := newRebaseSigningContinuationHelper(t, false)
	expectUnmergedQuery(ui, "literal\x00file\x00")
	err := helper.ContinueRebase()
	assert.NoError(t, err)
	if !assert.Len(t, ui.menus, 1, "expected the conflict menu") {
		return
	}
	assert.Equal(t, helper.c.Tr.FoundConflictsTitle, ui.menus[0].Title)
	ui.runner.CheckForMissingCalls()
}

func TestRebaseSigningContinueSuccessDoesNotPrompt(t *testing.T) {
	helper, ui := newRebaseSigningContinuationHelper(t, false)
	ui.subprocessErr = nil
	err := helper.ContinueRebase()
	assert.NoError(t, err)
	if !assert.Len(t, ui.cmds, 1) {
		return
	}
	assert.False(t, ui.cmds[0].PromptsToReturn(true, nil), "a successful continue returns without Enter")
	assert.Empty(t, ui.menus)
	ui.runner.CheckForMissingCalls()
}

func TestRebaseSigningAbortUsesNormalWorker(t *testing.T) {
	helper, ui := newRebaseSigningContinuationHelper(t, false)
	err := helper.genericMergeCommand(REBASE_OPTION_ABORT)
	assert.NoError(t, err)
	assert.Empty(t, ui.commands)
	assert.Equal(t, 1, ui.queuedWorkers)
	assert.Empty(t, ui.refreshes)
	assert.False(t, ui.state.repo.started)
}

func TestRebaseSigningOverrideUsesNormalWorker(t *testing.T) {
	helper, ui := newRebaseSigningContinuationHelper(t, true)
	err := helper.ContinueRebase()
	assert.NoError(t, err)
	assert.Empty(t, ui.commands)
	assert.Equal(t, 1, ui.queuedWorkers)
	assert.Empty(t, ui.refreshes)
	assert.False(t, ui.state.repo.started)
}

// A GPG subprocess is a command the app started, so it returns on success and
// waits for Enter on failure, as no conflict is involved.
func TestGpgSubprocessReturnsOnlyOnFailure(t *testing.T) {
	helper, ui := newRebaseSigningContinuationHelper(t, false)
	cmd := oscommands.NewDummyOSCommand().Cmd.New([]string{"git", "commit", "-S"})
	refresh := types.RefreshOptions{}
	gpg := NewGpgHelper(helper.c)

	ui.subprocessErr = nil
	assert.NoError(t, gpg.withGpgHandling(cmd, git_commands.CommitGpgSign, "", "", nil, refresh, refresh))
	if !assert.Len(t, ui.cmds, 1) {
		return
	}
	assert.False(t, ui.cmds[0].PromptsToReturn(true, nil), "a successful GPG subprocess returns without Enter")

	failure := errors.New("gpg failed")
	ui.subprocessErr = failure
	assert.ErrorIs(t, gpg.withGpgHandling(cmd, git_commands.CommitGpgSign, "", "", nil, refresh, refresh), failure)
	if !assert.Len(t, ui.cmds, 2) {
		return
	}
	assert.True(t, ui.cmds[1].PromptsToReturn(false, failure), "a failed GPG subprocess waits for Enter")
}

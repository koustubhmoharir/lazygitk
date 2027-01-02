package helpers

import (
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
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

type submoduleFollowUI struct {
	types.IGuiCommon
	git        *commands.GitCommand
	generation int
	statuses   []string
	queued     []func() error
	alerts     []string
	toasts     []string
}

type submoduleFollowState struct {
	types.IStateAccessor
	ui *submoduleFollowUI
}

func (s submoduleFollowState) GetRepoGeneration() int    { return s.ui.generation }
func (u *submoduleFollowUI) State() types.IStateAccessor { return submoduleFollowState{ui: u} }
func (u *submoduleFollowUI) Git() *commands.GitCommand   { return u.git }
func (u *submoduleFollowUI) OnUIThread(f func() error)   { u.queued = append(u.queued, f) }
func (u *submoduleFollowUI) Toast(message string)        { u.toasts = append(u.toasts, message) }
func (u *submoduleFollowUI) Alert(title, message string) {
	u.alerts = append(u.alerts, title+"\n"+promptmark.Strip(message))
}

func (u *submoduleFollowUI) RunWithWaitingStatus(message string, task gocui.Task, f func(gocui.Task) error) error {
	u.statuses = append(u.statuses, message)
	return f(task)
}

// submoduleFollowFixture is a parent on main whose branch old records the
// previous commit of its submodules.
type submoduleFollowFixture struct {
	t    *testing.T
	root string
	ui   *submoduleFollowUI
	c    *HelperCommon
}

func newSubmoduleFollowFixture(t *testing.T, submodules ...string) submoduleFollowFixture {
	t.Helper()
	for name, value := range map[string]string{
		"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "protocol.file.allow", "GIT_CONFIG_VALUE_0": "always",
		"GIT_AUTHOR_NAME": "Test", "GIT_AUTHOR_EMAIL": "test@example.invalid",
		"GIT_COMMITTER_NAME": "Test", "GIT_COMMITTER_EMAIL": "test@example.invalid",
	} {
		t.Setenv(name, value)
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "parent")
	namedCheckoutGit(t, dir, "init", "-q", "-b", "main", root)
	namedCheckoutGit(t, root, "commit", "-q", "--allow-empty", "-m", "first")
	for _, name := range submodules {
		lib := filepath.Join(dir, name)
		namedCheckoutGit(t, dir, "init", "-q", "-b", "main", lib)
		submoduleFollowCommit(t, lib, "old")
		namedCheckoutGit(t, root, "submodule", "add", "-q", lib, name)
	}
	namedCheckoutGit(t, root, "commit", "-q", "--allow-empty", "-m", "add submodules")
	namedCheckoutGit(t, root, "branch", "old")
	for _, name := range submodules {
		submoduleFollowCommit(t, filepath.Join(root, name), "new")
		namedCheckoutGit(t, root, "add", name)
	}
	namedCheckoutGit(t, root, "commit", "-q", "--allow-empty", "-m", "update submodules")

	cmn := common.NewDummyCommon()
	git := commands.NewGitCommandAux(cmn, nil, oscommands.NewDummyOSCommand(), git_config.NewFakeGitConfig(nil), git_commands.MockRepoPaths(root))
	ui := &submoduleFollowUI{git: git, generation: 1}
	return submoduleFollowFixture{t: t, root: root, ui: ui, c: &HelperCommon{Common: cmn, IGuiCommon: ui}}
}

func submoduleFollowCommit(t *testing.T, dir, content string) {
	t.Helper()
	assert.NoError(t, os.WriteFile(filepath.Join(dir, "file"), []byte(content+"\n"), 0o600))
	namedCheckoutGit(t, dir, "add", "file")
	namedCheckoutGit(t, dir, "commit", "-qm", content)
}

func (f submoduleFollowFixture) capture() *SubmoduleFollow {
	return CaptureSubmodules(f.c, f.ui.git, f.ui.generation)
}

func (f submoduleFollowFixture) checkoutOld() {
	namedCheckoutGit(f.t, f.root, "checkout", "-q", "old")
}

// finish follows and reports, then runs what was queued on the UI thread.
func (f submoduleFollowFixture) finish(follow *SubmoduleFollow, commandErr error) {
	f.t.Helper()
	follow.Follow(gocui.NewFakeTask(), commandErr)
	follow.Report()
	for _, run := range f.ui.queued {
		assert.NoError(f.t, run())
	}
	f.ui.queued = nil
}

func (f submoduleFollowFixture) content(submodule string) string {
	f.t.Helper()
	content, err := os.ReadFile(filepath.Join(f.root, submodule, "file"))
	assert.NoError(f.t, err)
	return string(content)
}

func (f submoduleFollowFixture) assertSilent() {
	f.t.Helper()
	assert.Empty(f.t, f.ui.alerts)
	assert.Empty(f.t, f.ui.toasts)
}

func TestSubmoduleFollowNothingToDo(t *testing.T) {
	f := newSubmoduleFollowFixture(t)
	follow := f.capture()
	f.checkoutOld()
	f.finish(follow, nil)

	f.assertSilent()
	assert.Empty(t, f.ui.statuses)
}

func TestSubmoduleFollowMoves(t *testing.T) {
	f := newSubmoduleFollowFixture(t, "lib")
	follow := f.capture()
	f.checkoutOld()
	f.finish(follow, nil)

	assert.Equal(t, "old\n", f.content("lib"))
	assert.Equal(t, []string{f.c.Tr.UpdatingSubmodulesStatus}, f.ui.statuses)
	f.assertSilent()
}

func TestSubmoduleFollowReportsFailedAndLeftAlone(t *testing.T) {
	f := newSubmoduleFollowFixture(t, "lib", "own")
	namedCheckoutGit(t, filepath.Join(f.root, "own"), "commit", "-q", "--allow-empty", "-m", "own commit")
	assert.NoError(t, os.WriteFile(filepath.Join(f.root, "lib", "file"), []byte("dirty\n"), 0o600))
	follow := f.capture()
	f.checkoutOld()
	f.finish(follow, nil)

	if !assert.Len(t, f.ui.alerts, 1) {
		return
	}
	assert.Contains(t, f.ui.alerts[0], f.c.Tr.SubmodulesNotUpdatedTitle+"\nlib: ")
	assert.Contains(t, f.ui.alerts[0], "would be overwritten by checkout")
	// With failures, the left-alone line goes into the same alert.
	assert.Contains(t, f.ui.alerts[0], "\nown was not updated, because it was not at the recorded commit before. It is at ")
	assert.Empty(t, f.ui.toasts)
	assert.Equal(t, "dirty\n", f.content("lib"))
	assert.Equal(t, "new\n", f.content("own"))
}

func TestSubmoduleFollowNotAfterAFailedCommand(t *testing.T) {
	f := newSubmoduleFollowFixture(t, "lib")
	follow := f.capture()
	f.checkoutOld()
	f.finish(follow, assert.AnError)

	assert.Equal(t, "new\n", f.content("lib"))
	f.assertSilent()
}

func TestSubmoduleFollowNotInAnotherRepository(t *testing.T) {
	f := newSubmoduleFollowFixture(t, "lib")
	follow := f.capture()
	f.checkoutOld()
	f.ui.generation++
	f.finish(follow, nil)

	assert.Equal(t, "new\n", f.content("lib"))
	f.assertSilent()
}

func TestSubmoduleFollowNotAfterAStop(t *testing.T) {
	f := newSubmoduleFollowFixture(t, "lib")
	follow := f.capture()
	f.checkoutOld()
	head := namedCheckoutGit(t, f.root, "rev-parse", "main")
	assert.NoError(t, os.WriteFile(filepath.Join(f.root, ".git", "MERGE_HEAD"), []byte(head+"\n"), 0o600))
	f.finish(follow, nil)

	assert.Equal(t, "new\n", f.content("lib"))
	f.assertSilent()
}

// An operation that was in progress before the command, such as a bisect, is not
// the command's stop.
func TestSubmoduleFollowDuringAnEarlierOperation(t *testing.T) {
	f := newSubmoduleFollowFixture(t, "lib")
	namedCheckoutGit(t, f.root, "bisect", "start")
	follow := f.capture()
	f.checkoutOld()
	f.finish(follow, nil)

	assert.Equal(t, "old\n", f.content("lib"))
	f.assertSilent()
}

func TestSubmoduleFollowReportsAFailedCapture(t *testing.T) {
	f := newSubmoduleFollowFixture(t, "lib")
	assert.NoError(t, os.WriteFile(filepath.Join(f.root, ".gitmodules"), []byte("[broken\n"), 0o600))
	follow := f.capture()
	namedCheckoutGit(t, f.root, "checkout", "-qf", "old")
	f.finish(follow, nil)

	if !assert.Len(t, f.ui.alerts, 1) {
		return
	}
	assert.Contains(t, f.ui.alerts[0], "The submodules' state could not be read: ")
	assert.Equal(t, "new\n", f.content("lib"))
}

package helpers

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_config"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stefanhaller/git-todo-parser/todo"
	"github.com/stretchr/testify/assert"
)

type commitsRefreshUI struct {
	*refreshCallbackUI
	modes types.Modes
	tree  *context.ContextTree
}

func (self *commitsRefreshUI) Modes() *types.Modes             { return &self.modes }
func (self *commitsRefreshUI) Contexts() *context.ContextTree  { return self.tree }
func (self *commitsRefreshUI) PostRefreshUpdate(types.Context) {}
func (self *commitsRefreshUI) PostRefreshUpdateWithOptions(types.Context, types.OnFocusOpts) {
}
func (self *commitsRefreshUI) AfterLayout(func() error) {}

type commitsRefreshFixture struct {
	t      *testing.T
	root   string
	ui     *commitsRefreshUI
	helper *RefreshHelper
}

func (self *commitsRefreshFixture) git(args ...string) string {
	self.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = self.root
	output, err := cmd.CombinedOutput()
	if err != nil {
		self.t.Fatalf("git %v: %v\n%s", args, err, output)
	}
	return strings.TrimSpace(string(output))
}

// commit makes an empty commit with a date that orders it, and returns its ID.
func (self *commitsRefreshFixture) commit(minute int) string {
	self.t.Helper()
	date := fmt.Sprintf("2020-01-01T10:%02d:00Z", minute)
	self.t.Setenv("GIT_COMMITTER_DATE", date)
	self.t.Setenv("GIT_AUTHOR_DATE", date)
	self.git("commit", "-q", "--allow-empty", "-m", fmt.Sprint(minute))
	return self.git("rev-parse", "HEAD")
}

func newCommitsRefreshFixture(t *testing.T) *commitsRefreshFixture {
	t.Helper()
	f := &commitsRefreshFixture{t: t, root: t.TempDir()}
	f.git("init", "-q", "-b", "main")
	f.git("config", "user.name", "Test")
	f.git("config", "user.email", "test@example.invalid")
	t.Chdir(f.root)

	cmn := common.NewDummyCommon()
	cmn.UserConfig().Git.Log.Order = "date-order"
	cmn.UserConfig().Git.MainBranches = nil
	gitCommand := commands.NewGitCommandAux(cmn, &git_commands.GitVersion{Major: 2, Minor: 51},
		oscommands.NewDummyOSCommand(), git_config.NewFakeGitConfig(nil), git_commands.MockRepoPaths(f.root), nil)
	ui := &commitsRefreshUI{
		refreshCallbackUI: &refreshCallbackUI{git: gitCommand, state: &refreshCallbackState{generation: 1}},
	}
	ui.model.HashPool = &utils.StringPool{}
	ui.model.Authors = map[string]*models.Author{}
	ui.model.BisectInfo = git_commands.NewNullBisectInfo()
	ui.model.MainBranches = git_commands.NewMainBranches(cmn, oscommands.NewDummyCmdObjBuilder(oscommands.NewFakeRunner(t)))
	contextCommon := &context.ContextCommon{Common: cmn, IGuiCommon: ui}
	ui.tree = &context.ContextTree{
		LocalCommits:  context.NewLocalCommitsContext(contextCommon),
		SubCommits:    context.NewSubCommitsContext(contextCommon),
		CommitFiles:   context.NewCommitFilesContext(contextCommon),
		ReflogCommits: context.NewReflogCommitsContext(contextCommon),
	}
	f.ui = ui
	f.helper = &RefreshHelper{c: &HelperCommon{Common: cmn, IGuiCommon: ui, IGetContexts: ui}}
	return f
}

func (self *commitsRefreshFixture) env() refreshEnv {
	return refreshEnv{git: self.ui.git, generation: 1}
}

// refresh loads the commits and publishes them.
func (self *commitsRefreshFixture) refresh() {
	self.t.Helper()
	captured := self.helper.captureCommitsState()
	assert.NoError(self.t, self.helper.refreshCommitsWithLimit(captured, types.KeepCommitSelectionByHash, self.env()))
	self.ui.drain(self.t)
}

func (self *commitsRefreshFixture) listed() []string {
	return lo.Map(self.ui.model.Commits, func(commit *models.Commit, _ int) string { return commit.Hash() })
}

func (self *commitsRefreshFixture) index(hash string) int {
	self.t.Helper()
	index := lo.IndexOf(self.listed(), hash)
	assert.GreaterOrEqual(self.t, index, 0)
	return index
}

// interleave builds two lines that alternate in date order, merged at HEAD, and returns
// the commits of the one that was checked out, oldest first.
func (self *commitsRefreshFixture) interleave() []string {
	self.commit(0)
	self.git("branch", "other")
	main := []string{self.commit(1)}
	self.git("switch", "-q", "other")
	self.commit(2)
	self.git("switch", "-q", "main")
	main = append(main, self.commit(3))
	self.git("switch", "-q", "other")
	self.commit(4)
	self.git("switch", "-q", "main")
	self.t.Setenv("GIT_COMMITTER_DATE", "2020-01-01T10:05:00Z")
	self.git("merge", "-q", "--no-ff", "-m", "merge", "other")
	return main
}

func TestRefreshKeepsTheCommitsOfARunThroughTheGraphToggle(t *testing.T) {
	for _, toSimplified := range []bool{true, false} {
		t.Run(fmt.Sprintf("switching to simplified: %v", toSimplified), func(t *testing.T) {
			f := newCommitsRefreshFixture(t)
			main := f.interleave()
			list := f.ui.tree.LocalCommits
			if !toSimplified {
				list.ToggleSimplifiedGraph()
			}
			f.refresh()
			// A run over two commits that are adjacent in this order only, or spans
			// what it lists between them
			list.SetSelection(f.index(main[1]))
			list.ExpandNonStickyRange(f.index(main[0]) - f.index(main[1]))
			selected := list.SelectedCommitHashes()
			cursorIdx, _, _ := list.GetSelectionRangeAndMode()
			cursor := f.listed()[cursorIdx]

			list.ToggleSimplifiedGraph()
			f.refresh()

			assert.ElementsMatch(t, selected, list.SelectedCommitHashes())
			cursorIdx, _ = list.RawSelectionRange()
			assert.Equal(t, cursor, f.listed()[cursorIdx])
			assert.False(t, list.IsSelectingRange())
			assert.True(t, list.HasCommitSet())
		})
	}
}

func TestRefreshDoesNotAddAFetchedCommitToARun(t *testing.T) {
	f := newCommitsRefreshFixture(t)
	root := f.commit(0)
	low := f.commit(1)
	high := f.commit(3)
	list := f.ui.tree.LocalCommits
	list.SetShowWholeGitGraph(true)
	f.refresh()
	list.SelectCommitHashes([]string{root})
	list.SetSelection(f.index(high))
	list.ExpandNonStickyRange(1)

	// A commit that the list shows between the two
	f.git("switch", "-q", "-c", "fetched", root)
	fetched := f.commit(2)
	f.git("switch", "-q", "main")
	f.refresh()
	assert.Equal(t, []string{high, fetched, low, root}, f.listed())

	assert.ElementsMatch(t, []string{root, low, high}, list.SelectedCommitHashes())
	assert.Equal(t, low, list.GetSelected().Hash())
}

func TestRefreshKeepsARunOfTheSameCommits(t *testing.T) {
	f := newCommitsRefreshFixture(t)
	f.commit(0)
	f.commit(1)
	f.commit(2)
	list := f.ui.tree.LocalCommits
	f.refresh()
	list.ExpandNonStickyRange(1)

	f.commit(3)
	f.refresh()

	assert.True(t, list.IsSelectingRange())
	assert.False(t, list.HasCommitSet())
	_, start, end := list.GetSelectedItems()
	assert.Equal(t, [2]int{1, 2}, [2]int{start, end})
}

func TestRefreshKeepsTheCursorOnItsCommitWithinARow(t *testing.T) {
	f := newCommitsRefreshFixture(t)
	ids := []string{}
	for i := range 6 {
		ids = append(ids, f.commit(i))
	}
	list := f.ui.tree.LocalCommits
	list.ToggleSimplifiedGraph()
	f.refresh()
	list.SetSelection(f.index(ids[2]))
	assert.True(t, list.CursorOnCollapsedRow())

	f.refresh()
	list.ToggleSimplifiedGraph()
	f.refresh()

	assert.Equal(t, ids[2], list.GetSelected().Hash())
}

func TestRefreshDoesNotPublishAfterTheGraphWasSwitched(t *testing.T) {
	for _, on := range []bool{true, false} {
		t.Run(fmt.Sprintf("captured with the graph on: %v", on), func(t *testing.T) {
			f := newCommitsRefreshFixture(t)
			f.commit(0)
			list := f.ui.tree.LocalCommits
			if on {
				list.ToggleSimplifiedGraph()
			}
			captured := f.helper.captureCommitsState()

			list.ToggleSimplifiedGraph()
			assert.NoError(t, f.helper.refreshCommitsWithLimit(captured, types.KeepCommitSelectionByHash, f.env()))
			f.ui.drain(t)

			assert.Empty(t, f.ui.model.Commits)
		})
	}
}

func TestRefreshOfSubCommitsDoesNotPublishOverAnotherView(t *testing.T) {
	f := newCommitsRefreshFixture(t)
	f.commit(0)
	older := f.commit(1)
	newer := f.commit(2)
	view := f.ui.tree.SubCommits
	ref := func(hash string) models.Ref {
		return models.NewCommit(f.ui.model.HashPool, models.NewCommitOpts{Hash: hash})
	}

	for _, s := range []struct {
		ref    string
		oldest string
	}{{older, ""}, {newer, older}} {
		view.SetRange(ref(newer), "")
		captured := f.helper.captureSubCommitState()
		view.SetRange(ref(s.ref), s.oldest)

		assert.NoError(t, f.helper.refreshSubCommitsWithLimit(captured, f.env()))
		f.ui.drain(t)

		assert.Empty(t, f.ui.model.SubCommits)
	}

	captured := f.helper.captureSubCommitState()
	view.SetRange(ref(newer), older)
	assert.NoError(t, f.helper.refreshSubCommitsWithLimit(captured, f.env()))
	f.ui.drain(t)
	assert.NotEmpty(t, f.ui.model.SubCommits)
}

func TestRefreshShowsTheComparedRevisionOnItsOwnRow(t *testing.T) {
	f := newCommitsRefreshFixture(t)
	ids := []string{}
	for i := range 8 {
		ids = append(ids, f.commit(i))
	}
	list := f.ui.tree.LocalCommits
	list.ToggleSimplifiedGraph()

	for _, revision := range []string{"HEAD~3", "not a revision"} {
		f.ui.modes.Diffing.Ref = revision
		f.refresh()

		list.SetSelection(f.index(ids[4]))
		assert.Equal(t, revision != "HEAD~3", list.CursorOnCollapsedRow(), revision)
	}
}

// Starting a rebase puts update-ref entries between the commits of a run.
func TestRunIsRestoredAroundPendingEntries(t *testing.T) {
	pool := &utils.StringPool{}
	commit := func(hash string) *models.Commit {
		return models.NewCommit(pool, models.NewCommitOpts{Hash: hash})
	}
	pending := func(hash string) *models.Commit {
		return models.NewCommit(pool, models.NewCommitOpts{Hash: hash, Status: models.StatusRebasing, Action: todo.Pick})
	}
	f := newCommitsRefreshFixture(t)
	list := f.ui.tree.LocalCommits
	selection := &localCommitSelectionRange{
		selectedHash: "b", rangeStartHash: "a", mode: traits.RangeSelectModeNonSticky,
		run: []*models.Commit{commit("a"), commit("b")},
	}

	keepRunMembership(list, []*models.Commit{pending("a"), pending(""), pending("b")}, selection)

	assert.Equal(t, "a", selection.rangeStartHash)
	assert.Equal(t, traits.RangeSelectModeNonSticky, selection.mode)
	assert.False(t, list.HasCommitSet())
}

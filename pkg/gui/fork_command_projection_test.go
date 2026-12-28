package gui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/keymap"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

func TestForkDefaultPathsDoNotOfferUnrelatedSameKeyActions(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	bindings, _ := gui.GetInitialKeybindings()
	views := make(map[string]bool)
	for _, binding := range bindings {
		if binding.ViewName != "" && forkCommandView(binding.ViewName) {
			views[binding.ViewName] = true
		}
		if !forkCommandView(binding.ViewName) {
			continue
		}
		check := func(key gocui.Key) {
			if !forkMouseKey(key) && key.Mod()&gocui.ModCtrl != 0 && !keymap.AllowsCtrlDefault(binding.CommandID) {
				t.Errorf("%s in %s retains a core Ctrl default: %v", binding.CommandID, binding.ViewName, key)
			}
		}
		for _, key := range binding.Keys {
			check(key)
		}
		for _, path := range binding.CommandPaths {
			for _, key := range path {
				check(key)
			}
		}
	}
	for view := range views {
		var walk func(*keymap.CommandTree, []gocui.Key)
		walk = func(node *keymap.CommandTree, path []gocui.Key) {
			ids := make(map[string]bool)
			for _, binding := range node.Bindings {
				// Mode variants have explicit mutually exclusive live guards.
				if binding.CommandActive == nil {
					ids[binding.CommandID] = true
				}
			}
			if len(ids) > 1 {
				t.Errorf("%s: %s offers unrelated commands %v", view, types.CommandPathLabel(path), ids)
			}
			for _, edge := range node.Children {
				walk(edge.Tree, append(append([]gocui.Key(nil), path...), edge.Key))
			}
		}
		walk(keymap.BuildCommandTree(bindings, view), nil)
	}
}

func newForkKeymapTestGui(t testing.TB) *Gui {
	t.Helper()
	return newForkKeymapTestGuiWithConfig(t, config.NewDummyAppConfig())
}

func newForkKeymapTestGuiWithConfig(t testing.TB, cfg *config.AppConfig) *Gui {
	t.Helper()
	cmn := common.NewDummyCommonWithUserConfigAndAppState(cfg.GetUserConfig(), cfg.GetAppState())
	gui, err := NewGui(cmn, cfg, &git_commands.GitVersion{Major: 2, Minor: 51}, nil, false, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	gui.GetCheatsheetKeybindings()
	return gui
}

func TestForkProjectionKeepsModeRoutesLiveWithoutReusingStageForPatch(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	id := "diff.stage-selection"
	original := &types.Binding{
		CommandID: "diff.primary-selection", ViewName: "main", Description: "Selection action",
		CommandIDFunc: func() string { return id },
		Keys:          []gocui.Key{gocui.NewKeyRune(' ')},
	}
	bindings, err := gui.projectForkBindings([]*types.Binding{original})
	if err != nil {
		t.Fatal(err)
	}
	// Space is a route of its own, after the toggle, so that a commit's built-in view can use it for Text
	// while g h t still toggles (see forkSpaceRouteSplit).
	assert.Len(t, bindings, 8)
	byID := map[string]*types.Binding{}
	for _, binding := range bindings {
		if _, seen := byID[binding.CommandID]; !seen {
			byID[binding.CommandID] = binding
		}
	}
	assert.Equal(t, []string{"g h s"}, byID["diff.stage-selection"].KeyLabels())
	assert.Equal(t, []string{"g h t"}, byID["patch.toggle-selection"].KeyLabels())
	assert.Equal(t, "patch.toggle-selection", bindings[4].CommandID)
	assert.Equal(t, []string{"<space>"}, bindings[5].KeyLabels())
	assert.Equal(t, "patch.toggle-selection", bindings[5].CommandID)
	assert.Nil(t, byID["diff.stage-selection"].GetDisabledReason())
	assert.True(t, byID["patch.toggle-selection"].GetDisabledReason().Inapplicable)
	id = "patch.toggle-selection"
	assert.True(t, byID["diff.stage-selection"].GetDisabledReason().Inapplicable)
	assert.Nil(t, byID["patch.toggle-selection"].GetDisabledReason())
	assert.Equal(t, []gocui.Key{gocui.NewKeyRune(' ')}, original.Keys)
}

func TestForkProjectionContextControlsAndExplicitCommandOverride(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	gui.Config.GetUserConfig().CommandBindings = map[string]config.CommandBindingPaths{
		"diff.commit.worktree": {{"<f6>"}},
	}
	bindings, err := gui.projectForkBindings([]*types.Binding{
		{CommandID: "commit.create", ViewName: "files"},
		{CommandID: "commit.create", ViewName: "main"},
		{CommandID: "navigation.focus-diff", ViewName: "files", Tag: "global"},
		{CommandID: "file.enter", ViewName: "files"},
		{CommandID: "navigation.open-commits", ViewName: "localBranches"},
		{CommandID: "diff.commit.worktree", ViewName: "commits"},
	})
	if err != nil {
		t.Fatal(err)
	}
	assert.Empty(t, bindings[0].KeyLabels(), "commit.create keeps no route in Files: c commits or continues")
	assert.Empty(t, bindings[1].KeyLabels())
	assert.Equal(t, []string{"<enter>"}, bindings[2].KeyLabels(), "Files' Enter inspects, and v is unbound")
	assert.Empty(t, bindings[2].Tag)
	assert.Empty(t, bindings[3].KeyLabels(), "Files inspection must not invoke enterFile's submodule/dir side effects")
	assert.Equal(t, []string{"<enter>"}, bindings[4].KeyLabels())
	assert.Equal(t, []string{"<f6>"}, bindings[5].KeyLabels())
	assert.False(t, bindings[5].DefaultCommand)
}

// Fork: roadmap item 18. Submodules enter on Enter. Worktrees shows its commits
// on Enter, focus-diff keeps only 0 there, and worktree switching is s w.
func TestForkSubmoduleEnterAndWorktreeSwitchRoutes(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	bindings, err := gui.projectForkBindings([]*types.Binding{
		{CommandID: "submodule.enter", ViewName: "submodules"},
		{CommandID: "navigation.focus-diff", ViewName: "worktrees"},
		{CommandID: "worktree.switch", ViewName: "worktrees"},
		{CommandID: "navigation.open-commits", ViewName: "worktrees"},
	})
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, []string{"<enter>"}, bindings[0].KeyLabels())
	assert.Equal(t, []string{"0"}, bindings[1].KeyLabels())
	assert.Equal(t, []string{"s w"}, bindings[2].KeyLabels())
	assert.Equal(t, []string{"<enter>"}, bindings[3].KeyLabels())
}

func TestForkRefreshAliasSharesGlobalIdentityAndOverrides(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	for _, paths := range []config.CommandBindingPaths{nil, {{"<f6>"}}} {
		gui.Config.GetUserConfig().CommandBindings = map[string]config.CommandBindingPaths{"app.refresh": paths}
		bindings, err := gui.projectForkBindings([]*types.Binding{
			{CommandID: "app.refresh"},
			{CommandID: "file.refresh", ViewName: "files"},
		})
		if err != nil {
			t.Fatal(err)
		}
		assert.Len(t, bindings, 2)
		for _, binding := range bindings {
			assert.Equal(t, "app.refresh", binding.CommandID)
			assert.False(t, binding.DefaultCommand)
			if paths == nil {
				assert.Empty(t, binding.KeyLabels())
			} else {
				assert.Equal(t, []string{"<f6>"}, binding.KeyLabels())
			}
		}
	}
}

func TestForkSearchAliasesKeepHistoryLoadingHandlerFirst(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	history, generic := 0, 0
	for _, override := range []bool{false, true} {
		if override {
			gui.Config.GetUserConfig().CommandBindings = map[string]config.CommandBindingPaths{"search.open": {{"<f6>"}}}
		}
		bindings, err := gui.projectForkBindings([]*types.Binding{
			{CommandID: "commit.search", ViewName: "commits", Handler: func() error { history++; return nil }},
			{CommandID: "search.open", ViewName: "commits", Handler: func() error { generic++; return nil }},
		})
		if err != nil {
			t.Fatal(err)
		}
		active := forkApplicableBindings(bindings)
		assert.Len(t, active, 1)
		assert.Equal(t, "search.open", active[0].CommandID)
		if override {
			assert.Equal(t, []string{"<f6>"}, active[0].KeyLabels())
		} else {
			assert.Equal(t, []string{"/"}, active[0].KeyLabels())
		}
		assert.NoError(t, active[0].Handler())
	}
	assert.Equal(t, 2, history)
	assert.Zero(t, generic)
}

func TestForkProjectionStagedDiscardAliasKeepsImmediateUnstage(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	bindings, err := gui.projectForkBindings([]*types.Binding{{CommandID: "diff.discard-selection", ViewName: "secondary", CommandIDFunc: func() string { return "diff.unstage-selection" }}})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, b := range bindings {
		if b.CommandID == "diff.unstage-selection" {
			found = true
			assert.Equal(t, []string{"x"}, b.KeyLabels())
			assert.Nil(t, b.GetDisabledReason())
		} else {
			assert.True(t, b.GetDisabledReason().Inapplicable)
		}
	}
	assert.True(t, found)
}

func TestForkProjectionNamesInactiveActionsByTheirOwnVerb(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	bindings, err := gui.projectForkBindings([]*types.Binding{{CommandID: "diff.primary-selection", ViewName: "main", CommandIDFunc: func() string { return "diff.stage-selection" }, DescriptionFunc: func() string { return "Stage current mode" }, TooltipFunc: func() string { return "Current staging tooltip" }}})
	if err != nil {
		t.Fatal(err)
	}
	labels := map[string]string{}
	for _, b := range bindings {
		labels[b.CommandID] = b.GetDescription()
		if b.CommandID != "diff.stage-selection" {
			assert.NotEqual(t, "Current staging tooltip", b.GetTooltip())
		}
	}
	assert.Equal(t, gui.Tr.ForkUnstageSelection, labels["diff.unstage-selection"])
	assert.Equal(t, gui.Tr.ToggleSelectionForPatch, labels["patch.toggle-selection"])
	assert.Equal(t, gui.Tr.ForkRemovePatchSelection, labels["patch.remove-selection"])
}

func TestForkProjectionLegacyModeKeyStaysLiveWithSpecificOverride(t *testing.T) {
	t.Setenv(config.HonourKeyConfigEnvVar, "1")
	gui := newForkKeymapTestGui(t)
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte("keybinding:\n  universal:\n    select: '<f6>'\ncommandBindings:\n  patch.toggle-selection: [['g', 'p']]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := gui.Config.ReloadUserConfigForRepo([]*config.ConfigFile{{Path: path, Policy: config.ConfigFilePolicyErrorIfMissing}}); err != nil {
		t.Fatal(err)
	}
	gui.Common.SetUserConfig(gui.Config.GetUserConfig())
	id := "diff.stage-selection"
	bindings, err := gui.projectForkBindings([]*types.Binding{{CommandID: "diff.primary-selection", ViewName: "main", CommandIDFunc: func() string { return id }}})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]*types.Binding{}
	for _, b := range bindings {
		byID[b.CommandID] = b
	}
	assert.Equal(t, []string{"<f6>"}, byID["diff.stage-selection"].KeyLabels())
	assert.Equal(t, []string{"g p"}, byID["patch.toggle-selection"].KeyLabels())
	assert.Equal(t, []*types.Binding{byID["diff.stage-selection"]}, forkApplicableBindings(bindings))
	id = "patch.toggle-selection"
	assert.Equal(t, []*types.Binding{byID["patch.toggle-selection"]}, forkApplicableBindings(bindings))
	assert.False(t, byID["patch.toggle-selection"].DefaultCommand)
}

// Fork: item 1 of "browse a commit's files". Commits, Sub-commits, Reflog and Stash open
// the changed files on Enter and the menu of v (d for the changed files, f for every
// file).
func TestForkListingRoutesByPane(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	bindings, err := gui.projectForkBindings([]*types.Binding{
		{CommandID: "navigation.open-diff-files", ViewName: "commits"},
		{CommandID: "navigation.open-tree-files", ViewName: "commits"},
		{CommandID: "selection.commit.toggle", ViewName: "commits"},
		{CommandID: "navigation.open-diff-files", ViewName: "subCommits"},
		{CommandID: "navigation.open-tree-files", ViewName: "subCommits"},
		{CommandID: "navigation.open-diff-files", ViewName: "reflogCommits"},
		{CommandID: "navigation.open-tree-files", ViewName: "reflogCommits"},
		{CommandID: "navigation.open-diff-files", ViewName: "stash"},
		{CommandID: "navigation.open-tree-files", ViewName: "stash"},
		{CommandID: "navigation.open-commits", ViewName: "reflogCommits"},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Commits' Enter is its own route, which steps aside on a collapsed row
	assert.Equal(t, []string{"<enter>"}, bindings[0].KeyLabels())
	assert.Equal(t, []string{"v d"}, bindings[1].KeyLabels())
	bindings = bindings[1:]
	assert.Equal(t, []string{"v f"}, bindings[1].KeyLabels())
	assert.Equal(t, []string{"<space>"}, bindings[2].KeyLabels(), "Space keeps toggling the commit selection in Commits")
	assert.Equal(t, []string{"<enter>", "v d"}, bindings[3].KeyLabels())
	assert.Equal(t, []string{"v f"}, bindings[4].KeyLabels())
	assert.Equal(t, []string{"<enter>", "v d"}, bindings[5].KeyLabels())
	assert.Equal(t, []string{"v f"}, bindings[6].KeyLabels())
	assert.Equal(t, []string{"<enter>", "v d"}, bindings[7].KeyLabels(), "Stash opens its changed files on Enter and under v d")
	assert.Equal(t, []string{"v f"}, bindings[8].KeyLabels(), "Stash lists every file under v f")
	assert.Empty(t, bindings[9].KeyLabels(), "Reflog's Enter opens the changed files, not the sub-commits")
}

// A menu pane must not have a leaf at v next to the menu's children.
func TestForkListingMenuIsAPrefixNode(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	bindings, err := gui.projectForkBindings([]*types.Binding{
		{CommandID: "navigation.open-diff-files", ViewName: "commits"},
		{CommandID: "navigation.open-tree-files", ViewName: "commits"},
		{CommandID: "selection.commit.toggle", ViewName: "commits"},
		{CommandID: "navigation.open-diff-files", ViewName: "subCommits"},
		{CommandID: "navigation.open-tree-files", ViewName: "subCommits"},
		{CommandID: "navigation.open-diff-files", ViewName: "stash"},
		{CommandID: "navigation.open-tree-files", ViewName: "stash"},
	})
	if err != nil {
		t.Fatal(err)
	}
	menuKeys := map[string][]gocui.Key{
		"commits":    {gocui.NewKeyRune('v')},
		"subCommits": {gocui.NewKeyRune('v')},
		"stash":      {gocui.NewKeyRune('v')},
	}
	for view, keys := range menuKeys {
		tree := keymap.BuildCommandTree(bindings, view)
		for _, key := range keys {
			node := commandTreeChild(tree, key)
			if node == nil {
				t.Fatalf("%s: no menu under %s", view, types.CommandPathLabel([]gocui.Key{key}))
			}
			if len(node.Bindings) != 0 {
				t.Errorf("%s: %s is both a leaf and a menu", view, types.CommandPathLabel([]gocui.Key{key}))
			}
			var children []string
			for _, edge := range node.Children {
				children = append(children, config.LabelForKey(edge.Key))
			}
			assert.ElementsMatch(t, []string{"d", "f"}, children, view)
		}
	}
}

func commandTreeChild(tree *keymap.CommandTree, key gocui.Key) *keymap.CommandTree {
	for _, edge := range tree.Children {
		if edge.Key == key {
			return edge.Tree
		}
	}
	return nil
}

// Fork: an explicit legacy goInto makes the changed-files command explicit. The fork's
// listing routes stay default routes, and goInto is a separate explicit route only in
// the panes where upstream bound it.
func TestForkListingExplicitGoIntoIsSeparateFromDefaultRoutes(t *testing.T) {
	t.Setenv(config.HonourKeyConfigEnvVar, "1")
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte("keybinding:\n  universal:\n    goInto: '<enter>'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.NewDummyAppConfigWithKeybindingFile(path)
	if err != nil {
		t.Fatal(err)
	}
	gui := newForkKeymapTestGuiWithConfig(t, cfg)
	var originals []*types.Binding
	for _, view := range []string{"commits", "subCommits", "reflogCommits", "stash"} {
		originals = append(originals, &types.Binding{CommandID: "navigation.open-diff-files", ViewName: view})
	}
	bindings, err := gui.projectForkBindings(originals)
	if err != nil {
		t.Fatal(err)
	}
	routesOf := func(view string, explicit bool) []string {
		var labels []string
		for _, binding := range bindings {
			if binding.ViewName == view && binding.DefaultCommand != explicit {
				labels = append(labels, binding.KeyLabels()...)
			}
		}
		return labels
	}
	assert.Equal(t, []string{"<enter>", "v d"}, routesOf("commits", false), "default routes stay default; Space is the selection toggle in Commits")
	assert.Equal(t, []string{"<enter>"}, routesOf("commits", true), "goInto is explicit in Commits")
	assert.Equal(t, []string{"<enter>"}, routesOf("subCommits", true), "goInto is explicit in Sub-commits")
	assert.Equal(t, []string{"<enter>"}, routesOf("stash", true), "goInto is explicit in Stash")
	assert.Empty(t, routesOf("reflogCommits", true), "Reflog's goInto belongs to open-commits, not the changed files")
	assert.Equal(t, []string{"<enter>", "v d"}, routesOf("reflogCommits", false), "Reflog keeps its menu routes")
}

// Fork: an explicit claim of Space by another command in the same pane (here the
// configured checkout key) wins over the listing menu, as it did over the old bare
// Space route. The explicit leaf must have no explicit descendants, so that the
// prefix menu's explicit-leaf rule keeps the leaf.
func TestForkListingYieldsToExplicitSpaceClaim(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	bindings, err := gui.projectForkBindings([]*types.Binding{
		{CommandID: "navigation.open-diff-files", ViewName: "reflogCommits"},
	})
	if err != nil {
		t.Fatal(err)
	}
	checkout := &types.Binding{CommandID: "commit.checkout-menu", ViewName: "reflogCommits", DefaultCommand: false}
	checkout.SetCommandPaths([][]gocui.Key{{gocui.NewKeyRune(' ')}})
	bindings = append(bindings, checkout)

	tree := keymap.BuildCommandTree(bindings, "reflogCommits")
	node := commandTreeChild(tree, gocui.NewKeyRune(' '))
	if node == nil {
		t.Fatal("no Space route")
	}
	if len(node.Bindings) != 1 || node.Bindings[0] != checkout {
		t.Fatalf("Space should hold only the explicit checkout leaf, got %d bindings", len(node.Bindings))
	}
	assert.False(t, forkExplicitDescendants(node), "the listing menu under Space must stay default so the explicit leaf wins")
}

// Fork: a commit's diff is read-only, so x has no route in its main pane. The custom patch pane keeps
// its discard route, which explains that it can't discard, and the palette lists no discard that x
// would run where it isn't the one that applies.
func TestForkProjectionCommitDiffHasNoDiscardRouteOutsideTheCustomPatch(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	id := "commit.discard-selection"
	for _, view := range []string{"main", "secondary"} {
		bindings, err := gui.projectForkBindings([]*types.Binding{{
			CommandID: "diff.discard-selection", ViewName: view, CommandIDFunc: func() string { return id },
		}})
		if err != nil {
			t.Fatal(err)
		}
		var commitRoutes []*types.Binding
		for _, binding := range bindings {
			if binding.CommandID == "commit.discard-selection" {
				commitRoutes = append(commitRoutes, binding)
			}
		}
		if view == "main" {
			assert.Empty(t, commitRoutes, "the commit's diff has no discard route")
			continue
		}
		if assert.Len(t, commitRoutes, 1) {
			assert.Equal(t, []string{"x"}, commitRoutes[0].KeyLabels())
		}
	}

	// Over a commit's diff no discard route is listed, so the palette has no x entry there either.
	bindings, err := gui.projectForkBindings([]*types.Binding{{
		CommandID: "diff.discard-selection", ViewName: "main", CommandIDFunc: func() string { return id },
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, binding := range bindings {
		if binding.GetDescription() != "" && binding.CommandActive != nil && !binding.CommandActive() {
			t.Errorf("%s is listed while it is not the discard that x runs", binding.CommandID)
		}
	}
}

// Fork: discarding a file's changes from a commit has no key, and a legacy key setting does not
// bring one back. The palette still lists it.
func TestForkProjectionDiscardFileChangesFromACommitHasNoKey(t *testing.T) {
	cfg := config.NewDummyAppConfig()
	cfg.GetUserConfig().CommandBindings = map[string]config.CommandBindingPaths{
		"commit.discard-file-changes": {{"x"}},
	}
	gui := newForkKeymapTestGuiWithConfig(t, cfg)
	bindings, err := gui.projectForkBindings([]*types.Binding{
		{CommandID: "commit.discard-file-changes", ViewName: "commitFiles", Description: "Discard"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if assert.Len(t, bindings, 1) {
		assert.Empty(t, bindings[0].KeyLabels())
		assert.Equal(t, "Discard", bindings[0].GetDescription())
	}
}

// The finder has no key, so the palette is the only place that offers it, by its description.
func TestForkProjectionKeepsTheCommitFinderInThePalette(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	bindings, _ := gui.GetInitialKeybindings()
	found := 0
	for _, binding := range bindings {
		if binding.CommandID != "commit.find-fixup-target" {
			continue
		}
		found++
		assert.Equal(t, "Find the commit these changes belong to", binding.Description)
		assert.Empty(t, binding.KeyLabels())
	}
	assert.Equal(t, 3, found, "Files, and both panes of a working file's diff")
}

type forkTestDiffShower bool

func (s forkTestDiffShower) ShowsBuiltinDiff() bool { return bool(s) }

func TestForkCommandSelectionSpaceRenderer(t *testing.T) {
	assert.False(t, forkSelectionSpaceAllowed(forkTestDiffShower(true)))
	assert.True(t, forkSelectionSpaceAllowed(forkTestDiffShower(false)))
	assert.True(t, forkSelectionSpaceAllowed(struct{}{}))
}

// forkDefaultBinding returns the binding of a command in a view, as the default keymap projects it.
func forkDefaultBinding(t *testing.T, bindings []*types.Binding, id, view string) *types.Binding {
	t.Helper()
	for _, binding := range bindings {
		if binding.CommandID == id && binding.ViewName == view {
			return binding
		}
	}
	t.Fatalf("no %s binding in %q", id, view)
	return nil
}

func TestForkTabAndPaneDefaultRoutes(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	bindings, _ := gui.GetInitialKeybindings()

	// Tab and Shift+Tab move between side panes, and h and l between the tabs of the focused pane.
	assert.Equal(t, []string{"<backtab>"}, forkDefaultBinding(t, bindings, "navigation.panel.previous", "files").KeyLabels())
	assert.Equal(t, []string{"<tab>"}, forkDefaultBinding(t, bindings, "navigation.panel.next", "files").KeyLabels())
	assert.Equal(t, []string{"h"}, forkDefaultBinding(t, bindings, "navigation.panel.previous-tab", "files").KeyLabels())
	assert.Equal(t, []string{"l"}, forkDefaultBinding(t, bindings, "navigation.panel.next-tab", "localBranches").KeyLabels())

	// The global tab commands keep Ctrl+PageUp and Ctrl+PageDown, and t [ and t ] for terminals that keep those.
	assert.Equal(t, []string{"<ctrl+pgdown>", "t ]"}, forkDefaultBinding(t, bindings, "navigation.tab.next", "").KeyLabels())
	assert.Equal(t, []string{"<ctrl+pgup>", "t ["}, forkDefaultBinding(t, bindings, "navigation.tab.previous", "").KeyLabels())
}

func TestForkTabKeysAreNotMainViewPaneKeys(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	bindings, _ := gui.GetInitialKeybindings()

	// In the main view, h, l, Tab and Shift+Tab reach no pane or tab command: they keep their diff and
	// editor meanings there (Design.md).
	tabOrPane := func(id string) bool {
		return strings.HasPrefix(id, "navigation.panel.") || strings.HasPrefix(id, "navigation.tab.")
	}
	for _, binding := range bindings {
		if binding.ViewName != "main" && binding.ViewName != "" {
			continue
		}
		for _, label := range []string{"h", "l", "<tab>", "<backtab>"} {
			if slices.Contains(binding.KeyLabels(), label) {
				assert.False(t, tabOrPane(binding.CommandID), "%s in %q takes %s", binding.CommandID, binding.ViewName, label)
			}
		}
	}
}

func TestForkSnakeKeysAreHAndLWithArrows(t *testing.T) {
	gui := newForkKeymapTestGui(t)
	bindings, _ := gui.GetInitialKeybindings()

	// Snake steers with h and l, and their arrows, whatever the pane keys are.
	assert.Equal(t, []string{"h", "<left>"}, forkDefaultBinding(t, bindings, "game.snake.left", "snake").KeyLabels())
	assert.Equal(t, []string{"l", "<right>"}, forkDefaultBinding(t, bindings, "game.snake.right", "snake").KeyLabels())
}

// A user's keys for either command leave Commits' routes whole.
func TestForkRowEnterRouteKeepsUserKeys(t *testing.T) {
	for _, id := range []string{"navigation.open-diff-files", "history.list-row-commits"} {
		gui := newForkKeymapTestGui(t)
		gui.Config.GetUserConfig().CommandBindings = map[string]config.CommandBindingPaths{id: {{"o"}}}
		bindings, err := gui.projectForkBindings([]*types.Binding{{CommandID: "navigation.open-diff-files", ViewName: "commits"}})
		if err != nil {
			t.Fatal(err)
		}
		assert.Len(t, bindings, 1, id)
	}
}

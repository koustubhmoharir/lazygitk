package gui

import (
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers"
	"github.com/jesseduffield/lazygit/pkg/gui/keymap"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type forkCommandVariant struct{ id, verb string }

// These upstream bindings share a physical key but perform different verbs.
// Separate routes keep their applicability live as the selection/mode changes.
var forkCommandVariants = map[string][]forkCommandVariant{
	"file.toggle-stage": {
		{"file.toggle-stage", "toggle-stage"}, {"conflict.options-menu", "conflict-options"},
	},
	"diff.primary-selection": {
		{"diff.stage-selection", "stage"},
		{"diff.unstage-selection", "unstage"},
		{"patch.toggle-selection", "toggle-patch-selection"},
		{"patch.remove-selection", "remove-from-patch"},
	},
	"diff.discard-selection": {
		{"diff.discard-worktree-selection", "discard"},
		{"commit.discard-selection", "discard-from-commit"},
		{"diff.unstage-selection", "unstage"},
		// Fork: x takes lines in a working file's built-in comparison (fork_working_file_edit.go).
		{"diff.working-file.take", "take"},
	},
}

func (gui *Gui) projectForkBindings(bindings []*types.Binding) ([]*types.Binding, error) {
	output := make([]*types.Binding, 0, len(bindings))
	for _, original := range bindings {
		if !forkCommandView(original.ViewName) {
			output = append(output, original)
			continue
		}
		// Mouse registrations retain native identity and do not become keyboard
		// aliases merely because they share an action ID with a keyboard route.
		var mouseKeys []gocui.Key
		for _, key := range original.Keys {
			if forkMouseKey(key) {
				mouseKeys = append(mouseKeys, key)
			}
		}
		if len(mouseKeys) > 0 {
			mouse := *original
			mouse.Keys = mouseKeys
			output = append(output, &mouse)
			if len(original.Keys) == len(mouseKeys) {
				continue
			}
		}
		variants := forkCommandVariants[original.CommandID]
		if len(variants) == 0 {
			copy := *original
			if original.CommandIDFunc != nil {
				copy.CommandID = original.GetCommandID()
				copy.CommandIDFunc = nil
			}
			if err := gui.projectForkBinding(&copy, original.CommandID); err != nil {
				return nil, err
			}
			output = append(output, &copy)
			if enterRoute := gui.forkRowEnterRouteSplit(&copy); enterRoute != nil {
				// Before the v route, so that labels name Enter first
				output = slices.Insert(output, len(output)-1, enterRoute)
			}
			// Fork: an explicit legacy key of a listing command is its own explicit route,
			// kept apart from the default listing routes (see forkListingLegacyRoutes).
			if legacy := gui.forkListingLegacyRoutes(&copy); len(legacy) > 0 {
				explicitCopy := copy
				explicitCopy.SetCommandPaths(legacy)
				explicitCopy.DefaultCommand = false
				output = append(output, &explicitCopy)
			}
			continue
		}
		for _, variant := range variants {
			// Fork: a commit's diff is read-only, so x has no route there. The custom patch pane
			// keeps its discard route, which explains that it can't discard (commit_diff_actions.go).
			if variant.id == "commit.discard-selection" && original.ViewName != "secondary" {
				continue
			}
			copy := *original
			copy.CommandID, copy.Verb = variant.id, variant.verb
			copy.CommandIDFunc, copy.VerbFunc = nil, nil
			copy.CommandActive = func() bool { return original.GetCommandID() == variant.id }
			gui.labelForkCommandVariant(&copy)
			copy.GetDisabledReason = func() *types.DisabledReason {
				if !copy.CommandActive() {
					return &types.DisabledReason{Text: gui.Tr.NoApplicableCommandsInThisContext, Inapplicable: true}
				}
				if original.GetDisabledReason != nil {
					return original.GetDisabledReason()
				}
				return nil
			}
			if err := gui.projectForkBinding(&copy, original.CommandID); err != nil {
				return nil, err
			}
			if original.CommandID == "diff.discard-selection" {
				forkShowWhileActive(&copy)
			}
			output = append(output, &copy)
			if original.CommandID == "diff.primary-selection" {
				if spaceRoute := gui.forkSpaceRouteSplit(&copy, original.ViewName); spaceRoute != nil {
					output = append(output, spaceRoute)
				}
			}
		}
	}
	return output, nil
}

func (gui *Gui) projectForkBinding(binding *types.Binding, sourceID string) error {
	if binding.CommandID == "commit.search" {
		if _, configured := gui.c.UserConfig().CommandBindings[binding.CommandID]; !configured {
			if _, shared := gui.c.UserConfig().CommandBindings["search.open"]; shared {
				sourceID = "search.open"
			}
		}
	}
	if binding.CommandID == "file.refresh" {
		_, configured, _, err := keymap.ResolvePaths(gui.c.UserConfig(), binding.CommandID, sourceID, binding.ViewName)
		if err != nil {
			return err
		}
		if !configured {
			// Fork: the default Files-only action is an alias of full refresh.
			// Keep its native identity/handler only for explicit legacy overrides.
			binding.CommandID, sourceID = "app.refresh", "app.refresh"
		}
	}
	paths, explicit, known, err := keymap.ResolvePaths(gui.c.UserConfig(), binding.CommandID, sourceID, binding.ViewName)
	if err != nil {
		return err
	}
	if !known {
		paths = forkNavigationPaths(binding.CommandID)
	}
	if forkKeylessCommand(binding.CommandID) {
		// Fork: a legacy key setting does not bring back a command that has no key (Design.md).
		paths, explicit = nil, false
	}
	if forkListingCommand(binding.CommandID) && !gui.forkCommandOverridden(binding.CommandID) {
		// Fork: the listing routes are the fork's default routes, so an explicit
		// legacy goInto does not make them explicit (its own route is added by
		// projectForkBindings). Explicit claims of their keys by other commands win
		// through the usual explicit-leaf rule of the prefix menu.
		paths, explicit = forkListingDefaultRoutes(binding.CommandID, binding.ViewName), false
	}
	if binding.CommandID == "commit.search" {
		// Fork: the history-loading search replaces the generic search handler
		// in Commits. Give native same-key aliases one semantic identity so a
		// single search key does not open a choice between duplicate commands.
		binding.CommandID = "search.open"
	}
	binding.DefaultCommand = !explicit
	if binding.CommandID == "app.refresh" {
		binding.Handler = gui.refreshAllForkState
		binding.Description, binding.Tooltip = gui.Tr.Refresh, gui.Tr.RefreshTooltip
		binding.ShortDescription = ""
		binding.DescriptionFunc, binding.ShortDescriptionFunc, binding.TooltipFunc = nil, nil, nil
	}
	if binding.Tag == "global" && binding.ViewName != "" {
		// A view-owned handler must not appear as an executable global action
		// while the palette is focused on a different pane.
		binding.Tag = ""
	}
	if !explicit {
		if handler := gui.forkSelectedCheckoutHandler(binding.CommandID, binding.ViewName); handler != nil {
			binding.Handler = handler
			// Only the name prompts of commits and tags open a popup; direct
			// checkouts of a branch or remote branch run without one.
			binding.OpensMenu = binding.CommandID == "tag.checkout" || binding.CommandID == "commit.checkout-menu"
		}
		if binding.CommandID == "repo.switch-menu" && binding.ViewName == "" {
			// Fork: in Status, s is for repositories. The global recent-repos
			// binding adds no route; Status's own binding keeps s r.
			paths = nil
		}
		// User-approved exception: x in the staged diff keeps upstream's
		// immediate unstage operation, alongside the explicit unstage path.
		if sourceID == "diff.discard-selection" && binding.CommandID == "diff.unstage-selection" {
			paths = [][]gocui.Key{{gocui.NewKeyRune('x')}}
		}
		if forkInspectionCommand(binding.CommandID) {
			paths = forkInspectionPaths(binding.CommandID, binding.ViewName, paths)
		}
		if strings.HasPrefix(binding.CommandID, "navigation.focus-panel.") {
			// Each numbered jump has the same verb/ID but a different target.
			// Preserve its constructor's individual configured number keys.
			return nil
		}
	}
	binding.SetCommandPaths(paths)
	return nil
}

// forkKeylessCommand reports whether a command has no key by design, and is run from the palette
// alone. Discarding a file's changes from a commit is destructive, so it gets no easy key.
func forkKeylessCommand(id string) bool {
	return id == "commit.discard-file-changes"
}

// forkShowWhileActive lists a route of the shared discard key in the palette only while it is the
// one x runs here. Over a commit's diff none is, so the palette does not offer the key there either
// (Design.md: a commit's diff is read-only). Its description is otherwise the one the route has.
func forkShowWhileActive(binding *types.Binding) {
	active := binding.CommandActive
	previous, static := binding.DescriptionFunc, binding.Description
	binding.DescriptionFunc = func() string {
		if !active() {
			return ""
		}
		if previous != nil {
			return previous()
		}
		return static
	}
}

// forkSpaceRouteSplit separates Space from the other selection routes so the built-in
// comparison can use it for review mode while other renderers retain selection.
func (gui *Gui) forkSpaceRouteSplit(binding *types.Binding, view string) *types.Binding {
	spaceKey, _ := config.KeyFromLabel("space")
	spaceRoute := forkSplitRoute(binding, spaceKey)
	if spaceRoute == nil {
		return nil
	}
	toggles := binding.CommandActive
	spaceRoute.CommandActive = func() bool {
		if !toggles() {
			return false
		}
		if view == "main" {
			return forkSelectionSpaceAllowed(gui.c.Context().CurrentSide())
		}
		return true
	}
	return spaceRoute
}

// forkRowEnterRouteSplit separates Commits' Enter from the other routes to the changed
// files, so that on a collapsed row Enter is history.list-row-commits' alone while v d
// stays. Keys that the user set for either command are left as they are.
func (gui *Gui) forkRowEnterRouteSplit(binding *types.Binding) *types.Binding {
	if binding.CommandID != "navigation.open-diff-files" || binding.ViewName != "commits" ||
		gui.forkCommandOverridden(binding.CommandID) || gui.forkCommandOverridden("history.list-row-commits") {
		return nil
	}
	enterRoute := forkSplitRoute(binding, enterKey())
	if enterRoute == nil {
		return nil
	}
	enterRoute.CommandActive = func() bool {
		return !controllers.EnterListsRowCommits(gui.State.Contexts.LocalCommits)
	}
	return enterRoute
}

// forkSplitRoute moves the single-key route of key to a copy of binding, which it returns,
// or nil when binding has no such route.
func forkSplitRoute(binding *types.Binding, key gocui.Key) *types.Binding {
	keyPath := []gocui.Key{key}
	routes := make([][]gocui.Key, 0, len(binding.Keys)+len(binding.CommandPaths))
	for _, key := range binding.Keys {
		routes = append(routes, []gocui.Key{key})
	}
	routes = append(routes, binding.CommandPaths...)

	var split, others [][]gocui.Key
	for _, path := range routes {
		if slices.Equal(path, keyPath) {
			split = append(split, path)
		} else {
			others = append(others, path)
		}
	}
	if len(split) == 0 {
		return nil
	}
	splitRoute := *binding
	splitRoute.SetCommandPaths(split)
	binding.SetCommandPaths(others)
	return &splitRoute
}

func forkSelectionSpaceAllowed(side any) bool {
	// Space in a folder's page is for the review, as in a commit's page.
	return !showsBuiltinPage(side)
}

func forkCommandView(view string) bool {
	switch view {
	case "", "status", "files", "localBranches", "remotes", "remoteBranches", "tags", "commits", "subCommits", "reflogCommits", "commitFiles", "stash", "worktrees", "submodules", "dirDiff", "main", "secondary", "mergeConflicts", "blame", "extras":
		return true
	}
	return false
}

func forkMouseKey(key gocui.Key) bool {
	return gocui.IsMouseKey(key)
}

func forkInspectionCommand(id string) bool {
	switch id {
	case "file.enter", "remote.view-branches", "navigation.open-commits", "navigation.open-diff-files", "navigation.open-history-file-diff", "navigation.focus-diff", "submodule.enter":
		return true
	}
	return false
}

// forkInspectionPaths chooses the routes of an inspection command in a pane. The
// pane's preferred inspector gets the pane's inspection key, Enter. Other inspectors
// lose their inspection keys but keep their own routes, such as focus-diff's 0 in
// Status.
func forkInspectionPaths(id, view string, paths [][]gocui.Key) [][]gocui.Key {
	if id != forkPreferredInspector(view) {
		return forkWithoutInspectionKeys(paths)
	}
	if view == "files" {
		// Files' focus-diff is the Enter inspector (FilesController.InspectSelected)
		// and only that. 0 belongs to the focus-only navigation.focus-main route, and
		// v opens Files' inspection menu (file.inspect.* in fork_files_inspect_menu.go).
		return [][]gocui.Key{{enterKey()}}
	}
	return append([][]gocui.Key{{enterKey()}}, forkWithoutInspectionKeys(paths)...)
}

func enterKey() gocui.Key {
	return gocui.NewKeyName(gocui.KeyEnter)
}

// forkWithoutInspectionKeys drops the single-key inspection routes (Enter and v)
// from a pane's non-preferred inspector, keeping its own keys such as focus-diff's
// 0 and the v menus of the commit listings. Space is not an inspection key.
// Files' focus-diff keeps no v route: v there is the file.inspect.* menu.
func forkWithoutInspectionKeys(paths [][]gocui.Key) [][]gocui.Key {
	var kept [][]gocui.Key
	for _, path := range paths {
		if len(path) == 1 && (path[0] == enterKey() || path[0] == gocui.NewKeyRune('v')) {
			continue
		}
		kept = append(kept, path)
	}
	return kept
}

// forkListingCommand is the changed-files and full-listing pair (item 1 of
// "browse a commit's files"). Commits, Sub-commits, Reflog and Stash reach the full
// listing by the v menu and the changed files by Enter or v d.
func forkListingCommand(id string) bool {
	return id == "navigation.open-diff-files" || id == "navigation.open-tree-files"
}

// forkCommandOverridden reports whether CommandBindings sets the keys of a command
// itself, which replaces every route the fork gives it.
func (gui *Gui) forkCommandOverridden(id string) bool {
	_, overridden := gui.c.UserConfig().CommandBindings[id]
	return overridden
}

// forkListingDefaultRoutes returns the fork's default routes of a listing command in a
// pane: the Enter and v menu routes, or Stash's Enter.
func forkListingDefaultRoutes(id, view string) [][]gocui.Key {
	defaults, _ := keymap.DefaultPaths(id)
	return forkListingPaths(id, view, defaults)
}

// forkListingLegacyRoutes returns the explicitly configured legacy key (goInto) of
// a listing command, as its own route. Upstream bound goInto to the changed-files
// listing only in Commits, Sub-commits and Stash; in Reflog it opens Sub-commits, so
// no goInto route is given there. Returns nil when the key is not explicit.
func (gui *Gui) forkListingLegacyRoutes(binding *types.Binding) [][]gocui.Key {
	id := binding.CommandID
	if id != "navigation.open-diff-files" || gui.forkCommandOverridden(id) {
		return nil
	}
	switch binding.ViewName {
	case "commits", "subCommits", "stash":
	default:
		return nil
	}
	paths, explicit, known, err := keymap.ResolvePaths(gui.c.UserConfig(), id, id, binding.ViewName)
	if err != nil || !known || !explicit {
		return nil
	}
	return paths
}

// forkListingPaths chooses the routes of a listing command for a pane. Commits,
// Sub-commits, Reflog and Stash use v as the menu prefix: v d lists the changed files
// and v f every file. Their Enter lists the changed files directly. Other panes have
// no listing route.
func forkListingPaths(id, view string, paths [][]gocui.Key) [][]gocui.Key {
	var kept [][]gocui.Key
	for _, path := range paths {
		switch view {
		case "commits", "subCommits", "reflogCommits", "stash":
			if len(path) == 2 && path[0] == gocui.NewKeyRune('v') {
				kept = append(kept, path)
			}
			if id == "navigation.open-diff-files" && len(path) == 1 && path[0] == enterKey() {
				kept = append(kept, path)
			}
		}
	}
	return kept
}

func forkPreferredInspector(view string) string {
	switch view {
	case "localBranches", "remoteBranches", "tags":
		return "navigation.open-commits"
	case "commits", "subCommits", "reflogCommits", "stash":
		return "navigation.open-diff-files"
	case "remotes":
		return "remote.view-branches"
	case "commitFiles":
		return "navigation.open-history-file-diff"
	case "dirDiff":
		return "diff.directory.open"
	// The blame's Enter opens the commit's files, as Commits' does.
	case "blame":
		return "navigation.open-diff-files"
	case "submodules":
		return "submodule.enter"
	case "worktrees":
		return "navigation.open-commits"
	}
	// Status and the views without a listing fall through to focus-diff. Unlike
	// file.enter, this never toggles a directory: it focuses the read-only details
	// already rendered there. Files keeps this route for its non-submodule entries;
	// FilesController.InspectSelected enters a submodule entry itself. Files' Enter
	// is focus-diff, which runs InspectSelected (see WithInspect).
	return "navigation.focus-diff"
}

func forkNavigationPaths(id string) [][]gocui.Key {
	var labels string
	switch id {
	case "navigation.list.previous", "navigation.diff.previous-line", "navigation.conflict.hunk.previous", "navigation.command-log.scroll-up":
		labels = "k <up>"
	case "navigation.list.next", "navigation.diff.next-line", "navigation.conflict.hunk.next", "navigation.command-log.scroll-down":
		labels = "j <down>"
	case "navigation.page.previous", "navigation.command-log.page-up":
		labels = "<pgup>"
	case "navigation.page.next", "navigation.command-log.page-down":
		labels = "<pgdown>"
	case "navigation.list.first", "navigation.diff.first", "navigation.command-log.first":
		labels = "<home>"
	case "navigation.list.last", "navigation.diff.last", "navigation.command-log.last":
		labels = "<end>"
	case "selection.list.extend-up", "selection.diff.extend-up":
		labels = "<shift+up> K"
	case "selection.list.extend-down", "selection.diff.extend-down":
		labels = "<shift+down> J"
	// Fork: Tab and Shift+Tab move between side panes, and h and l between their tabs (side_window_controller.go).
	case "navigation.panel.previous":
		labels = "<backtab>"
	case "navigation.panel.next":
		labels = "<tab>"
	case "navigation.panel.previous-tab":
		labels = "h"
	case "navigation.panel.next-tab":
		labels = "l"
	case "navigation.scroll.left":
		labels = "<alt+left>"
	case "navigation.scroll.right":
		labels = "<alt+right>"
	case "navigation.main.scroll-up":
		labels = "<alt+up> <pgup>"
	case "navigation.main.scroll-down":
		labels = "<alt+down> <pgdown>"
	case "navigation.tree.collapse":
		labels = "<left>"
	case "navigation.tree.expand":
		labels = "<right>"
	case "app.cancel", "navigation.return-files", "navigation.diff.escape", "commit.cancel-drag":
		labels = "<esc>"
	}
	labelList := strings.Fields(labels)
	paths := make([][]gocui.Key, 0, len(labelList))
	for _, label := range labelList {
		key, ok := config.KeyFromLabel(label)
		if !ok {
			panic("invalid fork navigation key: " + label)
		}
		paths = append(paths, []gocui.Key{key})
	}
	return paths
}

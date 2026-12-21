package gui

import (
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/keymap"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// forkContextTree filters after dispatch ownership has been established, so
// removing a navigation action cannot uncover a command it had shadowed.
func forkContextTree(tree *keymap.CommandTree) *keymap.CommandTree {
	out := &keymap.CommandTree{}
	owners := forkApplicableBindings(tree.Bindings)
	for _, b := range owners {
		if forkContextCommand(b) {
			out.Bindings = append(out.Bindings, b)
		}
	}
	out.Fallbacks = tree.Fallbacks
	if len(owners) > 0 && !owners[0].DefaultCommand && !forkExplicitDescendants(tree) {
		return out
	}
	for _, edge := range tree.Children {
		child := forkContextTree(edge.Tree)
		if len(child.Bindings) != 0 || len(child.Children) != 0 {
			out.Children = append(out.Children, keymap.CommandEdge{Key: edge.Key, Tree: child})
		}
	}
	return out
}

func forkContextCommand(b *types.Binding) bool {
	id := b.GetCommandID()
	if id == "" || id == "app.context-menu" {
		return false
	}
	if strings.HasPrefix(id, "navigation.") {
		return forkListingCommand(id) || forkInspectionCommand(id) && (id != "navigation.focus-diff" || b.ViewName == "files")
	}
	if strings.HasPrefix(id, "ui.file-tree.") {
		return true
	}
	if strings.HasPrefix(id, "selection.") || strings.HasPrefix(id, "ui.") || strings.HasPrefix(id, "app.") || strings.HasPrefix(id, "menu.") {
		return false
	}
	if b.ViewName != "" {
		return true
	}
	for _, prefix := range []string{"branch.", "remote.", "repo.fetch", "diff.", "filter.", "search.", "undo.", "redo.", "operation.", "clipboard.", "copy."} {
		if strings.HasPrefix(id, prefix) {
			return true
		}
	}
	return false
}

// Derive the caption from the commands, so remapping a whole prefix
// preserves its meaning. Mixed custom groups have no single semantic role.
var forkGroupNames = map[string]string{
	"v": "Inspect", "d": "Compare and review", "s": "Switch and reset",
	"n": "Create", "c": "Commit and cherry-pick", "z": "Undo and redo",
	"y": "Copy", "g": "Other Git operations", "w": "Filter", "t": "View and tools",
	"e": "External applications",
}

func forkContextGroupDescription(tree *keymap.CommandTree) string {
	if len(tree.Children) == 0 {
		return forkPrefixDescription(tree)
	}
	group := ""
	for _, b := range forkContinuationLeaves(tree) {
		paths, _ := keymap.DefaultPaths(b.GetCommandID())
		name := ""
		for _, path := range paths {
			if len(path) > 1 {
				name = forkGroupNames[config.LabelForKey(path[0])]
				break
			}
		}
		if name == "" || group != "" && group != name {
			return "Commands"
		}
		group = name
	}
	if group == "" {
		return "Commands"
	}
	return group
}

func (gui *Gui) forkItemClick(list types.IListContext, click gocui.ViewMouseBindingOpts) error {
	mgr := gui.State.ContextMgr
	if current := mgr.Current(); current.GetKind() != types.SIDE_CONTEXT && current.GetKind() != types.MAIN_CONTEXT || current == gui.State.Contexts.MergeWorkspace || current == gui.State.Contexts.DiffEditor {
		return nil
	}
	i := list.ViewIndexToModelIndex(click.Y)
	items := list.GetList()
	if i < 0 || i >= items.Len() || list.ModelIndexToViewIndex(i) != click.Y {
		return nil
	}
	v := list.GetView()
	x, y, _, _ := v.Dimensions()
	x += click.X - v.OriginX()
	y += click.Y - v.OriginY()
	start, end := items.GetSelectionRange()
	inside := i >= start && i <= end
	if set := v.SelectedLineSet(); set != nil {
		inside = click.Y >= 0 && click.Y < len(set) && set[click.Y]
		if !inside {
			if multi, ok := list.(interface{ ClearMultiSelection() }); ok {
				multi.ClearMultiSelection()
			}
		}
	}
	if !inside {
		items.SetSelection(i)
	}
	if mgr.Current() != list {
		mgr.Push(list, types.OnFocusOpts{})
	} else {
		list.HandleFocus(types.OnFocusOpts{KeepScrollPosition: true})
	}
	if mgr.Current() != list {
		return nil
	}
	return gui.forkMenuAt(list, &types.MenuAnchor{X: x + 2, Y: y + 1})
}

func (gui *Gui) openForkContextMenu() error {
	list, ok := gui.State.ContextMgr.Current().(types.IListContext)
	if !ok || list.GetKind() != types.SIDE_CONTEXT || list.GetList().Len() == 0 {
		return nil
	}
	v := list.GetView()
	x, y, _, _ := v.Dimensions()
	y += list.ModelIndexToViewIndex(list.GetList().GetSelectedLineIdx()) - v.OriginY()
	return gui.forkMenuAt(list, &types.MenuAnchor{X: x + 4, Y: y + 1})
}

func (gui *Gui) forkMenuAt(list types.IListContext, anchor *types.MenuAnchor) error {
	// A right-click may have just switched views, before the next keybinding reset.
	bindings, _ := gui.GetInitialKeybindingsWithCustomCommands()
	tree := forkContextTree(keymap.BuildCommandTree(bindings, list.GetViewName()))
	if len(tree.Children) == 0 {
		return nil
	}
	// Enter always accepts the selected row in a menu. Start on inspection.
	slices.SortStableFunc(tree.Children, func(a, b keymap.CommandEdge) int {
		rank := func(k gocui.Key) int {
			if k == enterKey() {
				return -1
			}
			if i := strings.Index("vdsncmrupfyzgwte", config.LabelForKey(k)); i >= 0 {
				return i
			}
			return 99
		}
		return rank(a.Key) - rank(b.Key)
	})
	origin := gui.captureForkCommandOrigin()
	flow := &forkPrefixFlow{
		valid:       func() bool { return origin.valid(gui) },
		currentMenu: func() bool { return gui.State.ContextMgr.Current() == gui.State.Contexts.Menu },
		restored:    func() bool { return gui.State.ContextMgr.Current() == origin.context },
		openMenu:    func(opts types.CreateMenuOptions) error { opts.Anchor = anchor; return gui.createMenu(opts) },
		invoke:      gui.callKeybindingHandler, unavailable: gui.Tr.PrefixNothingAvailableNow, contextRoot: true,
	}
	gui.invalidateForkPrefix()
	gui.forkPrefix = flow
	return flow.show(freezeForkCommandTree(tree), nil, nil, nil)
}

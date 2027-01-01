package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: multi-select mode in Branches, Remote branches and Tags (see
// context/fork_ref_multi_select.go). Space toggles the row in the explicit set, or the run in
// progress, and t c clears the set. While a set exists, the commands of the list that act on the
// selected ref are disabled, with the reason that Commits gives; Delete, b f, w a and w d take the
// set. Escape is in forkRefSelectionEscape below.

// refSelectionContext is a ref list that can hold a multi-select set.
type refSelectionContext interface {
	types.Context
	context.RefSetHolder
}

// refSelectionScoped lists the ref commands that act on the selected ref, and so cannot act on a
// set: they are disabled while the set exists (see guardRefSelectionBindings). Not listed: the
// commands that take the selection as a set, Delete (branch.delete-menu, remote-branch.delete,
// tag.delete-menu), b f (branch.fast-forward-selected) and w a and w d (see
// fork_ref_scope_commits.go), and the commands that do not use the selection, such as the sort
// menus, checkout by name, Enter, search and fetch.
var refSelectionScoped = map[string]bool{
	// BranchesController
	"branch.checkout":                     true,
	"branch.create-and-checkout":          true,
	"branch.move-commits-to-new":          true,
	"worktree.create-menu":                true,
	"branch.create-pull-request":          true,
	"branch.pull-request-menu":            true,
	"branch.open-pull-request":            true,
	"branch.copy-pull-request-url":        true,
	"branch.force-checkout":               true,
	"branch.rebase-current-onto-selected": true,
	"branch.merge-selected-into-current":  true,
	"branch.place-at-selected-commit":     true,
	"branch.reset-menu":                   true,
	"branch.reset.hard":                   true,
	"branch.reset.mixed":                  true,
	"branch.reset.soft":                   true,
	"branch.rename":                       true,
	"branch.upstream-menu":                true,
	"tag.create-at-selection":             true,
	"commits.show-selected":               true,
	"filter.ref":                          true,
	"diff.ref.external":                   true,
	"diff.ref.worktree":                   true,
	"diff.ref.since-split":                true,
	"diff.ref.other":                      true,
	// RemoteBranchesController
	"remote-branch.checkout":           true,
	"branch.set-upstream-to-selection": true,
	// TagsController
	"tag.checkout": true,
	"tag.push":     true,
}

// guardRefSelectionBindings is the integration point for the ref lists' selection, applied to the
// bindings of each list's controller. A disabled reason from here takes precedence over the
// command's own reasons, and it is not Inapplicable, so the default key shows it as a toast.
func guardRefSelectionBindings(list refSelectionContext, clearFirst string, bindings []*types.Binding) []*types.Binding {
	for _, binding := range bindings {
		if !refSelectionScoped[binding.CommandID] {
			continue
		}
		upstream := binding.GetDisabledReason
		binding.GetDisabledReason = func() *types.DisabledReason {
			if list.HasRefSet() {
				return &types.DisabledReason{Text: clearFirst}
			}
			if upstream != nil {
				return upstream()
			}
			return nil
		}
	}
	return bindings
}

// refListBindings adds to the bindings of a ref list its comparison keys (fork_compare_keys.go), its
// selection (Space, t c, w a and w d), and the guard of the commands that act on the selected ref.
func refListBindings[T refNamed](c *ControllerCommon, list refScopeList[T], bindings []*types.Binding) []*types.Binding {
	bindings = guardRefSelectionBindings(list, c.Tr.ClearCommitSelectionFirst, append(bindings, refCompareBindings(c, list)...))
	bindings = append(bindings, refSelectionBindings(c, list)...)
	return append(bindings, refScopeCommitBindings(c, list)...)
}

// refSelectionBindings returns Space and t c for a ref list. Space toggles the cursor's row, or the
// run in progress; t c clears the set and keeps a filter, as it does in Commits.
func refSelectionBindings(c *ControllerCommon, list refSelectionContext) []*types.Binding {
	return []*types.Binding{
		{
			CommandID:   "selection.ref.toggle",
			Verb:        "toggle-selection",
			Description: c.Tr.ToggleCommitSelection,
			Handler: func() error {
				list.ToggleRefSelection()
				list.HandleRender()
				return nil
			},
		},
		{
			CommandID:   "selection.ref.clear",
			Verb:        "clear-selection",
			Description: c.Tr.ClearCommitSelection,
			Handler: func() error {
				list.ClearRefSelection()
				c.PostRefreshUpdate(list)
				return nil
			},
			GetDisabledReason: func() *types.DisabledReason {
				if list.MultiSelectActive() {
					return nil
				}
				return &types.DisabledReason{Text: c.Tr.NoItemSelected, Inapplicable: true}
			},
		},
	}
}

// refSetHeldByFocus reports whether the focused pane is a ref list that holds a set.
func refSetHeldByFocus(c *ControllerCommon) bool {
	holder, ok := c.Context().CurrentSide().(context.RefSetHolder)
	return ok && holder.HasRefSet()
}

// forkRefSelectionEscape is the Escape step for the ref lists that comes before upstream's (see
// QuitActions.Escape). It reports whether it handled the key. A lone Shift run is cancelled first,
// then the set is cleared. A filter comes before the set: upstream clears it, and keeps the set. A
// run that is still in progress when the filter goes is dropped rather than joining the set, as
// upstream's own cancel of the run would add it.
func (self *QuitActions) forkRefSelectionEscape() (bool, error) {
	list, ok := self.forkRefsContextIfCurrent()
	if !ok {
		return false, nil
	}
	if list.IsSelectingRange() && !list.HasRefSet() {
		list.ClearRefSelection()
		self.c.PostRefreshUpdate(list)
		return true, nil
	}
	if list.IsFiltering() {
		list.DropRun()
		return false, nil
	}
	if list.MultiSelectActive() {
		list.ClearRefSelection()
		self.c.PostRefreshUpdate(list)
		return true, nil
	}
	return false, nil
}

// forkRefSelectionEscapeEnabled and forkRefSelectionEscapeDescription are the matching parts of
// EscapeEnabled and EscapeDescription. Upstream already covers a run and a filter.
func (self *QuitActions) forkRefSelectionEscapeEnabled() bool {
	list, ok := self.forkRefsContextIfCurrent()
	return ok && list.MultiSelectActive()
}

func (self *QuitActions) forkRefSelectionEscapeDescription() (string, bool) {
	list, ok := self.forkRefsContextIfCurrent()
	if !ok {
		return "", false
	}
	if list.IsSelectingRange() && !list.HasRefSet() {
		return self.c.Tr.ClearCommitSelection, true
	}
	if list.IsFiltering() {
		return "", false
	}
	if list.MultiSelectActive() {
		return self.c.Tr.ClearCommitSelection, true
	}
	return "", false
}

// forkRefsContextIfCurrent returns the ref list when it is the focused one: Branches, Remote
// branches or Tags.
func (self *QuitActions) forkRefsContextIfCurrent() (refSelectionContext, bool) {
	switch self.c.Context().Current().GetKey() {
	case context.LOCAL_BRANCHES_CONTEXT_KEY:
		return self.c.Contexts().Branches, true
	case context.REMOTE_BRANCHES_CONTEXT_KEY:
		return self.c.Contexts().RemoteBranches, true
	case context.TAGS_CONTEXT_KEY:
		return self.c.Contexts().Tags, true
	}
	return nil, false
}

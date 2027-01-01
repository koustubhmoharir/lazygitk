package controllers

import (
	"slices"

	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/modes/filtering"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// Fork: w a and w d in Branches, Remote branches and Tags show the commits of the selected refs
// with their ancestors, or with their descendants. With a set they act on all of it, otherwise on
// the Shift range or the cursor's row. They are the commit scope filters of Commits
// (fork_commit_scope_filters.go) for refs, and the scope holds the full ref names, so that the
// log follows them as w b does (fork_ref_scope_filter.go). The integration points are the
// controllers' GetKeybindings.

// refNamed is a ref list row: it is compared as a pointer, and names its ref by its full name.
type refNamed interface {
	comparable
	FullRefName() string
}

// refScopeList is a ref list whose selection w a and w d act on.
type refScopeList[T refNamed] interface {
	refSelectionContext
	GetSelected() T
	GetSelectedItems() ([]T, int, int)
}

// refScopeCommitBindings returns w a and w d for a ref list.
func refScopeCommitBindings[T refNamed](c *ControllerCommon, list refScopeList[T]) []*types.Binding {
	return []*types.Binding{
		refScopeCommitBinding(c, list, "filter.ref-ancestors", c.Tr.FilterRefAncestors, false),
		refScopeCommitBinding(c, list, "filter.ref-descendants", c.Tr.FilterRefDescendants, true),
	}
}

func refScopeCommitBinding[T refNamed](c *ControllerCommon, list refScopeList[T], commandID string, description string, descendants bool) *types.Binding {
	return &types.Binding{
		CommandID:   commandID,
		Verb:        "filter",
		Description: description,
		Handler: func() error {
			return applyRefCommitScope(c, list, descendants)
		},
		GetDisabledReason: func() *types.DisabledReason {
			if len(refScopeNames(list)) == 0 {
				return &types.DisabledReason{Text: refScopeNoNameReason(c, list), Inapplicable: true}
			}
			return nil
		},
	}
}

// refScopeNoNameReason is why w a and w d have no ref to act on: the cursor is on a detached
// HEAD, which has no ref name, or no ref is selected.
func refScopeNoNameReason[T refNamed](c *ControllerCommon, list refScopeList[T]) string {
	var none T
	if cursor := list.GetSelected(); cursor != none && !context.IsRefFullName(cursor.FullRefName()) {
		return c.Tr.RefScopeDetachedHead
	}
	return c.Tr.CommitScopeSelectRefs
}

// applyRefCommitScope shows the commits of the selected refs, with Commits focused on the tip of
// the cursor's row when that is selected, or else of the first selected ref in list order.
func applyRefCommitScope[T refNamed](c *ControllerCommon, list refScopeList[T], descendants bool) error {
	names := refScopeNames(list)
	if len(names) == 0 {
		return nil
	}
	tip, err := c.Git().Commit.ResolveRefCommitHash(refScopeFocus(list, names))
	if err != nil {
		return err
	}
	return c.Helpers().Mode.SetCommitScopeFilter(filtering.CommitScope{Refs: names, Descendants: descendants}, tip)
}

// refScopeNames returns the full names of the refs that w a and w d act on: the set, including
// the members the list does not show, with the run in progress; otherwise the items the cursor
// covers. A detached HEAD row has no ref name, so it is left out.
func refScopeNames[T refNamed](list refScopeList[T]) []string {
	var names []string
	if list.MultiSelectActive() {
		names = list.SelectedRefNames()
	} else {
		selected, _, _ := list.GetSelectedItems()
		names = lo.Map(selected, func(item T, _ int) string { return item.FullRefName() })
	}
	return lo.Filter(names, func(name string, _ int) bool { return context.IsRefFullName(name) })
}

// refScopeFocus returns the name of the ref whose tip Commits shows: the cursor's row when it is
// one of names, else the first of names in list order among those the list shows, else the first
// of names.
func refScopeFocus[T refNamed](list refScopeList[T], names []string) string {
	var none T
	if cursor := list.GetSelected(); cursor != none && slices.Contains(names, cursor.FullRefName()) {
		return cursor.FullRefName()
	}
	shown, _, _ := list.GetSelectedItems()
	for _, item := range shown {
		if name := item.FullRefName(); slices.Contains(names, name) {
			return name
		}
	}
	return names[0]
}

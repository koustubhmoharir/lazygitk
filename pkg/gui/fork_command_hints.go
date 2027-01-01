package gui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Hints describe the effective routes for this selection. Priority and
// eligibility are independent of registration order and never change dispatch.
// Unlisted commands retain the upstream DisplayOnScreen opt-in.
var itemHints = map[string]struct {
	rank  int
	label string
}{
	// Offered only while commits are selected, and first, as the way out of that state.
	"selection.commit.clear":                     {0, ""},
	"selection.ref.clear":                        {0, ""},
	"file.inspect.resolve":                       {1, "Resolve"},
	"file.inspect.submodule":                     {1, "Enter submodule"},
	"diff.commit.review-merge":                   {2, "Review merge"},
	"diff.history-file.review-merge":             {2, "Review merge"},
	"navigation.open-diff-files":                 {3, "Changed files"},
	"history.list-row-commits":                   {3, "Row commits"},
	"navigation.open-history-file-diff":          {3, "Diff"},
	"file.inspect.diff":                          {3, "Diff"},
	"navigation.open-tree-files":                 {4, "All files"},
	"blame.open":                                 {4, "Blame"},
	"diff.commit.worktree":                       {5, "Compare Work"},
	"diff.history-file.worktree":                 {5, "Compare Work"},
	"file.toggle-stage":                          {6, ""},
	"file.commit-or-continue":                    {7, ""},
	"branch.checkout":                            {8, "Checkout"},
	"commit.checkout-menu":                       {8, "Checkout"},
	"branch.rebase-current-onto-selected":        {9, "Rebase"},
	"branch.rebase-current-onto-selected-commit": {9, "Rebase"},
	"branch.merge-selected-into-current":         {10, "Merge"},
	"branch.update-current":                      {11, "Update current"},
	"branch.update-selected":                     {11, "Update"},
	"app.context-menu":                           {12, "Actions"},
	"history-file.checkout":                      {40, ""},
}

func hintRank(binding *types.Binding) int {
	if spec, ok := itemHints[binding.GetCommandID()]; ok {
		return spec.rank
	}
	for _, label := range binding.KeyLabels() {
		if strings.HasPrefix(label, "e ") {
			return 50
		}
		if strings.Count(label, " ") >= 2 {
			return 40
		}
	}
	if binding.ViewName != "" {
		return 20
	}
	return 30
}

func prioritizeHints(bindings []*types.Binding) []*types.Binding {
	result := slices.Clone(bindings)
	slices.SortStableFunc(result, func(a, b *types.Binding) int { return hintRank(a) - hintRank(b) })
	return result
}

func hintLabel(binding *types.Binding) string {
	if s := itemHints[binding.GetCommandID()].label; s != "" {
		return s
	}
	return binding.GetShortDescription()
}

func effectiveModeHint(bindings []*types.Binding, commandID, description, fallbackDescription string, paletteBindings []*types.Binding) bindingInfo {
	for _, binding := range bindings {
		if binding.GetCommandID() == commandID && (binding.CommandActive == nil || binding.CommandActive()) {
			labels := binding.KeyLabels()
			if len(labels) > 0 {
				return commandHint(binding, description)
			}
		}
	}
	for _, binding := range paletteBindings {
		if binding.GetCommandID() == "app.command-palette" && (binding.CommandActive == nil || binding.CommandActive()) {
			labels := binding.KeyLabels()
			if len(labels) > 0 {
				return commandHint(binding, fallbackDescription)
			}
		}
	}
	return bindingInfo{}
}

// forkFileCommitOrContinueRouted reports whether the bindings of the focused view
// give a key to file.commit-or-continue, the Files route that commits or continues.
func forkFileCommitOrContinueRouted(bindings []*types.Binding) bool {
	for _, binding := range bindings {
		if binding.GetCommandID() == "file.commit-or-continue" && len(binding.KeyLabels()) > 0 {
			return true
		}
	}
	return false
}

func appendModeHint(options []bindingInfo, hint bindingInfo) []bindingInfo {
	if hint.key == "" {
		return options
	}
	return utils.Prepend(options, hint)
}

// commandRoute names a command and the view whose effective key label is shown.
type commandRoute struct {
	commandID string
	view      string
}

// keyTip formats a tip with the effective label of each route. It returns ""
// when any route has no key, so that the tip is dropped rather than naming a
// key that does not exist.
func (gui *Gui) keyTip(format string, routes ...commandRoute) string {
	labels := make([]any, len(routes))
	for i, route := range routes {
		label := gui.c.CommandKeyLabel(route.commandID, route.view)
		if label == "" {
			return ""
		}
		labels[i] = label
	}
	return fmt.Sprintf(format, labels...)
}

func localFirstForkHintBindings(bindings []*types.Binding) []*types.Binding {
	result := make([]*types.Binding, 0, len(bindings))
	for _, binding := range bindings {
		if binding.ViewName != "" {
			result = append(result, binding)
		}
	}
	for _, binding := range bindings {
		if binding.ViewName == "" {
			result = append(result, binding)
		}
	}
	return result
}

func forkHintBindingInContext(binding *types.Binding, view string) bool {
	if binding.ViewName != "" && binding.ViewName != view {
		return false
	}
	return binding.ViewName != "" || forkCommandView(view) || strings.HasPrefix(binding.GetCommandID(), "custom.")
}

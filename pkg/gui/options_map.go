package gui

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

type OptionsMapMgr struct {
	c *helpers.HelperCommon
}

func (gui *Gui) renderContextOptionsMap() {
	// In demos, we render our own content to this view
	if gui.integrationTest != nil && gui.integrationTest.IsDemo() {
		return
	}
	mgr := OptionsMapMgr{c: gui.c}
	if list := gui.State.Contexts.CommitFiles; gui.c.Context().Current() == list && list.Comparison != nil && list.Comparison.Merge != nil {
		hints := make([]string, 0, 4)
		for _, hint := range [][2]string{{"navigation.open-history-file-diff", "Open"}, {"merge.review.filter", "Category"}, {"file.filter-glob", "Glob"}} {
			key := gui.c.CommandKeyLabel(hint[0], list.GetViewName())
			if key == "<enter>" {
				key = "Enter"
			}
			if key != "" {
				hints = append(hints, key+" "+hint[1])
			}
		}
		mgr.renderReviewHints("MERGE", append(hints, "Esc Back"))
		return
	}
	if gui.merge != nil && gui.merge.session != nil && gui.c.Context().Current() == gui.State.Contexts.MergeWorkspace {
		mgr.renderReviewHints(gui.merge.hints())
		return
	}
	mgr.renderContextOptionsMap()
}

// Render the options available for the current context at the bottom of the screen
// STYLE GUIDE: we use the default options fg color for most keybindings. We can
// only use a different color if we're in a specific mode where the user is likely
// to want to press that key. For example, when in cherry-picking mode, we
// want to prominently show the keybinding for pasting commits.
func (self *OptionsMapMgr) renderContextOptionsMap() {
	currentContext := self.c.Context().Current()
	// Fork: diff and blame views teach their selection and editing keys directly.
	if self.diffHints(currentContext) || self.blameHints(currentContext) {
		return
	}

	allBindings, _ := self.c.GetInitialKeybindingsWithCustomCommands()
	view := currentContext.GetViewName()
	// Fork: replaces upstream's key-set filter. The hint rules are in fork_command_hints.go.
	displayBindings := make([]*types.Binding, 0, len(allBindings))
	for _, binding := range allBindings {
		// Normal command compilation owns global core routes only in normal
		// panes. Popup/editor hints retain native custom-command registrations.
		if !forkHintBindingInContext(binding, view) {
			continue
		}
		displayBindings = append(displayBindings, binding)
	}
	// Preserve native local-before-global precedence for aliases and footer order.
	displayBindings = localFirstForkHintBindings(displayBindings)
	displayBindings = deduplicateForkDisplayAliases(displayBindings)
	modeHintBindings := displayBindings

	_, list := currentContext.(types.IListContext)
	bindingsToDisplay := lo.Filter(displayBindings, func(binding *types.Binding, _ int) bool {
		id := binding.GetCommandID()
		_, promoted := itemHints[id]
		if id == "app.context-menu" && (!list || currentContext.GetKind() != types.SIDE_CONTEXT) {
			return false
		}
		if !binding.DisplayOnScreen && !promoted {
			return false
		}
		return len(binding.KeyLabels()) > 0 && !binding.IsDisabled() && binding.GetShortDescription() != ""
	})
	bindingsToDisplay = prioritizeHints(bindingsToDisplay)

	optionsMap := lo.Map(bindingsToDisplay, func(binding *types.Binding, _ int) bindingInfo {
		displayStyle := theme.OptionsFgColor
		if binding.DisplayStyle != nil {
			displayStyle = *binding.DisplayStyle
		}

		keys := binding.KeyLabels()
		return bindingInfo{
			key: keys[0], aliases: keys[1:],
			description: hintLabel(binding),
			style:       displayStyle,
		}
	})

	// Mode-specific local keybindings
	if currentContext.GetKey() == context.LOCAL_COMMITS_CONTEXT_KEY {
		if self.c.Model().BisectInfo.Started() {
			optionsMap = appendModeHint(optionsMap, effectiveModeHint(displayBindings, "bisect.options-menu", self.c.Tr.ViewBisectOptions, "View bisect options", modeHintBindings, style.FgGreen))
		}
	}

	// Mode-specific global keybindings
	if state := self.c.Model().WorkingTreeStateAtLastCommitRefresh; state.Any() {
		optionsMap = appendModeHint(optionsMap, effectiveModeHint(displayBindings, "branch.merge-rebase-menu", state.OptionsMapTitle(self.c.Tr), state.OptionsMapTitle(self.c.Tr), modeHintBindings, style.FgYellow))
		// Fork: c c continues the operation. It is added after g o, so that
		// appendModeHint's prepending puts it first in the options bar. In Files, c
		// is the operation's key (file.commit-or-continue) and is shown itself, so
		// the global hint, which would fall back to the palette key, is left out.
		if !forkFileCommitOrContinueRouted(displayBindings) {
			continueHint := fmt.Sprintf(self.c.Tr.ContinueOperationHint, state.CommandName())
			optionsMap = appendModeHint(optionsMap, effectiveModeHint(displayBindings, "operation.continue-in-progress", continueHint, continueHint, modeHintBindings, style.FgYellow))
		}
	}

	if git := self.c.Git(); git != nil && git.Patch.PatchBuilder.Active() {
		optionsMap = appendModeHint(optionsMap, effectiveModeHint(displayBindings, "patch.options-menu", self.c.Tr.ViewPatchOptions, self.c.Tr.ViewPatchOptions, modeHintBindings, style.FgYellow))
	}

	self.renderOptions(self.formatBindingInfos(optionsMap))
}

func (self *OptionsMapMgr) formatBindingInfos(bindingInfos []bindingInfo) string {
	width := self.c.Views().Options.InnerWidth() - 2 // -2 for some padding
	return fitHints(bindingInfos, width)
}

// Spend the width on distinct commands first. A long item can be skipped
// without hiding every shorter command to its right.
func fitHints(infos []bindingInfo, width int) string {
	const separator = " | "
	const more = "…"
	if width < 1 {
		return ""
	}
	used := 0
	visible := make([]bindingInfo, 0, len(infos))
	for i, info := range infos {
		size := utils.StringWidth(info.description) + 2 + utils.StringWidth(info.key)
		if len(visible) > 0 {
			size += len(separator)
		}
		reserve := 0
		if i < len(infos)-1 || len(visible) < i {
			reserve = len(separator) + 1
		}
		if used+size+reserve > width {
			continue
		}
		visible = append(visible, info)
		used += size
	}
	var parts []string
	omitted := len(visible) < len(infos)
	if omitted {
		used += len(separator) + 1
	}
	for _, info := range visible {
		text := fmt.Sprintf("%s: %s", info.description, info.key)
		for _, alias := range info.aliases {
			if n := 2 + utils.StringWidth(alias); used+n <= width {
				text += ", " + alias
				used += n
			}
		}
		parts = append(parts, info.style.Sprint(text))
	}
	if omitted {
		parts = append(parts, theme.OptionsFgColor.Sprint(more))
	}
	return strings.Join(parts, theme.OptionsFgColor.Sprint(separator))
}

func (self *OptionsMapMgr) renderOptions(options string) {
	self.c.SetViewContent(self.c.Views().Options, options)
}

type bindingInfo struct {
	aliases     []string
	key         string
	description string
	style       style.TextStyle
}

package gui

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

type OptionsMapMgr struct {
	c       *helpers.HelperCommon
	bar     *hintBar
	palette hintPalette
}

func (gui *Gui) renderContextOptionsMap() {
	// In demos, we render our own content to this view
	if gui.integrationTest != nil && gui.integrationTest.IsDemo() {
		return
	}
	mgr := OptionsMapMgr{c: gui.c, bar: &gui.hints, palette: darkHintPalette}
	if gui.terminalHasLightBackground() {
		mgr.palette = lightHintPalette
	}
	if list := gui.State.Contexts.CommitFiles; gui.c.Context().Current() == list && list.Comparison != nil && list.Comparison.Merge != nil {
		hints := make([]bindingInfo, 0, 4)
		for _, hint := range [][2]string{{"navigation.open-history-file-diff", "Open"}, {"merge.review.filter", "Category"}, {"file.filter-glob", "Glob"}} {
			key := gui.c.CommandKeyLabel(hint[0], list.GetViewName())
			if key != "" {
				hints = append(hints, bindingInfo{key: key, description: hint[1], commandID: hint[0]})
			}
		}
		mgr.renderReviewHints("MERGE", append(hints, reviewHint("<esc>", "Back")))
		return
	}
	if gui.merge != nil && gui.merge.session != nil && gui.c.Context().Current() == gui.State.Contexts.MergeWorkspace {
		mgr.renderReviewHints(gui.merge.hints(gui.c.Tr))
		return
	}
	mgr.renderContextOptionsMap()
}

// Render the options available for the current context at the bottom of the screen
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
		return commandHint(binding, hintLabel(binding))
	})

	// Mode-specific local keybindings
	if currentContext.GetKey() == context.LOCAL_COMMITS_CONTEXT_KEY {
		if self.c.Model().BisectInfo.Started() {
			optionsMap = appendModeHint(optionsMap, effectiveModeHint(displayBindings, "bisect.options-menu", self.c.Tr.ViewBisectOptions, "View bisect options", modeHintBindings))
		}
	}

	// Mode-specific global keybindings
	if state := self.c.Model().WorkingTreeStateAtLastCommitRefresh; state.Any() {
		optionsMap = appendModeHint(optionsMap, effectiveModeHint(displayBindings, "branch.merge-rebase-menu", state.OptionsMapTitle(self.c.Tr), state.OptionsMapTitle(self.c.Tr), modeHintBindings))
		// Fork: c c continues the operation. It is added after g o, so that
		// appendModeHint's prepending puts it first in the options bar. In Files, c
		// is the operation's key (file.commit-or-continue) and is shown itself, so
		// the global hint, which would fall back to the palette key, is left out.
		if !forkFileCommitOrContinueRouted(displayBindings) {
			continueHint := fmt.Sprintf(self.c.Tr.ContinueOperationHint, state.CommandName())
			optionsMap = appendModeHint(optionsMap, effectiveModeHint(displayBindings, "operation.continue-in-progress", continueHint, continueHint, modeHintBindings))
		}
	}

	if git := self.c.Git(); git != nil && git.Patch.PatchBuilder.Active() {
		optionsMap = appendModeHint(optionsMap, effectiveModeHint(displayBindings, "patch.options-menu", self.c.Tr.ViewPatchOptions, self.c.Tr.ViewPatchOptions, modeHintBindings))
	}

	// The overflow button offers the same actions as F10, only where that
	// menu has an item to act on. Elsewhere the marker is informational.
	var more *bindingInfo
	if items, ok := currentContext.(types.IListContext); ok && items.GetKind() == types.SIDE_CONTEXT && items.GetList().Len() > 0 {
		more = &bindingInfo{commandID: "app.context-menu"}
	}
	self.renderHints("", optionsMap, more)
}

func (self *OptionsMapMgr) renderReviewHints(mode string, hints []bindingInfo) {
	self.renderHints(mode, hints, nil)
}

func (self *OptionsMapMgr) renderHints(mode string, hints []bindingInfo, more *bindingInfo) {
	view := self.c.Views().Options
	line := self.palette.layoutHints(mode, hints, view.InnerWidth(), more)
	self.bar.spans = line.spans
	self.bar.context = self.c.Context().Current()
	self.c.SetViewContent(view, line.text)
}

// Keep the canonical shortcut separate from its display text. A full command
// path identifies one action, including when the key has several aliases.
type bindingInfo struct {
	key         string
	aliases     []string
	description string
	commandID   string
}

func commandHint(binding *types.Binding, label string) bindingInfo {
	keys := binding.KeyLabels()
	return bindingInfo{key: keys[0], aliases: keys[1:], description: label, commandID: binding.GetCommandID()}
}

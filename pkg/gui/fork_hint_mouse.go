package gui

import (
	"slices"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// The spans are replaced on each draw. Only a press needs a snapshot of
// the selected items, just like the start of a keyboard prefix.
type hintBar struct {
	spans   []hintSpan
	context types.Context
	pressed *hintPress
}

type hintPress struct {
	span    hintSpan
	context types.Context
	origin  *forkCommandOrigin
}

func (bar *hintBar) at(event gocui.ViewMouseBindingOpts) *hintSpan {
	if event.Y == 0 {
		for i, span := range bar.spans {
			if event.X >= span.start && event.X < span.end {
				return &bar.spans[i]
			}
		}
	}
	return nil
}

func (press *hintPress) matches(span *hintSpan, ctx types.Context) bool {
	return press != nil && span != nil && press.context == ctx &&
		press.span.start == span.start && press.span.end == span.end &&
		press.span.info.commandID == span.info.commandID && press.span.info.key == span.info.key &&
		press.span.info.description == span.info.description
}

func (gui *Gui) bindHintMouse() {
	// A replaced menu may reuse the same view and labels.
	gui.hints.pressed = nil
	name := gui.Views.Options.Name()
	gui.SetMouseKeybinding(&gocui.ViewMouseBinding{ViewName: name, Key: gocui.MouseLeft, Handler: func(event gocui.ViewMouseBindingOpts) error {
		bar := &gui.hints
		bar.pressed = nil
		if span := bar.at(event); span != nil && bar.context == gui.State.ContextMgr.Current() {
			origin := gui.captureForkCommandOrigin()
			// Prefixes normally originate behind a popup. A hint can also
			// accept the selected menu row, so pin that selection as well.
			if list, ok := bar.context.(types.IListContext); ok && bar.context != origin.context {
				ids, first, last := list.GetSelectedItemIds()
				origin.selections = append(origin.selections, forkCommandSelection{list, slices.Clone(ids), first, last})
			}
			bar.pressed = &hintPress{*span, bar.context, origin}
		}
		return nil
	}})
	// A drag off the button cancels the gesture, even if it returns.
	gui.SetMouseKeybinding(&gocui.ViewMouseBinding{ViewName: name, Key: gocui.MouseLeft, Modifier: gocui.ModMotion, Handler: func(event gocui.ViewMouseBindingOpts) error {
		if !gui.hints.pressed.matches(gui.hints.at(event), gui.hints.context) {
			gui.hints.pressed = nil
		}
		return nil
	}})
	gui.SetMouseKeybinding(&gocui.ViewMouseBinding{ViewName: name, Key: gocui.MouseRelease, Handler: func(event gocui.ViewMouseBindingOpts) error {
		bar := &gui.hints
		press := bar.pressed
		bar.pressed = nil
		span := bar.at(event)
		if !press.matches(span, bar.context) || bar.context != gui.State.ContextMgr.Current() || !press.origin.valid(gui) {
			return nil
		}
		return gui.activateHint(span.info)
	}})
}

func (gui *Gui) activateHint(info bindingInfo) error {
	if info.key == "" && info.commandID == "app.context-menu" {
		return gui.openForkContextMenu()
	}
	if key, ok := config.KeyFromLabel(info.key); ok && key.IsSet() && !gocui.IsMouseKey(key) {
		return gui.g.DispatchHintKey(key)
	}
	// A path is one action. Resolve its current owner and recheck guards
	// instead of replaying characters through intermediate popup menus.
	view := gui.State.ContextMgr.Current().GetViewName()
	bindings, _ := gui.GetInitialKeybindingsWithCustomCommands()
	for _, binding := range localFirstForkHintBindings(bindings) {
		if forkHintBindingInContext(binding, view) && binding.GetCommandID() == info.commandID &&
			slices.Contains(binding.KeyLabels(), info.key) && forkApplicableNow(binding) {
			return gui.callKeybindingHandler(binding)
		}
	}
	return nil
}

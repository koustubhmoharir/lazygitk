package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: t d a switches the built-in view between the whole file and the context size (see
// ContextLinesController). It is about that view alone, so it is crossed out where the main
// view shows another diff, and its state is a checkbox in the t d menu.

// ToggleWholeFile switches between the whole file and the context size, and re-renders the
// diff with the choice.
func (self *ContextLinesController) ToggleWholeFile() error {
	manager := self.c.State().GetDiffRendererConfigManager()
	manager.ToggleWholeFile()
	if manager.ShowsWholeFile() {
		self.c.Toast(self.c.Tr.DiffWholeFileShown)
	} else {
		self.c.Toast(fmt.Sprintf(self.c.Tr.DiffContextShown, self.c.UserConfig().Git.DiffContextSize))
	}
	return self.rerender()
}

// canToggleWholeFile is the disabled reason for t d a: the switch changes only the built-in
// view, so it applies only while that shows the main view's file.
func (self *ContextLinesController) canToggleWholeFile() *types.DisabledReason {
	if !self.showsBuiltinDiff() {
		return &types.DisabledReason{Text: self.c.Tr.WholeFileNeedsBuiltinDiffReason}
	}
	return nil
}

// CycleLayout moves the built-in view on to its next layout, automatic, side by side or inline, and
// draws the diff again with it, keeping the line the user is reading.
func (self *ContextLinesController) CycleLayout() error {
	self.c.State().GetDiffRendererConfigManager().CycleLayout()
	self.c.Toast(fmt.Sprintf(self.c.Tr.DiffLayoutChanged, self.layoutName()))
	return self.rerender()
}

// canCycleLayout is the disabled reason for the layout key: the layout is the built-in view's alone,
// so the key applies only while that shows the main view's file.
func (self *ContextLinesController) canCycleLayout() *types.DisabledReason {
	if !self.showsBuiltinDiff() {
		return &types.DisabledReason{Text: self.c.Tr.DiffLayoutNeedsBuiltinDiffReason}
	}
	return nil
}

// layoutName names the current layout for the menu and the toast.
func (self *ContextLinesController) layoutName() string {
	switch self.c.State().GetDiffRendererConfigManager().Layout() {
	case config.DiffLayoutSideBySide:
		return self.c.Tr.DiffLayoutSideBySide
	case config.DiffLayoutInline:
		return self.c.Tr.DiffLayoutInline
	default:
		return self.c.Tr.DiffLayoutAutomatic
	}
}

// builtinDiffShower is a side panel whose selected file the built-in view shows as a diff: the
// commit files and the working tree.
type builtinDiffShower interface {
	ShowsBuiltinDiff() bool
}

// showsBuiltinDiff reports whether the main view shows a file in the built-in view, which is
// what the side panel beneath it is showing.
func (self *ContextLinesController) showsBuiltinDiff() bool {
	shower, ok := self.c.Context().CurrentSide().(builtinDiffShower)
	return ok && shower.ShowsBuiltinDiff()
}

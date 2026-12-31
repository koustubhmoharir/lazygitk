package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: t d a switches the built-in view between the whole file and the context size (see
// ContextLinesController). It is about that view alone, so it is crossed out where the main
// view shows another diff, and its state is a checkbox in the t d menu.

// ToggleWholeFile switches between the whole file and the context size, and re-renders the
// diff with the choice.
func (self *ContextLinesController) ToggleWholeFile() error {
	if self.showsCommitView() {
		return self.openCommitViewFileWhole()
	}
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
	if self.showsCommitView() {
		if review := self.focusedCommitViewReview(); review == nil || review.Enter() == context.CommitViewEnterNothing {
			return &types.DisabledReason{Text: self.c.Tr.WholeFileNeedsFileReason}
		}
		return nil
	}
	if !self.showsBuiltinDiff() {
		return &types.DisabledReason{Text: self.c.Tr.WholeFileNeedsBuiltinDiffReason}
	}
	return nil
}

// wholeFileChecked is the state that the menu shows for t d a, which a commit's page doesn't have:
// there the key opens a file.
func (self *ContextLinesController) wholeFileChecked() bool {
	return !self.showsCommitView() && self.c.State().GetDiffRendererConfigManager().ShowsWholeFile()
}

// showsCommitView reports whether the main view shows a commit's page.
func (self *ContextLinesController) showsCommitView() bool {
	return self.c.Contexts().Normal.ShowsCommitView() && self.showsBuiltinDiff()
}

// focusedCommitViewReview returns the review of the focused page, or nil.
func (self *ContextLinesController) focusedCommitViewReview() *context.DiffReview {
	pane := self.c.Contexts().Normal
	// The focused view, or the one a menu is over.
	if self.c.Context().CurrentStatic().GetKey() != pane.GetKey() || pane.Review == nil || pane.Review.Enter == nil {
		return nil
	}
	return pane.Review
}

// openCommitViewFileWhole opens the file under the page's cursor as Enter does, showing the whole
// file, which turns that choice on. A line of the file list opens its file.
func (self *ContextLinesController) openCommitViewFileWhole() error {
	review := self.focusedCommitViewReview()
	if review == nil {
		return nil
	}
	target := review.Target()
	// A folder of Files opens its submodules as Enter does in Files.
	folderPage := self.c.Contexts().Normal.ShowsFolderPage()
	switch {
	case target == nil:
		return nil
	case target.Submodule && !self.c.Contexts().Normal.ShowsWorkingFolder():
		self.c.Toast(self.c.Tr.CommitViewSubmoduleNotOpened)
		return nil
	}
	if target.ListPath != "" {
		target = &context.CommitViewTarget{Path: target.ListPath}
	}
	// The whole file has no folded rows; the row of one stands for the line after it.
	if line := target.Line; line != nil && line.Info.Type == types.DiffLineHunkHeader {
		line.Info.Type = types.DiffLineContext
	}
	manager := self.c.State().GetDiffRendererConfigManager()
	if !manager.ShowsWholeFile() {
		manager.ToggleWholeFile()
		self.c.Toast(self.c.Tr.DiffWholeFileShown)
	}
	pane := self.c.Contexts().Normal
	controller := NewMainViewController(self.c, pane, self.c.Contexts().NormalSecondary)
	if folderPage {
		return controller.enterFolderFile(review, target)
	}
	controller.openCommitViewFile(review, target)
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

// showsBuiltinDiff reports whether the main view shows a file, or a folder's page of its files, in the
// built-in view, which is what the side panel beneath it is showing.
func (self *ContextLinesController) showsBuiltinDiff() bool {
	side := self.c.Context().CurrentSide()
	if shower, ok := side.(builtinFolderPageShower); ok && shower.ShowsBuiltinFolderPage() {
		return true
	}
	shower, ok := side.(builtinDiffShower)
	return ok && shower.ShowsBuiltinDiff()
}

// builtinFolderPageShower is a side panel whose selected folder the built-in view shows as a page of its files.
type builtinFolderPageShower interface {
	ShowsBuiltinFolderPage() bool
}

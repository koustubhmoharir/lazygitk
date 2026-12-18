package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the keys that move between a working file's comparisons in the built-in view. Tab and
// Shift+Tab do it in the focused main view (see gui.stepWorkingFileComparisonByTab); t n d does it there
// and in Files. Elsewhere they keep their meaning.

// workingFileComparisonBindings is Files' t n d, which shows the next comparison of the selected file
// in the built-in view.
func (self *FilesController) workingFileComparisonBindings() []*types.Binding {
	return []*types.Binding{
		{
			CommandID:         "diff.working-file.next-comparison",
			Verb:              "next-comparison",
			Handler:           self.nextWorkingComparison,
			GetDisabledReason: self.nextWorkingComparisonDisabledReason,
			Description:       self.c.Tr.NextWorkingComparison,
		},
	}
}

func (self *FilesController) nextWorkingComparison() error {
	self.context().NextComparison()
	return nil
}

// nextWorkingComparisonDisabledReason says the key does nothing where the built-in view doesn't
// show the selected file's comparisons, so that it is inapplicable there rather than an error.
func (self *FilesController) nextWorkingComparisonDisabledReason() *types.DisabledReason {
	if self.context().ShowsBuiltinDiff() {
		return nil
	}
	return &types.DisabledReason{Text: self.c.Tr.NoWorkingComparisonReason, Inapplicable: true}
}

// nextWorkingComparison moves the focused main view to the next comparison of the working file, and
// reports whether it did: only a main view showing the comparisons has tabs for them.
func (self *MainViewController) nextWorkingComparison() bool {
	if len(self.context.GetView().Tabs) == 0 {
		return false
	}
	self.c.Contexts().Files.NextComparison()
	return true
}

// workingFileReadOnlyReason says why the main view can't stage, unstage or discard the selected lines
// when it shows a working file's comparison, which is read-only for now; nil otherwise.
func (self *MainViewController) workingFileReadOnlyReason() *types.DisabledReason {
	actions, ok := self.diffSource().(*WorkingTreeDiffActions)
	if !ok {
		return nil
	}
	return actions.builtinReadOnlyReason()
}

// stagingDisabledReason is the reason the keys that stage, unstage or edit a hunk are off. Over a
// working file's comparison they are read-only, and the menus show them crossed out with the way
// out as the reason. Space, their single key, does nothing there, since the view has no use for it.
func (self *MainViewController) stagingDisabledReason() *types.DisabledReason {
	if reason := self.workingFileReadOnlyReason(); reason != nil {
		reason.SilentAsSingleKey = true
		return reason
	}
	return self.diffSelectionDisabledReason()
}

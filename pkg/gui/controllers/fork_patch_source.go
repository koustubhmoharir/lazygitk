package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: a patch built from a commit records that commit as its source, PatchBuilder.To. The
// source-editing actions of the custom patch menu rewrite it. Git resolves the source when an
// action starts, so it need not be in the Commits list: a filter may hide it, and a rewrite
// outside lazygit may have moved it. When Git refuses (for example, it is not in the checked-out
// branch's history), the action refuses with that reason, and the menu item shows it as its
// disabled reason. The capture runs in each handler too, because the branch can change while the
// menu is open. See fork_history_target.go.

// patchSourceTarget captures the patch's source as the target of a rewrite.
func (self *CustomPatchOptionsMenuAction) patchSourceTarget() (*historyTarget, error) {
	return captureHistoryTarget(self.c, self.c.Git().Patch.PatchBuilder.To)
}

// patchSourceDisabledReason is the reason the source-editing items are disabled, or nil when the
// source is one that Git can rewrite.
func (self *CustomPatchOptionsMenuAction) patchSourceDisabledReason() *types.DisabledReason {
	if _, err := self.patchSourceTarget(); err != nil {
		return &types.DisabledReason{Text: err.Error()}
	}
	return nil
}

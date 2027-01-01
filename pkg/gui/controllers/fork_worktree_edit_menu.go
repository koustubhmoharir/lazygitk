package controllers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: F2 on a worktree opens "Edit <name>", with Move, Lock or Unlock, and Repair. The operations are in
// helpers/fork_worktree_edit.go. The lock is read from Git when the menu opens.

// lockReasonLimit is how many characters of a lock reason the menu shows before the ellipsis.
const lockReasonLimit = 40

func (self *WorktreesController) editMenu(worktree *models.Worktree) error {
	lock, err := self.c.Git().Worktree.LockOf(worktree.Path)
	if err != nil {
		return err
	}

	return self.c.Menu(types.CreateMenuOptions{
		Title: fmt.Sprintf(self.c.Tr.EditWorktreeMenuTitle, worktree.Name),
		Items: []*types.MenuItem{
			self.worktreeMoveItem(worktree, lock),
			self.worktreeLockItem(worktree, lock),
			self.worktreeRepairItem(worktree),
		},
	})
}

func (self *WorktreesController) worktreeMoveItem(worktree *models.Worktree, lock git_commands.WorktreeLock) *types.MenuItem {
	return &types.MenuItem{
		Label:     self.c.Tr.WorktreeMove,
		CommandID: "worktree.edit-menu.move",
		Verb:      "move",
		OnPress: func() error {
			self.c.Helpers().Worktree.OpenMoveWorktreePrompt(worktree)
			return nil
		},
		DisabledReason: self.worktreeMoveDisabledReason(worktree, lock),
		Keys:           menuKey('m'),
	}
}

func (self *WorktreesController) worktreeMoveDisabledReason(worktree *models.Worktree, lock git_commands.WorktreeLock) *types.DisabledReason {
	tr := self.c.Tr
	switch {
	case worktree.IsMain:
		return &types.DisabledReason{Text: tr.WorktreeMoveDisabledMain}
	case lock.Locked:
		return &types.DisabledReason{Text: tr.WorktreeMoveDisabledLocked}
	case worktree.IsPathMissing:
		return &types.DisabledReason{Text: tr.WorktreeMoveDisabledMissing}
	case worktree.GitDir != "" && git_commands.HasSubmoduleModules(worktree.GitDir):
		return &types.DisabledReason{Text: tr.WorktreeMoveDisabledSubmodules}
	}
	return nil
}

// worktreeLockItem locks the worktree, or unlocks it when it is locked. The unlock item names the reason.
func (self *WorktreesController) worktreeLockItem(worktree *models.Worktree, lock git_commands.WorktreeLock) *types.MenuItem {
	tr := self.c.Tr
	if worktree.IsMain {
		return &types.MenuItem{
			Label:          tr.WorktreeLock,
			CommandID:      "worktree.edit-menu.lock",
			Verb:           "lock",
			DisabledReason: &types.DisabledReason{Text: tr.WorktreeLockDisabledMain},
			Keys:           menuKey('l'),
		}
	}
	if lock.Locked {
		label := tr.WorktreeUnlock
		if reason := shortLockReason(lock.Reason); reason != "" {
			label = fmt.Sprintf(tr.WorktreeUnlockWithReason, reason)
		}
		return &types.MenuItem{
			Label:     label,
			CommandID: "worktree.edit-menu.unlock",
			Verb:      "unlock",
			Tooltip:   tr.WorktreeLockTooltip,
			OnPress:   func() error { return self.c.Helpers().Worktree.UnlockWorktree(worktree) },
			Keys:      menuKey('l'),
		}
	}
	return &types.MenuItem{
		Label:     tr.WorktreeLock,
		CommandID: "worktree.edit-menu.lock",
		Verb:      "lock",
		Tooltip:   tr.WorktreeLockTooltip,
		OnPress:   func() error { return self.c.Helpers().Worktree.LockWorktree(worktree) },
		Keys:      menuKey('l'),
	}
}

func (self *WorktreesController) worktreeRepairItem(worktree *models.Worktree) *types.MenuItem {
	item := &types.MenuItem{
		Label:     self.c.Tr.WorktreeRepair,
		CommandID: "worktree.edit-menu.repair",
		Verb:      "repair",
		OnPress: func() error {
			self.c.Helpers().Worktree.OpenRepairWorktreePrompt(worktree)
			return nil
		},
		Keys: menuKey('r'),
	}
	if !worktree.IsPathMissing {
		item.DisabledReason = &types.DisabledReason{Text: self.c.Tr.WorktreeRepairDisabled}
	}
	return item
}

// shortLockReason is a lock reason on one line, shortened to lockReasonLimit characters.
func shortLockReason(reason string) string {
	line := strings.Join(strings.Fields(reason), " ")
	runes := []rune(line)
	if len(runes) <= lockReasonLimit {
		return line
	}
	return string(runes[:lockReasonLimit-1]) + "…"
}

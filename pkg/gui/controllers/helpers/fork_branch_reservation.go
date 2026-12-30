package helpers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
)

// branchReservationText says why a branch can't be changed because a worktree
// or an operation reserves it, or is "" when nothing does. action is the verb
// of the refused change, such as "delete"; name is the branch's short name.
func branchReservationText(c *HelperCommon, action, name string, reservation git_commands.BranchSyncReservation) string {
	if reservation.Kind == "" {
		return ""
	}
	tr := c.Tr
	if reservation.Kind == "checkout" {
		if reservation.Current {
			return fmt.Sprintf(tr.BranchReservedCurrent, action, name)
		}
		return fmt.Sprintf(tr.BranchReservedCheckedOut, action, name, reservationWorktreePath(c, reservation.GitDir))
	}
	// Kinds are "rebase", "rebase update-refs" and "bisect".
	operation := strings.Fields(reservation.Kind)[0]
	if reservation.Current {
		return fmt.Sprintf(tr.BranchReservedOperationHere, action, name, operation)
	}
	return fmt.Sprintf(tr.BranchReservedOperation, action, name, operation, reservationWorktreePath(c, reservation.GitDir))
}

// reservationWorktreePath is the path of the worktree with the Git directory,
// or that directory itself when no listed worktree has it.
func reservationWorktreePath(c *HelperCommon, gitDir string) string {
	for _, worktree := range c.Model().Worktrees {
		if worktree.GitDir == gitDir {
			return worktree.Path
		}
	}
	return gitDir
}

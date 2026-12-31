package helpers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
)

// BranchReservationText says why a branch can't be changed because a worktree
// or an operation reserves it, or is "" when nothing does. action is the verb
// of the refused change, such as "delete"; name is the branch's short name.
func BranchReservationText(c *HelperCommon, action, name string, reservation git_commands.BranchSyncReservation) string {
	if reservation.Kind == "" {
		return ""
	}
	tr := c.Tr
	if reservation.Kind == "checkout" {
		if reservation.Current {
			return fmt.Sprintf(tr.BranchReservedCurrent, action, name)
		}
		return fmt.Sprintf(tr.BranchReservedCheckedOut, action, name, reservationWorktreePath(reservation))
	}
	// Kinds are "rebase", "rebase update-refs" and "bisect".
	operation := strings.Fields(reservation.Kind)[0]
	if reservation.Current {
		return fmt.Sprintf(tr.BranchReservedOperationHere, action, name, operation)
	}
	return fmt.Sprintf(tr.BranchReservedOperation, action, name, operation, reservationWorktreePath(reservation))
}

// BranchReservedRefusal words a refusal that a worktree or an operation causes, for the
// action that was refused. Any other error is returned unchanged.
func BranchReservedRefusal(c *HelperCommon, action string, err error) error {
	var reserved git_commands.BranchReservedError
	if errors.As(err, &reserved) {
		if text := BranchReservationText(c, action, reserved.Name, reserved.Reservation); text != "" {
			return errors.New(text)
		}
	}
	return err
}

// reservationWorktreePath is the path of the worktree that holds the reservation, or its
// Git directory when that doesn't tell, as for a submodule. The list of worktrees in the
// model is not used, because a worker can ask.
func reservationWorktreePath(reservation git_commands.BranchSyncReservation) string {
	if reservation.Path != "" {
		return reservation.Path
	}
	return reservation.GitDir
}

package helpers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
)

// BranchPlacementRefusal words the refusal of a branch that n b cannot move:
// it is the current branch, it is checked out in another worktree, or an
// operation uses it. Other errors pass unchanged.
func BranchPlacementRefusal(c *HelperCommon, err error) error {
	var reserved git_commands.BranchReservedError
	if !errors.As(err, &reserved) {
		return err
	}
	reservation := reserved.Reservation
	switch {
	case reservation.Kind == "checkout" && reservation.Current:
		return fmt.Errorf(c.Tr.PlaceBranchCurrentBranch, reserved.Name)
	case reservation.Kind == "checkout":
		return fmt.Errorf(c.Tr.PlaceBranchCheckedOut, reserved.Name, reservationWorktreePath(reservation))
	}
	return errors.New(BranchReservationText(c, "move", reserved.Name, reservation))
}

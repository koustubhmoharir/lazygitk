package helpers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/i18n"
)

// MoveUnreachableLine says how many commits of a branch's old tip a move would
// leave reachable from no branch. It is "" when none would. A move keeps the
// commits of its new tip, so the count is only the old tip's own.
func MoveUnreachableLine(tr *i18n.TranslationSet, count int) string {
	switch {
	case count == 0:
		return ""
	case count == 1:
		return tr.NamedCheckoutMoveUnreachableOne
	default:
		return fmt.Sprintf(tr.NamedCheckoutMoveUnreachableMany, count)
	}
}

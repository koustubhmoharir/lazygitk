package custom_commands

import (
	"fmt"
	"strings"
)

// Fork: explainCollapsedRow says why a template that names the selected commit failed while
// the Commits cursor is on a collapsed row of the simplified graph, where there is none.
func explainCollapsedRow(err error, templateStr string, state *SessionState) error {
	if state == nil || state.collapsedRowReason == "" {
		return err
	}
	missing := func(name string, commit *Commit) bool {
		return commit == nil && strings.Contains(templateStr, name+".")
	}
	if !missing("SelectedCommit", state.SelectedCommit) && !missing("SelectedLocalCommit", state.SelectedLocalCommit) {
		return err
	}
	return fmt.Errorf("%s: %w", state.collapsedRowReason, err)
}

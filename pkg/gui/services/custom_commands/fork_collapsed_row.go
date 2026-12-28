package custom_commands

import (
	"fmt"
	"strings"
)

// Fork: explainMissingCommits says why a template that names the selected commits failed
// while the selection gives the placeholder no value: there is no one commit on a
// collapsed row of the simplified graph, for one.
func explainMissingCommits(err error, templateStr string, state *SessionState) error {
	if state == nil {
		return err
	}
	for _, name := range []string{"SelectedCommit", "SelectedLocalCommit", "SelectedReflogCommit", "SelectedSubCommit", "SelectedCommitRange"} {
		if reason := state.unavailable[name]; reason != "" && strings.Contains(templateStr, name+".") {
			return fmt.Errorf("%s: %w", reason, err)
		}
	}
	return err
}

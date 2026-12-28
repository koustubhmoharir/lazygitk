package custom_commands

import (
	"errors"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestExplainMissingCommits(t *testing.T) {
	failure := errors.New("nil pointer")
	state := &SessionState{unavailable: map[string]string{
		"SelectedCommit":      "several commits",
		"SelectedLocalCommit": "clear first",
		"SelectedCommitRange": "not a range",
	}}

	for templateStr, reason := range map[string]string{
		"git show {{.SelectedCommit.Hash}}": "several commits",
		"{{ .SelectedLocalCommit.Hash }}":   "clear first",
		"{{.SelectedCommitRange.From}}":     "not a range",
	} {
		_, err := utils.ResolveTemplate(templateStr, state, nil)
		assert.Error(t, err, "there is nothing to name")
		assert.EqualError(t, explainMissingCommits(failure, templateStr, state), reason+": nil pointer")
		assert.Equal(t, failure, explainMissingCommits(failure, templateStr, &SessionState{}))
	}

	// The failure is about something else
	assert.Equal(t, failure, explainMissingCommits(failure, "{{.SelectedCommitFile.Name}}", state))
}

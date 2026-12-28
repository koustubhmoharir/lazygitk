package custom_commands

import (
	"errors"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestExplainCollapsedRow(t *testing.T) {
	onRow := &SessionState{collapsedRowReason: "several commits"}
	failure := errors.New("nil pointer")

	for _, templateStr := range []string{"git show {{.SelectedCommit.Hash}}", "{{ .SelectedLocalCommit.Hash }}"} {
		_, err := utils.ResolveTemplate(templateStr, onRow, nil)
		assert.Error(t, err, "there is no commit to name")
		assert.EqualError(t, explainCollapsedRow(failure, templateStr, onRow), "several commits: nil pointer")
		assert.Equal(t, failure, explainCollapsedRow(failure, templateStr, &SessionState{}))
	}

	assert.Equal(t, failure, explainCollapsedRow(failure, "{{.SelectedCommitRange.From}}", onRow))
	// In Sub-commits or Reflog, SelectedCommit is that list's
	elsewhere := &SessionState{collapsedRowReason: "several commits", SelectedCommit: &Commit{}}
	assert.Equal(t, failure, explainCollapsedRow(failure, "{{.SelectedCommit.Nope}}", elsewhere))
}

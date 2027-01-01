package filter_by_message

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/integration/components"
)

// commonSetup makes five commits, one a day from 2021-01-01, by two authors. The messages
// that contain "retry" are by Ann and Ben, one of them in upper case.
func commonSetup(shell *components.Shell) {
	commits := []struct {
		author, email, message string
	}{
		{"Ann", "ann@email.com", "Fix retry loop"},
		{"Ben", "ben@email.com", "retry backoff"},
		{"Ann", "ann@email.com", "Unrelated change"},
		{"Ben", "ben@email.com", "RETRY: upper case"},
		{"Ben", "ben@email.com", "Plain message"},
	}
	for i, commit := range commits {
		shell.SetAuthor(commit.author, commit.email)
		shell.EmptyCommitWithDate(commit.message, fmt.Sprintf("2021-01-%02dT10:00:00", i+1))
	}
}

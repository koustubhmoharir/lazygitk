package shared

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// The blame scenarios share one history of notes.txt, of twenty lines. Ann wrote it in the first
// commit, and Bob changed line 5 in the second. Line 15 is changed in the working file only, so that
// one line is not committed yet. The dates are fixed, so that the dates the blame shows are the same
// on every run.

const (
	firstDate  = "2020-01-02T10:00:00+00:00"
	secondDate = "2021-03-04T11:00:00+00:00"
)

// notesWith returns the twenty lines, with line 5 and line 15 replaced.
func BlameNotesWith(line5 string, line15 string) string {
	lines := make([]string, 20)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %d", i+1)
	}
	lines[4] = line5
	lines[14] = line15
	return strings.Join(lines, "\n") + "\n"
}

// SetupBlameHistory creates the shared history: Ann's first commit, Bob's change to line 5, and the working
// file's change to line 15.
func SetupBlameHistory(shell *Shell) {
	shell.SetAuthor("Ann", "ann@example.com")
	shell.CreateFileAndAdd("notes.txt", BlameNotesWith("line 5", "line 15"))
	blameCommitWithDate(shell, "first", firstDate)

	shell.SetAuthor("Bob", "bob@example.com")
	shell.UpdateFileAndAdd("notes.txt", BlameNotesWith("bob changed five", "line 15"))
	blameCommitWithDate(shell, "second", secondDate)

	shell.UpdateFile("notes.txt", BlameNotesWith("bob changed five", "working fifteen"))
}

// commitWithDate commits what is staged, with the author and committer dates given.
func blameCommitWithDate(shell *Shell, message string, date string) {
	env := []string{"GIT_AUTHOR_DATE=" + date, "GIT_COMMITTER_DATE=" + date}
	shell.RunCommandWithEnv([]string{"git", "commit", "-m", message}, env)
}

// OpenBlameOfFile selects a file in Files and blames it with v b, which focuses the blame view.
func OpenBlameOfFile(t *TestDriver, fileName string) {
	t.Views().Files().
		IsFocused().
		NavigateToLine(Contains(fileName)).
		Press(config.Keybinding{"v"})
	t.Views().Menu().Press(config.Keybinding{"b"})
	t.Views().Blame().IsFocused()
}

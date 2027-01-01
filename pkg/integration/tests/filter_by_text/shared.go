package filter_by_text

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/integration/components"
)

// commitFile commits content of file, at the given day of January 2021, so that the order of
// the commits is fixed.
func commitFile(shell *components.Shell, file string, content string, message string, day int) {
	shell.CreateFileAndAdd(file, content)
	shell.RunCommandWithEnv([]string{"git", "commit", "-m", message}, []string{
		fmt.Sprintf("GIT_AUTHOR_DATE=2021-01-%02dT10:00:00", day),
		fmt.Sprintf("GIT_COMMITTER_DATE=2021-01-%02dT10:00:00", day),
	})
}

// commonSetup makes five commits. "add needle" and "remove needle" add and remove the word
// needle, "upper Needle" adds it in upper case, and the others do not have it.
func commonSetup(shell *components.Shell) {
	commitFile(shell, "a.txt", "needle\n", "add needle", 1)
	commitFile(shell, "b.txt", "hay\n", "add hay", 2)
	commitFile(shell, "a.txt", "", "remove needle", 3)
	commitFile(shell, "c.txt", "Needle\n", "upper Needle", 4)
	commitFile(shell, "d.txt", "x\n", "plain", 5)
}

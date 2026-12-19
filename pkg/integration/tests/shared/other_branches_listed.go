package shared

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// OtherBranchesListedSetup builds the history of the tests that rewrite history while other
// branches are listed. With every branch shown, the commits of other lie below the oldest commit
// of feature, which is checked out, and the commit n1 of newer lies above HEAD, as it is not in
// feature's history. Each commit adds a file of its own name, so that the rewrites and the
// discards are real changes.
func OtherBranchesListedSetup(shell *Shell) {
	commitFile := func(name string, date string) {
		shell.CreateFileAndAdd(name+".txt", name+" content\n")
		shell.RunCommandWithEnv([]string{"git", "commit", "-m", name}, []string{
			"GIT_AUTHOR_DATE=" + date,
			"GIT_COMMITTER_DATE=" + date,
		})
	}
	commitFile("base", "2001-01-01 12:00:00 +0000")
	shell.NewBranch("other")
	commitFile("o1", "2001-01-02 12:00:00 +0000")
	commitFile("o2", "2001-01-03 12:00:00 +0000")
	shell.Checkout("master")
	shell.NewBranch("feature")
	commitFile("f1", "2001-01-04 12:00:00 +0000")
	commitFile("f2", "2001-01-05 12:00:00 +0000")
	// The last commit of feature has the latest date of the three branches' commits below
	// newer's, so that feature's history is listed in topological order above other's.
	commitFile("f3", "2001-01-06 12:00:00 +0000")
	shell.NewBranchFrom("newer", "feature~1")
	commitFile("n1", "2001-01-20 12:00:00 +0000")
	shell.Checkout("feature")
}

// OtherBranchesListedConfig shows every branch, and names master as the main branch, so that the
// quick start has its base on master.
func OtherBranchesListedConfig(cfg *config.AppConfig) {
	cfg.GetUserConfig().Git.MainBranches = []string{"master"}
	cfg.GetUserConfig().Git.Log.ShowGraph = "never"
	cfg.GetUserConfig().Git.Log.ShowWholeGraph = true
}

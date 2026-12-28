package git_commands

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: GetRefTips returns the commits that local branches, remote-tracking branches
// and tags point at, which the simplified graph shows on rows of their own. Tags are
// read here too because a commit's decorations lack them under
// log.excludeDecoration.
func (self *CommitLoader) GetRefTips() ([]string, error) {
	output, err := self.cmd.New(
		NewGitCmd("for-each-ref").
			// An annotated tag's commit is the object it points at, the second field.
			Arg("--format=%(objectname) %(*objectname)", "refs/heads", "refs/remotes", "refs/tags").
			ToArgv(),
	).DontLog().RunWithOutput()
	if err != nil {
		return nil, err
	}

	tips := []string{}
	for _, line := range utils.SplitLines(output) {
		if fields := strings.Fields(line); len(fields) > 0 {
			tips = append(tips, fields[len(fields)-1])
		}
	}
	return tips, nil
}

// ResolveCommit returns the ID of the commit that revision names, or "" when it names
// none, as for a reference to compare with that is not a revision.
func (self *CommitLoader) ResolveCommit(revision string) string {
	if revision == "" {
		return ""
	}
	output, err := self.cmd.New(NewGitCmd("rev-parse").
		Arg("--verify", "--quiet", "--end-of-options", revision+"^{commit}").
		ToArgv()).DontLog().RunWithOutput()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(output)
}

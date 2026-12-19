package git_commands

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: the commit finder (fork_fixup_find.go in helpers) names only commits that HEAD's
// history holds and no main branch reaches. Those are read from Git here, not from the
// Commits rows, so a path filter, the commit limit or a stale list cannot change the answer.

// UnmergedHeadCommits returns the commits of HEAD's history that no main ref reaches, newest
// first, with their subjects. Without main refs, that is all of HEAD's history.
func (self *CommitCommands) UnmergedHeadCommits(mainRefs []string) ([]*models.Commit, error) {
	args := NewGitCmd("log").Config("log.showSignature=false").Arg("--format=%H%x00%s", "HEAD")
	if len(mainRefs) > 0 {
		args.Arg("--not").Arg(mainRefs...)
	}
	args.Arg("--")
	output, diagnostic, err := self.cmd.New(args.ToArgv()).DontLog().RunWithOutputs()
	if err != nil {
		return nil, fmt.Errorf("list the commits of HEAD: %w: %s", err, strings.TrimSpace(diagnostic))
	}

	pool := &utils.StringPool{}
	var commits []*models.Commit
	for _, line := range strings.Split(output, "\n") {
		hash, subject, found := strings.Cut(line, "\x00")
		if !found || hash == "" {
			continue
		}
		commits = append(commits, models.NewCommit(pool, models.NewCommitOpts{
			Hash: strings.ToLower(hash),
			Name: subject,
		}))
	}
	return commits, nil
}

// HeadReaches reports whether HEAD's history contains the commit hash, which must be a full
// object ID.
func (self *CommitCommands) HeadReaches(hash string) (bool, error) {
	if err := validateObjectID(hash); err != nil {
		return false, err
	}
	return self.reachesCommit("HEAD", hash)
}

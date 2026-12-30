package git_commands

import (
	"os"
	"path/filepath"
	"strings"
)

// Fork: amending HEAD is refused or warned about from what Git says about the
// repository, not from lazygitk's lists; see controllers/fork_amend.go.

// PublishedTrackingBranch returns the remote-tracking branch, such as origin/main,
// that the checked-out branch tracks when that branch contains the commit with the
// given ID. Amending such a commit needs a force push. It returns "" when HEAD is
// detached, when the branch tracks no remote branch, or when the remote branch
// does not contain the commit. A tracking branch of this repository is not a
// remote branch and is not reported.
func (self *BranchCommands) PublishedTrackingBranch(oid string) string {
	ref := self.remoteTrackingRef()
	if ref == "" || !self.IsAncestor(oid, ref) {
		return ""
	}
	return strings.TrimPrefix(ref, "refs/remotes/")
}

// remoteTrackingRef returns the full name of the remote-tracking branch that the
// checked-out branch tracks, or "" when there is none or it is a local branch.
func (self *BranchCommands) remoteTrackingRef() string {
	output, err := self.cmd.New(NewGitCmd("rev-parse").
		Arg("--symbolic-full-name", "@{u}").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutput()
	if err != nil {
		// Git has no tracking branch to name.
		return ""
	}
	ref := trimTerminalLineEnding(output)
	if !strings.HasPrefix(ref, "refs/remotes/") {
		return ""
	}
	return ref
}

// RebaseOnto returns the ID of the commit that the rebase in progress starts from,
// which HEAD is when the first commit of the rebase has stopped at a conflict. It
// returns "" when no rebase is in progress.
func (self *RebaseCommands) RebaseOnto() (string, error) {
	content, err := os.ReadFile(filepath.Join(self.repoPaths.WorktreeGitDirPath(), "rebase-merge", "onto"))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return strings.ToLower(trimTerminalLineEnding(string(content))), nil
}

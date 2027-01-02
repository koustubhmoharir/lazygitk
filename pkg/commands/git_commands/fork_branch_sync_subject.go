package git_commands

import "strings"

// CommitSubject returns the subject of commit oid in this repository, for a
// prompt that names the commit. It only reads.
func (self *SyncCommands) CommitSubject(oid string) (string, error) {
	stdout, _, err := self.cmd.New(NewGitCmd("log").
		Arg("--format=%s", "--max-count=1", oid, "--").
		Config("log.showSignature=false").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutputs()
	return strings.TrimSuffix(stdout, "\n"), err
}

package git_commands

import "strings"

// Fork: stopping the tracking of files removes them from the index and keeps them on disk.
// The paths are sent to git rm on stdin, as NUL-separated literal pathspecs, so that a long
// list does not overflow the command line.

// StagedVersionsLost returns the paths, among those given, whose staged version is neither
// the version in HEAD nor the file on disk, so that the staged version exists nowhere else.
// Each path must be in the index. Two Git calls cover the whole worktree: diff-index lists
// the entries that differ from HEAD, and git diff the files that differ from the index, a
// deleted file included. diff-files would also list files with only a new modification time.
func (self *WorkingTreeCommands) StagedVersionsLost(paths []string) ([]string, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	onDisk, err := self.cmd.New(NewGitCmd("diff").Arg("--no-ext-diff", "--no-relative", "--no-renames", "--name-only", "-z").ToArgv()).DontLog().RunForStdout()
	if err != nil {
		return nil, err
	}
	differsFromDisk := pathSet(nulPaths([]byte(onDisk)))

	// Without HEAD, no index entry is in it, so every entry differs from HEAD.
	headArgs := NewGitCmd("rev-parse").Arg("--verify", "--quiet", "HEAD").ToArgv()
	differsFromHead := map[string]bool{}
	if err := self.cmd.New(headArgs).DontLog().Run(); err != nil {
		for _, path := range paths {
			differsFromHead[path] = true
		}
	} else {
		cachedArgs := NewGitCmd("diff-index").Arg("--cached", "--name-only", "-z", "HEAD").ToArgv()
		cached, err := self.cmd.New(cachedArgs).DontLog().RunForStdout()
		if err != nil {
			return nil, err
		}
		differsFromHead = pathSet(nulPaths([]byte(cached)))
	}

	var lost []string
	for _, path := range paths {
		if differsFromHead[path] && differsFromDisk[path] {
			lost = append(lost, path)
		}
	}
	return lost, nil
}

// StopTracking removes the paths from the index with git rm --cached, keeping the files on
// disk. --force removes a file whose staged version differs from both HEAD and the disk,
// which StagedVersionsLost reports so that the question can say so.
func (self *WorkingTreeCommands) StopTracking(paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	var stdin strings.Builder
	for _, path := range paths {
		stdin.WriteString(path)
		stdin.WriteByte(0)
	}
	cmdArgs := NewGitCmd("rm").
		Arg("-r", "--cached", "--force", "--pathspec-from-file=-", "--pathspec-file-nul").
		ToArgv()

	return self.cmd.New(cmdArgs).AddEnvVars(literalPathspecsEnv).SetStdin(stdin.String()).Run()
}

func pathSet(values []string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}

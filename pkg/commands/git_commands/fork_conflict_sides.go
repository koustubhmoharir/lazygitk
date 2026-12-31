package git_commands

// Fork: the Files conflict menu takes whole files from one side (fork_conflict_menu.go).
// The commands run on literal paths, in batches that fit the command line.

// TakeConflictSide makes the conflicted paths the version of one side, as
// `git checkout --ours` or `--theirs` does, and leaves them unstaged; StageConflictFiles
// stages them. A path that the side does not have is removed with RemoveConflictedFiles.
func (self *WorkingTreeCommands) TakeConflictSide(ours bool, paths []string) error {
	side := "--theirs"
	if ours {
		side = "--ours"
	}
	return runGitCmdWithArgsOnPaths("checkout", []string{side}, paths, self.cmd)
}

// StageConflictFiles stages the paths, as `git add` does.
func (self *WorkingTreeCommands) StageConflictFiles(paths []string) error {
	return runGitCmdOnPaths("add", paths, self.cmd)
}

// RemoveConflictedFiles deletes the paths from the index and the working tree, as
// `git rm` does; that is how a side without a version of a file is taken.
func (self *WorkingTreeCommands) RemoveConflictedFiles(paths []string) error {
	return runGitCmdOnPaths("rm", paths, self.cmd)
}

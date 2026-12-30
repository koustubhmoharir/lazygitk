package git_commands

// Fork: ignoring a tracked file stages the deletion of what HEAD has. Whether HEAD has a
// path is asked from Git, because a file that is only staged, or whose conflict has no
// version in HEAD, has no deletion to stage.

// AnyPathInHead reports whether HEAD has a file at one of the paths, or inside one of them
// when it is a folder. A repository without commits has none.
func (self *WorkingTreeCommands) AnyPathInHead(paths []string) (bool, error) {
	if len(paths) == 0 {
		return false, nil
	}
	headArgs := NewGitCmd("rev-parse").Arg("--verify", "--quiet", "HEAD").ToArgv()
	if err := self.cmd.New(headArgs).DontLog().Run(); err != nil {
		return false, nil
	}
	args := NewGitCmd("ls-tree").Arg("-r", "--name-only", "-z", "HEAD", "--").Arg(paths...).ToArgv()
	output, err := self.cmd.New(args).AddEnvVars(literalPathspecsEnv).DontLog().RunWithOutput()
	if err != nil {
		return false, err
	}
	return output != "", nil
}

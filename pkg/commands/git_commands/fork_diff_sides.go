package git_commands

// Fork: PreviousPathOfRange returns the path that path had before the diff from..to renamed it to
// path, or "" when that diff did not rename it. It is how the blame view names the old side of a row
// of a whole commit's diff, as git lists the file's renames in it.
func (self *DiffCommands) PreviousPathOfRange(from string, to string, path string) (string, error) {
	output, err := self.cmd.New(NewGitCmd("diff").Arg("-M", "--name-status", "-z", from, to, "--").ToArgv()).
		DontLog().RunWithOutput()
	if err != nil {
		return "", err
	}
	_, renames := parseNameStatus([]byte(output))
	for _, rename := range renames {
		if rename.newPath == path {
			return rename.oldPath, nil
		}
	}
	return "", nil
}

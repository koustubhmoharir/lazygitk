package git_commands

// Fork: the commands of F2 on a remote.
// Upstream's UpdateRemoteUrl and RenameRemote stay as they are. These pass "--" before the
// names and URLs, so that a value starting with a dash is never read as an option.

// SetFetchURL replaces the fetch URL of a remote that has one URL.
func (self *RemoteCommands) SetFetchURL(name string, url string) error {
	cmdArgs := NewGitCmd("remote").
		Arg("set-url", "--", name, url).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// SetPushURL sets the push URL of a remote: the one that exists is replaced, and otherwise
// the remote gets one. Git refuses when the remote has several push URLs.
func (self *RemoteCommands) SetPushURL(name string, url string) error {
	cmdArgs := NewGitCmd("remote").
		Arg("set-url", "--push", "--", name, url).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// RemovePushURLs removes every push URL of a remote, so that pushes go to its fetch URL.
func (self *RemoteCommands) RemovePushURLs(name string) error {
	cmdArgs := NewGitCmd("config").
		Arg("--unset-all", "--", "remote."+name+".pushurl").
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// RenameRemoteSafe renames a remote; it is RenameRemote with the names after "--".
func (self *RemoteCommands) RenameRemoteSafe(oldName string, newName string) error {
	cmdArgs := NewGitCmd("remote").
		Arg("rename", "--", oldName, newName).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

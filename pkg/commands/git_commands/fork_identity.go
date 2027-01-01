package git_commands

import "strings"

// Fork: the name and email that commits are made with (g n, repo.identity). The
// values are user.name and user.email, as Git reads them; the environment
// variables that override them are not read or changed. The controller is
// controllers/fork_identity.go.

// IdentityValue is a setting of user.name or user.email, and where Git reads it.
type IdentityValue struct {
	Value string
	// Scope is the scope that the effective value comes from: local, worktree,
	// global, system or command. It is empty when the setting is missing.
	Scope string
	// Origin is the file that holds the value, or what Git calls the source
	// otherwise, such as "command line:".
	Origin string
}

// IsSet reports whether Git has a value for the setting.
func (v IdentityValue) IsSet() bool {
	return v.Scope != ""
}

// Identity holds the effective name and email of the repository.
type Identity struct {
	Name  IdentityValue
	Email IdentityValue
}

// IdentityCommands reads and writes the name and email of commits.
type IdentityCommands struct {
	*GitCommon
}

func NewIdentityCommands(gitCommon *GitCommon) *IdentityCommands {
	return &IdentityCommands{GitCommon: gitCommon}
}

// ReadIdentity returns the name and email that Git uses in this repository, with
// where each comes from. A missing one has no scope.
func (self *IdentityCommands) ReadIdentity() (Identity, error) {
	name, err := self.readIdentityValue("user.name")
	if err != nil {
		return Identity{}, err
	}
	email, err := self.readIdentityValue("user.email")
	if err != nil {
		return Identity{}, err
	}
	return Identity{Name: name, Email: email}, nil
}

// HasLocalIdentity reports whether this repository's own config sets the name or
// the email.
func (self *IdentityCommands) HasLocalIdentity() (bool, error) {
	for _, key := range []string{"user.name", "user.email"} {
		present, err := self.localValueExists(key)
		if err != nil || present {
			return present, err
		}
	}
	return false, nil
}

// SetIdentity writes the name and the email to the repository's config, or to
// the global config. Both are written together, after the user has entered both.
func (self *IdentityCommands) SetIdentity(global bool, name string, email string) error {
	scope := "--local"
	if global {
		scope = "--global"
	}
	for _, setting := range [][2]string{{"user.name", name}, {"user.email", email}} {
		cmdArgs := NewGitCmd("config").Arg(scope, setting[0], setting[1]).ToArgv()
		if err := self.cmd.New(cmdArgs).SetWd(self.repoPaths.WorktreePath()).Run(); err != nil {
			return err
		}
	}
	return nil
}

// RemoveLocalIdentity removes the name and the email from the repository's own
// config. A setting that the repository does not have is left alone.
func (self *IdentityCommands) RemoveLocalIdentity() error {
	for _, key := range []string{"user.name", "user.email"} {
		present, err := self.localValueExists(key)
		if err != nil {
			return err
		}
		if !present {
			continue
		}
		cmdArgs := NewGitCmd("config").Arg("--local", "--unset-all", key).ToArgv()
		if err := self.cmd.New(cmdArgs).SetWd(self.repoPaths.WorktreePath()).Run(); err != nil {
			return err
		}
	}
	return nil
}

// CommitIdentityMissing reports whether Git refuses to make a commit for want of
// a name or an email. Git asks for both identities, so either failing is enough.
// The check does not depend on the language.
func (self *IdentityCommands) CommitIdentityMissing() bool {
	for _, variable := range []string{"GIT_COMMITTER_IDENT", "GIT_AUTHOR_IDENT"} {
		cmdArgs := NewGitCmd("var").Arg(variable).ToArgv()
		if _, err := self.cmd.New(cmdArgs).SetWd(self.repoPaths.WorktreePath()).DontLog().RunForStdout(); err != nil {
			return true
		}
	}
	return false
}

// readIdentityValue returns the last value of a setting, which is the one Git
// uses, with the scope and the file it comes from.
func (self *IdentityCommands) readIdentityValue(key string) (IdentityValue, error) {
	cmdArgs := NewGitCmd("config").Arg("--null", "--show-origin", "--show-scope", "--get-all", key).ToArgv()
	output, err := self.cmd.New(cmdArgs).SetWd(self.repoPaths.WorktreePath()).DontLog().RunForStdout()
	if err != nil {
		// Exit code 1 means that the setting is absent.
		if commandExitedWithOne(err) {
			return IdentityValue{}, nil
		}
		return IdentityValue{}, err
	}
	// Each record is the scope, the origin and the value, each ended by a NUL.
	fields := strings.Split(output, "\x00")
	var last IdentityValue
	for i := 0; i+2 < len(fields); i += 3 {
		last = IdentityValue{
			Scope:  fields[i],
			Origin: originPath(fields[i+1]),
			Value:  fields[i+2],
		}
	}
	// An empty name or email is no name or email: Git refuses to commit with it.
	if last.Value == "" {
		return IdentityValue{}, nil
	}
	return last, nil
}

// localValueExists reports whether the repository's own config sets the key.
func (self *IdentityCommands) localValueExists(key string) (bool, error) {
	cmdArgs := NewGitCmd("config").Arg("--local", "--get", key).ToArgv()
	_, err := self.cmd.New(cmdArgs).SetWd(self.repoPaths.WorktreePath()).DontLog().RunForStdout()
	if err != nil {
		if commandExitedWithOne(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// originPath returns the path of a "file:" origin, and the origin as Git names
// it otherwise.
func originPath(origin string) string {
	return strings.TrimPrefix(origin, "file:")
}

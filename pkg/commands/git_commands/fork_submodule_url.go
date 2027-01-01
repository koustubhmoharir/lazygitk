package git_commands

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/samber/lo"
)

// Fork: the URLs of F2 on a submodule.
// "Only this clone" changes the URL that this clone uses, which is submodule.<name>.url of the
// parent module's configuration, and the URL of the submodule's own remote. Upstream's UpdateUrl
// ("Everyone, in .gitmodules") is unchanged.

// CloneURL returns the URL that this clone uses for the submodule, from the parent module's
// configuration. ok is false when the submodule is not initialized, and its URL is then the one
// in .gitmodules. The read is quiet, because the submodule's page reads it as the user moves.
func (self *SubmoduleCommands) CloneURL(submodule *models.SubmoduleConfig) (url string, ok bool, err error) {
	cmdArgs := NewGitCmd("config").
		Arg("--get", "--", "submodule."+submodule.Name+".url").
		ToArgv()

	cmd := self.cmd.New(cmdArgs).DontLog()
	if submodule.ParentModule != nil {
		ForOtherRepo(cmd.SetWd(submodule.ParentModule.FullPath()))
	}
	output, err := cmd.RunForStdout()
	if commandExitedWithOne(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return strings.TrimSpace(output), true, nil
}

// SetCloneURL sets the URL that this clone uses for the submodule, in the parent module's
// configuration. Unlike UpdateUrl, it leaves .gitmodules as it is.
func (self *SubmoduleCommands) SetCloneURL(submodule *models.SubmoduleConfig, url string) error {
	cmdArgs := NewGitCmd("config").
		Arg("--", "submodule."+submodule.Name+".url", url).
		ToArgv()

	return self.runInParentModule(submodule, self.cmd.New(cmdArgs))
}

// IsRelativeURL reports whether a submodule URL is relative to its superproject's remote, as
// ../foo is. Such a URL works only in .gitmodules, where Git resolves it.
func IsRelativeURL(url string) bool {
	return strings.HasPrefix(url, "./") || strings.HasPrefix(url, "../")
}

// CheckedOut reports whether the submodule is checked out, which is when its folder has a .git.
func (self *SubmoduleCommands) CheckedOut(submodule *models.SubmoduleConfig) bool {
	_, err := os.Stat(filepath.Join(self.repoPaths.WorktreePath(), submodule.FullPath(), ".git"))
	return err == nil
}

// SyncRemote returns the remote of a checked-out submodule that Git's submodule sync updates:
// the remote of its current branch, else its only remote, else origin. ok is false when the
// submodule has none of them.
func (self *SubmoduleCommands) SyncRemote(submodule *models.SubmoduleConfig) (remote string, ok bool, err error) {
	remotesOutput, err := self.runInSubmodule(submodule, "remote").RunForStdout()
	if err != nil {
		return "", false, err
	}
	branch, err := self.runInSubmodule(submodule, "branch", "--show-current").RunForStdout()
	if err != nil {
		return "", false, err
	}
	branchRemote := ""
	if branch = strings.TrimSpace(branch); branch != "" {
		output, err := self.runInSubmodule(submodule, "config", "--get", "--", "branch."+branch+".remote").DontLog().RunForStdout()
		if err != nil && !commandExitedWithOne(err) {
			return "", false, err
		}
		branchRemote = strings.TrimSpace(output)
	}
	remotes := lo.FilterMap(strings.Split(remotesOutput, "\n"), func(line string, _ int) (string, bool) {
		line = strings.TrimSpace(line)
		return line, line != ""
	})
	remote, ok = pickSyncRemote(branchRemote, remotes)
	return remote, ok, nil
}

// SetSubmoduleRemoteURL sets the URL of one remote of a checked-out submodule.
func (self *SubmoduleCommands) SetSubmoduleRemoteURL(submodule *models.SubmoduleConfig, remote string, url string) error {
	return self.runInSubmodule(submodule, "remote", "set-url", "--", remote, url).Run()
}

// runInSubmodule builds a Git command that runs in the submodule's own repository.
func (self *SubmoduleCommands) runInSubmodule(submodule *models.SubmoduleConfig, command string, args ...string) *oscommands.CmdObj {
	cmdArgs := NewGitCmd(command).Dir(submodule.FullPath()).Arg(args...).ToArgv()
	return ForOtherRepo(self.cmd.New(cmdArgs))
}

// pickSyncRemote applies Git's choice of remote to the remotes of a submodule.
func pickSyncRemote(branchRemote string, remotes []string) (string, bool) {
	switch {
	case branchRemote != "" && slices.Contains(remotes, branchRemote):
		return branchRemote, true
	case len(remotes) == 1:
		return remotes[0], true
	case slices.Contains(remotes, "origin"):
		return "origin", true
	}
	return "", false
}

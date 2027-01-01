package helpers

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: n c clones a repository, with or without a repository open. It asks for the URL, then for the
// folder, which is prefilled with a folder named after the repository. The clone runs in the background
// with the status line showing it. Its submodules are then checked out; when that fails, the repository
// still opens and the error names the submodules that are not checked out.

// OpenCloneRepoPrompt opens "URL to clone:". launchDir is where a clone goes before a repository is open:
// the folder lazygit was started in.
func (self *ReposHelper) OpenCloneRepoPrompt(launchDir string) error {
	self.openCloneURLPrompt(launchDir, "")
	return nil
}

func (self *ReposHelper) openCloneURLPrompt(launchDir string, initialContent string) {
	self.c.Prompt(types.PromptOpts{
		Title:          self.c.Tr.CloneURLPrompt,
		InitialContent: initialContent,
		HandleConfirm: func(input string) error {
			// Blank input is not a URL; resolving it would name the base folder.
			trimmed := strings.TrimSpace(input)
			if trimmed == "" {
				self.openCloneURLPrompt(launchDir, input)
				return nil
			}
			base := self.promptBase(launchDir)
			url := resolveCloneURL(trimmed, base, userHomeDir())
			self.openCloneIntoPrompt(launchDir, url, self.cloneParentInput(base), base)
			return nil
		},
	})
}

// cloneParentInput is the folder that a clone goes into, before its name is added: the parent of the
// current repository, or the launch folder when none is open.
func (self *ReposHelper) cloneParentInput(base string) string {
	if self.c.Git() != nil {
		return repoPathDefaultInput(base)
	}
	return withTrailingSeparator(base)
}

// withTrailingSeparator returns path with a separator at its end.
func withTrailingSeparator(path string) string {
	return strings.TrimSuffix(path, string(filepath.Separator)) + string(filepath.Separator)
}

// promptBase is the folder that relative input is resolved against: the top folder of the current
// repository, or the launch folder before one is open.
func (self *ReposHelper) promptBase(launchDir string) string {
	if git := self.c.Git(); git != nil {
		return git.RepoPaths.WorktreePath()
	}
	if launchDir != "" {
		return launchDir
	}
	cwd, _ := os.Getwd()
	return cwd
}

// openCloneIntoPrompt opens "Clone into:", prefilled with parent and the name that Git gives the clone.
func (self *ReposHelper) openCloneIntoPrompt(launchDir string, url string, parent string, base string) {
	initial := parent + cloneFolderName(url)
	confirm := func(input string) error { return self.confirmCloneInto(launchDir, url, base, input) }
	self.openFolderPrompt(self.c.Tr.CloneIntoPrompt, base, initial, confirm)
}

// confirmCloneInto starts the clone into the typed folder, unless the folder is taken. A folder that is a
// file, or is not empty, reopens the prompt with the text and the reason.
func (self *ReposHelper) confirmCloneInto(launchDir string, url string, base string, input string) error {
	dir := resolveRepoPath(input, base, userHomeDir())
	confirm := func(input string) error { return self.confirmCloneInto(launchDir, url, base, input) }
	if info, err := os.Stat(dir); err == nil {
		if !info.IsDir() {
			return self.reopenFolderPrompt(self.c.Tr.CloneIntoPrompt, base, input,
				utils.ResolvePlaceholderString(self.c.Tr.FolderIsFile, map[string]string{"path": displayRepoPath(dir, userHomeDir())}), confirm)
		}
		if !folderIsEmpty(dir) {
			return self.reopenFolderPrompt(self.c.Tr.CloneIntoPrompt, base, input,
				utils.ResolvePlaceholderString(self.c.Tr.CloneFolderNotEmpty, map[string]string{"path": displayRepoPath(dir, userHomeDir())}), confirm)
		}
	}
	self.startClone(url, dir)
	return nil
}

// startClone runs the clone in the background, then its submodules, and then opens the repository.
// While it runs, a switch of repository is refused, as for other operations.
func (self *ReposHelper) startClone(url string, dir string) {
	message := utils.ResolvePlaceholderString(self.c.Tr.CloningStatus, map[string]string{"name": filepath.Base(dir)})
	self.clonesRunning++
	self.c.LogAction(self.c.Tr.CloneRepository)
	self.c.OnWorker(func(task gocui.Task) error {
		var submodulesErr error
		err := self.c.RunWithWaitingStatus(message, task, func(t gocui.Task) error {
			if err := self.runGitClone(t, url, dir); err != nil {
				return err
			}
			submodulesErr = self.updateCloneSubmodules(t, dir)
			return nil
		})
		self.afterOperation(task, func() error {
			return self.finishClone(dir, err, submodulesErr)
		})
		return nil
	})
}

// afterOperation ends the worker's task and runs f on the UI thread. f can switch the repository,
// which is refused while an operation runs, so it waits until the task has ended. It is queued
// before that, so that lazygitk never looks idle in between. The worker must return right after it.
func (self *ReposHelper) afterOperation(task gocui.Task, f func() error) {
	ended := make(chan struct{})
	self.c.OnUIThread(func() error {
		<-ended
		return f()
	})
	task.Done()
	close(ended)
}

// finishClone runs on the UI thread when the clone has ended. A failed clone is shown and nothing
// opens. Otherwise the repository opens. The submodule error is shown after the switch, so that it is
// not lost with the old repository's popups.
func (self *ReposHelper) finishClone(dir string, cloneErr error, submodulesErr error) error {
	self.clonesRunning--
	home := userHomeDir()
	if cloneErr != nil {
		self.c.Alert(self.c.Tr.CloneRepository, cloneFailureText(self.c.Tr, cloneErr, dir, home))
		return nil
	}
	if submodulesErr == nil {
		self.c.Toast(utils.ResolvePlaceholderString(self.c.Tr.ClonedToast, map[string]string{"path": displayRepoPath(dir, home)}))
	}
	err := self.DispatchSwitchTo(dir, self.c.Tr.ErrRepositoryMovedOrDeleted, context.NO_CONTEXT)
	if submodulesErr != nil {
		self.c.Alert(self.c.Tr.CloneRepository, submodulesErr.Error())
	}
	return err
}

// cloneFailureText is what a failed clone says. A clone that was stopped may have left its folder
// behind, which is not deleted; otherwise the text is the command's. An empty folder is no clone: it
// was there before.
func cloneFailureText(tr *i18n.TranslationSet, err error, dir string, home string) string {
	if errors.Is(err, oscommands.ErrCommandStopped) {
		if _, statErr := os.Stat(dir); statErr == nil && !folderIsEmpty(dir) {
			return utils.ResolvePlaceholderString(tr.CloneIncompleteStill, map[string]string{"path": displayRepoPath(dir, home)})
		}
	}
	return err.Error()
}

// runGitClone clones url into dir. Credential requests are answered as for a fetch.
func (self *ReposHelper) runGitClone(task gocui.Task, url string, dir string) error {
	cmdObj := self.c.OS().Cmd.New(git_commands.NewGitCmd("clone").Arg("--progress", "--", url, dir).ToArgv())
	return git_commands.ForOtherRepo(cmdObj).PromptOnCredentialRequest(task).Run()
}

// updateCloneSubmodules checks out the submodules of the clone at dir, when it has any. A failure is
// returned with the submodules that are not checked out.
func (self *ReposHelper) updateCloneSubmodules(task gocui.Task, dir string) error {
	if _, err := os.Stat(filepath.Join(dir, ".gitmodules")); err != nil {
		return nil
	}
	cmdObj := self.c.OS().Cmd.New(git_commands.NewGitCmd("submodule").Dir(dir).Arg("update", "--init", "--recursive").ToArgv())
	err := git_commands.ForOtherRepo(cmdObj).PromptOnCredentialRequest(task).Run()
	if err == nil {
		return nil
	}
	return self.submodulesNotCheckedOut(dir, err)
}

// submodulesNotCheckedOut names the submodules of dir that are not checked out: the lines of
// `git submodule status` that start with a minus sign. The error is Git's.
func (self *ReposHelper) submodulesNotCheckedOut(dir string, cause error) error {
	status, _ := self.askGit(dir, "submodule", "status", "--recursive")
	template, names := self.c.Tr.CloneSubmodulesFailed, missingSubmodules(status)
	if len(names) == 0 {
		template = self.c.Tr.CloneSubmodulesFailedUnnamed
	}
	text := utils.ResolvePlaceholderString(template, map[string]string{"path": displayRepoPath(dir, userHomeDir())})
	for _, name := range names {
		text += "\n  " + name
	}
	return errors.New(text + "\n\n" + cause.Error())
}

// missingSubmodules returns the paths of the lines "-<commit> <path>" of git submodule status.
func missingSubmodules(status string) []string {
	var paths []string
	for _, line := range strings.Split(status, "\n") {
		if _, path, found := strings.Cut(line, " "); found && strings.HasPrefix(line, "-") {
			paths = append(paths, strings.TrimSpace(path))
		}
	}
	return paths
}

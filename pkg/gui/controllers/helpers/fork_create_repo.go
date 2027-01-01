package helpers

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// Fork: n r creates a repository in a folder, which is created when it is missing, and opens it. The
// checks of the folder are in fork_create_repo_checks.go.

// OpenCreateRepoPrompt opens "Create a repository in:". Before a repository is open, the prompt starts
// at launchDir, or at its parent when launchInBare (lazygit was started in a bare repository, where no
// repository can be created). Otherwise it starts at the parent of the current repository.
func (self *ReposHelper) OpenCreateRepoPrompt(launchDir string, launchInBare bool) error {
	base := self.promptBase(launchDir)
	initial := repoPathDefaultInput(base)
	if self.c.Git() == nil {
		initial = launchDir
		if launchInBare {
			initial = filepath.Dir(launchDir)
		}
	}
	self.openCreatePrompt(base, initial)
	return nil
}

func (self *ReposHelper) openCreatePrompt(base string, initial string) {
	self.openFolderPrompt(self.c.Tr.CreateRepoPrompt, base, initial,
		func(input string) error { return self.confirmCreateRepo(base, input) })
}

// confirmCreateRepo checks the typed folder in the background, then asks what to do about what it finds.
func (self *ReposHelper) confirmCreateRepo(base string, input string) error {
	path := resolveRepoPath(input, base, userHomeDir())
	self.c.OnWorker(func(_ gocui.Task) error {
		check := self.checkCreateFolder(path)
		self.c.OnUIThread(func() error {
			return self.afterCreateCheck(base, input, check)
		})
		return nil
	})
	return nil
}

// afterCreateCheck acts on the check of the folder, on the UI thread.
func (self *ReposHelper) afterCreateCheck(base string, input string, check folderCheck) error {
	home := userHomeDir()
	reopen := func(errMsg string) error {
		return self.reopenFolderPrompt(self.c.Tr.CreateRepoPrompt, base, input, errMsg,
			func(input string) error { return self.confirmCreateRepo(base, input) })
	}
	switch check.verdict {
	case folderIsFile:
		return reopen(utils.ResolvePlaceholderString(self.c.Tr.FolderIsFile, map[string]string{"path": displayRepoPath(check.path, home)}))
	case folderInBare:
		return reopen(utils.ResolvePlaceholderString(self.c.Tr.CreateInBareRepo, map[string]string{"path": displayRepoPath(check.path, home)}))
	case folderInGitDir:
		return reopen(utils.ResolvePlaceholderString(self.c.Tr.CreateInGitDir, map[string]string{"path": displayRepoPath(check.path, home)}))
	case folderIsRepo:
		self.c.Confirm(types.ConfirmOpts{
			Title: self.c.Tr.OpenRepository,
			Prompt: utils.ResolvePlaceholderString(self.c.Tr.CreateOpenRepoPrompt,
				map[string]string{"path": promptmark.Folder(displayRepoPath(check.path, home))}),
			HandleConfirm: func() error {
				return self.DispatchSwitchTo(check.path, self.c.Tr.ErrRepositoryMovedOrDeleted, context.NO_CONTEXT)
			},
		})
		return nil
	case folderInRepo:
		self.c.Confirm(types.ConfirmOpts{
			Title: self.c.Tr.CreateRepository,
			Prompt: utils.ResolvePlaceholderString(self.c.Tr.CreateInsideRepoPrompt, map[string]string{
				"path": promptmark.Folder(displayRepoPath(check.path, home)),
				"top":  promptmark.Folder(displayRepoPath(check.top, home)),
			}),
			HandleConfirm: func() error {
				self.openInitialBranchPrompt(check.path, check.defaultBranch)
				return nil
			},
		})
		return nil
	default:
		self.openInitialBranchPrompt(check.path, check.defaultBranch)
		return nil
	}
}

// openInitialBranchPrompt opens "Initial branch:", prefilled with the default branch that Git is
// configured with. Blank means Git's default.
func (self *ReposHelper) openInitialBranchPrompt(path string, defaultBranch string) {
	self.c.Prompt(types.PromptOpts{
		Title:           self.c.Tr.InitialBranchPrompt,
		InitialContent:  defaultBranch,
		AllowEmptyInput: true,
		HandleConfirm: func(input string) error {
			self.createRepoAt(path, input)
			return nil
		},
	})
}

// createRepoAt checks the branch name, creates the folder and the repository in the background, and then
// opens the repository. An invalid name reopens the prompt with the text.
func (self *ReposHelper) createRepoAt(path string, input string) {
	branch := strings.TrimSpace(input)
	self.c.LogAction(self.c.Tr.CreateRepository)
	self.c.OnWorker(func(task gocui.Task) error {
		if branch != "" && !self.isValidBranchName(path, branch) {
			// Nothing has been created yet.
			self.c.OnUIThread(func() error {
				return self.reopenInitialBranch(path, input, branch)
			})
			return nil
		}
		err := self.initRepository(path, branch)
		self.afterOperation(task, func() error {
			if err != nil {
				return err
			}
			home := userHomeDir()
			self.c.Toast(utils.ResolvePlaceholderString(self.c.Tr.CreatedRepoToast, map[string]string{"path": displayRepoPath(path, home)}))
			return self.DispatchSwitchTo(path, self.c.Tr.ErrRepositoryMovedOrDeleted, context.NO_CONTEXT)
		})
		return nil
	})
}

// reopenInitialBranch shows that the branch name is invalid and reopens the prompt with the text.
func (self *ReposHelper) reopenInitialBranch(path string, input string, branch string) error {
	self.c.ErrorToast(utils.ResolvePlaceholderString(self.c.Tr.InvalidBranchName, map[string]string{"name": branch}))
	self.openInitialBranchPrompt(path, input)
	return nil
}

// isValidBranchName reports whether Git accepts name as a branch name. Git echoes the name when it is
// valid; a name such as @{-1} is resolved to another name, and is refused.
func (self *ReposHelper) isValidBranchName(path string, name string) bool {
	output, ok := self.askGit(nearestExistingFolder(path), "check-ref-format", "--branch", name)
	return ok && output == name
}

// defaultBranchOf is the branch name that Git gives a new repository: the configured default, or
// "" when Git does not say (an older Git, which then names "master").
func (self *ReposHelper) defaultBranchOf(dir string) string {
	output, _ := self.askGit(dir, "var", "GIT_DEFAULT_BRANCH")
	return output
}

// initRepository creates the folder when it is missing, and runs git init in it.
func (self *ReposHelper) initRepository(path string, branch string) error {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return err
	}
	args := []string{"init"}
	if branch != "" {
		args = append(args, "--initial-branch="+branch)
	}
	args = append(args, "--", path)
	cmdObj := self.c.OS().Cmd.New(git_commands.NewGitCmd(args[0]).Arg(args[1:]...).ToArgv())
	return git_commands.ForOtherRepo(cmdObj).Run()
}

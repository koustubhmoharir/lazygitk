package helpers

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: the operations of F2 on a worktree (controllers/fork_worktree_edit_menu.go): move, lock,
// unlock and repair. Moving the current worktree leaves its folder first and then switches to the
// new one; the recent repositories get the new path in place of the old one.

// OpenMoveWorktreePrompt opens "New folder of <name>:", starting with the worktree's path.
func (self *WorktreeHelper) OpenMoveWorktreePrompt(worktree *models.Worktree) {
	_ = self.openMovePrompt(worktree, worktree.Path, "")
}

func (self *WorktreeHelper) openMovePrompt(worktree *models.Worktree, input string, errMsg string) error {
	return self.reposHelper.reopenFolderPrompt(
		fmt.Sprintf(self.c.Tr.WorktreeMovePrompt, worktree.Name), self.promptRoot(), input, errMsg,
		func(input string) error { return self.confirmMoveWorktree(worktree, input) })
}

// promptRoot is the folder that relative input is resolved against: the current worktree.
func (self *WorktreeHelper) promptRoot() string {
	return self.c.Git().RepoPaths.WorktreePath()
}

// confirmMoveWorktree moves the worktree to the typed folder. Nothing happens for the folder it is in, and an
// existing folder is refused with the prompt open, so that Git never moves the worktree into it.
func (self *WorktreeHelper) confirmMoveWorktree(worktree *models.Worktree, input string) error {
	target := ResolvePromptPath(input, self.promptRoot())
	if git_commands.SamePath(target, worktree.Path) {
		return nil
	}
	if worktree.IsCurrent && self.reposHelper.switchRefusedBecauseBusy() {
		return nil
	}
	if !moveTargetFree(target) {
		return self.openMovePrompt(worktree, input, utils.ResolvePlaceholderString(self.c.Tr.WorktreeMoveTargetExists,
			map[string]string{"path": displayRepoPath(target, userHomeDir())}))
	}

	if worktree.IsCurrent {
		// The switch to the new path closes an open working file, so its unsaved edits come first.
		return self.reposHelper.afterLeavingWorkingFile(func() error {
			return self.moveCurrentWorktree(worktree, target)
		})
	}
	return self.c.WithWaitingStatus(utils.ResolvePlaceholderString(self.c.Tr.WorktreeMovingStatus,
		map[string]string{"name": worktree.Name}), func(gocui.Task) error {
		self.c.LogAction(self.c.Tr.MoveWorktreeAction)
		if err := self.c.Git().Worktree.Move(worktree.Path, target); err != nil {
			return err
		}
		self.c.OnUIThread(func() error {
			self.reposHelper.replaceRecentRepo(worktree.Path, target)
			self.c.Refresh(types.RefreshOptions{
				Scope: []types.RefreshableView{types.WORKTREES},
				Then: func() error {
					self.selectWorktree(target)
					self.c.Toast(utils.ResolvePlaceholderString(self.c.Tr.WorktreeMovedToast,
						map[string]string{"path": displayRepoPath(target, userHomeDir())}))
					return nil
				},
			})
			return nil
		})
		return nil
	})
}

// moveCurrentWorktree moves the worktree that lazygitk is in. Windows can't move the folder of a running
// process, so the folder is left first, and Git runs from the repository's git dir, which stays. The folder
// is entered again when Git refuses. On success the repository switches to the new path. Input is blocked,
// because nothing else may run Git from the wrong folder meanwhile.
func (self *WorktreeHelper) moveCurrentWorktree(worktree *models.Worktree, target string) error {
	return self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{
		Message: utils.ResolvePlaceholderString(self.c.Tr.WorktreeMovingStatus, map[string]string{"name": worktree.Name}),
	}, func(gocui.Task) error {
		self.c.LogAction(self.c.Tr.MoveWorktreeAction)
		origin, err := os.Getwd()
		if err != nil {
			return err
		}
		if err := os.Chdir(self.c.Git().RepoPaths.RepoGitDirPath()); err != nil {
			return err
		}
		if err := self.c.Git().Worktree.Move(worktree.Path, target); err != nil {
			if chdirErr := os.Chdir(origin); chdirErr != nil {
				self.c.Log.WithError(chdirErr).Error("could not return to the worktree after a refused move")
			}
			return err
		}
		self.c.OnUIThread(func() error {
			self.reposHelper.replaceRecentRepo(worktree.Path, target)
			return self.reposHelper.switchTo(target, self.c.Tr.ErrWorktreeMovedOrRemoved, context.WORKTREES_CONTEXT_KEY)
		})
		return nil
	})
}

// moveTargetFree reports whether nothing exists at target. A link counts as existing, even a broken one.
func moveTargetFree(target string) bool {
	_, err := os.Lstat(target)
	return os.IsNotExist(err)
}

// OpenRepairWorktreePrompt opens "Where is <name> now?", starting with the worktree's path.
func (self *WorktreeHelper) OpenRepairWorktreePrompt(worktree *models.Worktree) {
	_ = self.openRepairPrompt(worktree, worktree.Path, "")
}

func (self *WorktreeHelper) openRepairPrompt(worktree *models.Worktree, input string, errMsg string) error {
	return self.reposHelper.reopenFolderPrompt(
		fmt.Sprintf(self.c.Tr.WorktreeRepairPrompt, worktree.Name), self.promptRoot(), input, errMsg,
		func(input string) error { return self.confirmRepairWorktree(worktree, input) })
}

// confirmRepairWorktree points the worktree at the typed folder, when that folder's .git file names the
// worktree's git dir. Otherwise the prompt stays open with the text.
func (self *WorktreeHelper) confirmRepairWorktree(worktree *models.Worktree, input string) error {
	folder := ResolvePromptPath(input, self.promptRoot())
	gitDir, ok := self.c.Git().Worktree.GitDirOfWorktree(worktree.Path)
	if !ok || !git_commands.FolderNamesGitDir(folder, gitDir) {
		return self.openRepairPrompt(worktree, input, utils.ResolvePlaceholderString(self.c.Tr.WorktreeRepairNotFolder,
			map[string]string{"path": displayRepoPath(folder, userHomeDir()), "name": worktree.Name}))
	}

	return self.c.WithWaitingStatus(utils.ResolvePlaceholderString(self.c.Tr.WorktreeRepairingStatus,
		map[string]string{"name": worktree.Name}), func(gocui.Task) error {
		self.c.LogAction(self.c.Tr.RepairWorktreeAction)
		if err := self.c.Git().Worktree.Repair(folder); err != nil {
			return err
		}
		self.c.OnUIThread(func() error {
			self.reposHelper.replaceRecentRepo(worktree.Path, folder)
			self.c.Refresh(types.RefreshOptions{
				Scope: []types.RefreshableView{types.WORKTREES},
				Then: func() error {
					self.selectWorktree(folder)
					self.c.Toast(utils.ResolvePlaceholderString(self.c.Tr.WorktreeRepairedToast,
						map[string]string{"name": worktree.Name, "path": displayRepoPath(folder, userHomeDir())}))
					return nil
				},
			})
			return nil
		})
		return nil
	})
}

// LockWorktree asks for the reason, which is optional, and locks the worktree with it.
func (self *WorktreeHelper) LockWorktree(worktree *models.Worktree) error {
	self.c.Prompt(types.PromptOpts{
		Title:           self.c.Tr.WorktreeLockPrompt,
		AllowEmptyInput: true,
		HandleConfirm: func(reason string) error {
			reason = strings.TrimSpace(reason)
			self.c.LogAction(self.c.Tr.LockWorktreeAction)
			if err := self.c.Git().Worktree.Lock(worktree.Path, reason); err != nil {
				return err
			}
			self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.WORKTREES}})
			self.c.Toast(utils.ResolvePlaceholderString(self.c.Tr.WorktreeLockedToast, map[string]string{"name": worktree.Name}))
			return nil
		},
	})
	return nil
}

// UnlockWorktree unlocks the worktree at once.
func (self *WorktreeHelper) UnlockWorktree(worktree *models.Worktree) error {
	self.c.LogAction(self.c.Tr.UnlockWorktreeAction)
	if err := self.c.Git().Worktree.Unlock(worktree.Path); err != nil {
		return err
	}
	self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.WORKTREES}})
	self.c.Toast(utils.ResolvePlaceholderString(self.c.Tr.WorktreeUnlockedToast, map[string]string{"name": worktree.Name}))
	return nil
}

// selectWorktree selects the worktree at path in the list as it is shown, after a refresh.
func (self *WorktreeHelper) selectWorktree(path string) {
	ctx := self.c.Contexts().Worktrees
	for idx, worktree := range ctx.GetItems() {
		if git_commands.SamePath(worktree.Path, path) {
			ctx.SetSelection(idx)
			self.c.PostRefreshUpdate(ctx)
			return
		}
	}
}

// replaceRecentRepo puts newPath in the recent repositories where oldPath was, and drops any other entry
// for newPath, so that a moved repository is listed once, at its new path. Git writes paths with forward
// slashes on Windows, and the list doesn't, so paths are compared as paths.
func (self *ReposHelper) replaceRecentRepo(oldPath string, newPath string) {
	recent := self.c.GetAppState().RecentRepos
	if !slices.ContainsFunc(recent, func(path string) bool { return git_commands.SamePath(path, oldPath) }) {
		return
	}
	var updated []string
	for _, path := range recent {
		if git_commands.SamePath(path, oldPath) || git_commands.SamePath(path, newPath) {
			path = newPath
			if slices.Contains(updated, newPath) {
				continue
			}
		}
		updated = append(updated, path)
	}
	self.c.GetAppState().RecentRepos = updated
	self.c.SaveAppStateAndLogError()
}

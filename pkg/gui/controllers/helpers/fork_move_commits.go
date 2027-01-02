package helpers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// Fork: g m n moves the unpushed commits of the checked-out branch to a new
// branch. This replaces upstream's MoveCommitsToNewBranch and its two variants
// in refs_helper.go, which reset the branch before the destination existed,
// read live HEAD after the prompts and stashed automatically. Here the source
// is captured when the action starts (see git_commands/fork_move_commits.go),
// the name is validated before any write, tracked changes refuse rather than
// stash, and the old branch moves only after the new branch holds the commits.

// moveCommitsRefreshOptions is the refresh upstream used after this action.
func moveCommitsRefreshOptions() types.RefreshOptions {
	return types.RefreshOptions{
		BatchUIUpdates:        true,
		BranchSelection:       types.SelectCheckedOutBranch,
		CommitSelection:       types.SelectHeadCommit,
		SelectTopReflogCommit: true,
	}
}

// moveCommitsBranches names the branches a refusal is about: the new branch,
// the branch the commits leave, and its tracking branch.
type moveCommitsBranches struct {
	newName      string
	oldName      string
	upstreamName string
}

func moveCommitsBranchesOf(newName string, src git_commands.MoveCommitsSource) moveCommitsBranches {
	return moveCommitsBranches{
		newName:      newName,
		oldName:      ShortBranchName(src.HeadRef()),
		upstreamName: ShortBranchName(src.UpstreamRef()),
	}
}

// moveCommitsNameRefusal is a refused name. The input opens again with the
// typed text, and the message says why.
type moveCommitsNameRefusal struct {
	message string
}

func (err *moveCommitsNameRefusal) Error() string { return err.message }

// moveCommitsToNewBranch is the entry point of g m n. It captures the source on
// a worker, then offers the choice on the UI thread.
func (self *RefsHelper) moveCommitsToNewBranch() error {
	repository := captureActionRepository(self.c)
	mainBranches := self.c.Model().MainBranches
	// The names in the progress and in the refusals are those of the model: the
	// capture then checks the branch again.
	current := self.GetCheckedOutRef()
	readingStatus := self.c.Tr.MoveCommitsReadingStatus
	var shownNames moveCommitsBranches
	if current != nil && !current.DetachedHead {
		readingStatus = fmt.Sprintf(self.c.Tr.MoveCommitsReadingBranchStatus, current.Name)
		shownNames = moveCommitsBranches{oldName: current.Name, upstreamName: current.ShortUpstreamRefName()}
	}
	return self.c.WithWaitingStatus(readingStatus, func(gocui.Task) error {
		if err := repository.checkRepository(); err != nil {
			return err
		}
		src, err := repository.git.Branch.CaptureMoveCommitsSource()
		if err != nil {
			return self.moveCommitsError(err, shownNames)
		}
		currentName := ShortBranchName(src.HeadRef())
		isMainBranch := lo.Contains(self.c.UserConfig().Git.MainBranches, currentName)
		baseName := ""
		if !isMainBranch && mainBranches != nil {
			baseRef, err := repository.git.Loaders.BranchLoader.GetBaseBranch(
				&models.Branch{Name: currentName, CommitHash: src.HeadOID()}, mainBranches)
			if err != nil {
				return err
			}
			if baseRef != "" {
				src, err = repository.git.Branch.WithMoveCommitsBase(src, baseRef)
				if err != nil {
					return err
				}
				baseName = ShortBranchName(baseRef)
			}
		}
		self.c.OnUIThread(func() error {
			if err := repository.checkRepository(); err != nil {
				return err
			}
			if isMainBranch {
				self.confirmMoveCommitsFromMain(repository, src, currentName)
				return nil
			}
			self.chooseMoveCommitsVariant(repository, src, currentName, baseName)
			return nil
		})
		return nil
	})
}

// confirmMoveCommitsFromMain is the main-branch case: the only choice is the
// stacked variant, which upstream also used without a menu.
func (self *RefsHelper) confirmMoveCommitsFromMain(repository *capturedActionRepository, src git_commands.MoveCommitsSource, currentName string) {
	prompt := utils.ResolvePlaceholderString(
		self.c.Tr.MoveCommitsFromMainBranchPrompt,
		map[string]string{
			"branchName":         currentName,
			"upstreamBranchName": ShortBranchName(src.UpstreamRef()),
		},
	)
	self.c.Confirm(types.ConfirmOpts{
		Title:  self.c.Tr.MoveCommitsToNewBranch,
		Prompt: prompt,
		HandleConfirm: func() error {
			return self.promptMoveCommitsName(repository, src, git_commands.MoveCommitsStacked, currentName)
		},
	})
}

func (self *RefsHelper) chooseMoveCommitsVariant(repository *capturedActionRepository, src git_commands.MoveCommitsSource, currentName, baseName string) {
	upstreamName := ShortBranchName(src.UpstreamRef())
	prompt := utils.ResolvePlaceholderString(
		self.c.Tr.MoveCommitsChooseStartPrompt,
		map[string]string{"branchName": currentName, "upstreamBranchName": upstreamName},
	)
	baseLabel := self.c.Tr.MoveCommitsFromMainBranchItem
	if baseName != "" {
		baseLabel = fmt.Sprintf(self.c.Tr.MoveCommitsFromBaseItem, baseName)
	}
	baseItem := &types.MenuItem{
		Label:     baseLabel,
		CommandID: "branch.move-commits-to-new-from-base",
		Verb:      "move-commits",
		OnPress: func() error {
			return self.promptMoveCommitsName(repository, src, git_commands.MoveCommitsFromBase, "")
		},
	}
	if baseName == "" {
		baseItem.DisabledReason = &types.DisabledReason{Text: self.c.Tr.CouldNotDetermineBaseBranch}
		baseItem.OnPress = func() error { return nil }
	}
	self.c.Menu(types.CreateMenuOptions{
		Title:  self.c.Tr.MoveCommitsToNewBranch,
		Prompt: prompt,
		Items: []*types.MenuItem{
			baseItem,
			{
				Label:     fmt.Sprintf(self.c.Tr.MoveCommitsStackedItem, currentName),
				CommandID: "branch.move-commits-to-new-stacked",
				Verb:      "move-commits",
				OnPress: func() error {
					return self.promptMoveCommitsName(repository, src, git_commands.MoveCommitsStacked, "")
				},
			},
		},
	})
}

// promptMoveCommitsName asks for the new branch's name. initialContent is the
// suggested name, or the name the user typed when the last one was refused.
func (self *RefsHelper) promptMoveCommitsName(repository *capturedActionRepository, src git_commands.MoveCommitsSource, variant git_commands.MoveCommitsVariant, initialContent string) error {
	if initialContent == "" {
		suggestedBranchName, err := self.getSuggestedBranchName()
		if err != nil {
			return err
		}
		initialContent = suggestedBranchName
	}
	self.c.Prompt(types.PromptOpts{
		Title:          self.c.Tr.MoveCommitsNameTitle,
		InitialContent: initialContent,
		HandleConfirm: func(response string) error {
			self.c.LogAction(self.c.Tr.MoveCommitsToNewBranch)
			name := SanitizedBranchName(response)
			return self.c.WithWaitingStatus(self.c.Tr.MovingCommitsToNewBranchStatus, func(task gocui.Task) error {
				err := self.runMoveCommits(task, repository, src, variant, name)
				var refusal *moveCommitsNameRefusal
				if errors.As(err, &refusal) {
					// Nothing has been written. The prompt opens again with the typed text.
					self.c.OnUIThread(func() error {
						self.c.ErrorToast(refusal.message)
						return self.promptMoveCommitsName(repository, src, variant, response)
					})
					return nil
				}
				return err
			})
		},
	})
	return nil
}

// runMoveCommits validates the name and the captured state, then performs the
// variant's writes. It runs on a worker.
func (self *RefsHelper) runMoveCommits(task gocui.Task, repository *capturedActionRepository, src git_commands.MoveCommitsSource, variant git_commands.MoveCommitsVariant, name string) error {
	if err := repository.checkRepository(); err != nil {
		return err
	}
	names := moveCommitsBranchesOf(name, src)
	plan, err := repository.git.Branch.PrepareMoveCommits(variant, src, name)
	if err != nil {
		if isMoveCommitsNameRefusal(err) {
			return &moveCommitsNameRefusal{message: self.moveCommitsError(err, names).Error()}
		}
		return self.moveCommitsError(err, names)
	}
	// The submodules follow once, when the whole move has finished.
	follow := CaptureSubmodules(self.c, repository.git, repository.generation)
	if variant == git_commands.MoveCommitsStacked {
		err := repository.git.Branch.ApplyMoveCommitsStacked(plan)
		follow.Follow(task, err)
		self.c.RefreshFromWorker(moveCommitsRefreshOptions())
		follow.Report()
		return self.moveCommitsError(err, names)
	}
	return self.runMoveCommitsFromBase(task, repository, plan, names, follow)
}

// isMoveCommitsNameRefusal reports whether err refuses the typed name, so that
// the name prompt opens again.
func isMoveCommitsNameRefusal(err error) bool {
	var invalid *git_commands.InvalidBranchNameError
	return errors.Is(err, git_commands.ErrMoveCommitsNameOption) ||
		errors.Is(err, git_commands.ErrMoveCommitsNameExists) ||
		errors.As(err, &invalid)
}

// runMoveCommitsFromBase creates the new branch, cherry-picks the captured
// commits onto it, and moves the old branch once the picks have all landed.
func (self *RefsHelper) runMoveCommitsFromBase(task gocui.Task, repository *capturedActionRepository, plan git_commands.MoveCommitsPlan, names moveCommitsBranches, follow *SubmoduleFollow) error {
	if err := repository.git.Branch.ApplyMoveCommitsFromBaseCreate(plan); err != nil {
		return self.moveCommitsError(err, names)
	}
	pickErr := repository.git.Rebase.CherryPickCommits(plan.CherryPickCommits())
	handled := self.rebaseHelper.CheckMergeOrRebaseWithRefreshOptions(pickErr, moveCommitsRefreshOptions())
	if handled != nil {
		return self.moveCommitsError(handled, names)
	}
	if !repository.git.Status.WorkingTreeState().None() {
		// A pick stopped on conflicts. The old branch keeps its commits until the
		// operation ends by continue or skip; an abort leaves them where they are.
		self.c.OnUIThread(func() error {
			self.rebaseHelper.SetOnOperationFinished(func() error {
				finishingStatus := fmt.Sprintf(self.c.Tr.MoveCommitsFinishingStatus, names.oldName, names.upstreamName)
				return self.c.WithWaitingStatus(finishingStatus, func(task gocui.Task) error {
					// After a stop the submodules do not follow.
					return self.finishMoveCommitsFromBase(task, repository, plan, names, nil)
				})
			}, func() {
				self.c.Alert(self.c.Tr.MoveCommitsNotFinishedTitle, utils.ResolvePlaceholderString(self.c.Tr.MoveCommitsNotFinishedOutside, map[string]string{
					"newBranch": names.newName,
					"oldBranch": names.oldName,
				}))
			})
			return nil
		})
		return nil
	}
	return self.finishMoveCommitsFromBase(task, repository, plan, names, follow)
}

func (self *RefsHelper) finishMoveCommitsFromBase(task gocui.Task, repository *capturedActionRepository, plan git_commands.MoveCommitsPlan, names moveCommitsBranches, follow *SubmoduleFollow) error {
	if err := repository.checkRepository(); err != nil {
		return err
	}
	err := repository.git.Branch.ApplyMoveCommitsFromBaseFinish(plan)
	follow.Follow(task, err)
	self.c.RefreshFromWorker(moveCommitsRefreshOptions())
	follow.Report()
	return self.moveCommitsError(err, names)
}

// moveCommitsError maps the flow's refusals and step failures to fork strings.
// Other errors, such as Git's own, pass through unchanged.
func (self *RefsHelper) moveCommitsError(err error, names moveCommitsBranches) error {
	if err == nil {
		return nil
	}
	tr := self.c.Tr
	var stepErr *git_commands.MoveCommitsStepError
	if errors.As(err, &stepErr) {
		cause := stepErr.Cause
		switch stepErr.Step {
		case git_commands.MoveCommitsStepCreate, git_commands.MoveCommitsStepCreateFromBase:
			return fmt.Errorf(tr.MoveCommitsCreateFailed, names.newName, cause)
		case git_commands.MoveCommitsStepCheckout:
			return fmt.Errorf(tr.MoveCommitsCheckoutFailed, names.newName, names.oldName, cause)
		case git_commands.MoveCommitsStepMoveOld:
			return self.moveCommitsOldBranchError(cause, names)
		}
	}
	var invalid *git_commands.InvalidBranchNameError
	switch {
	case errors.Is(err, git_commands.ErrMoveCommitsDetached):
		return errors.New(tr.CannotMoveCommitsFromDetachedHead)
	case errors.Is(err, git_commands.ErrMoveCommitsNoUpstream):
		return fmt.Errorf(tr.MoveCommitsNoTrackingBranch, names.oldName)
	case errors.Is(err, git_commands.ErrMoveCommitsUpstreamGone):
		return fmt.Errorf(tr.MoveCommitsTrackingGone, names.oldName)
	case errors.Is(err, git_commands.ErrMoveCommitsNotAhead):
		// The upstream has commits that the branch does not have, so the branch is behind.
		return fmt.Errorf(tr.MoveCommitsBehind, names.oldName, names.upstreamName)
	case errors.Is(err, git_commands.ErrMoveCommitsNothingToMove):
		return fmt.Errorf(tr.MoveCommitsNoUnpushed, names.oldName)
	case errors.Is(err, git_commands.ErrMoveCommitsTrackedChanges):
		return errors.New(tr.MoveCommitsTrackedChanges)
	case errors.Is(err, git_commands.ErrMoveCommitsChanged):
		var changed *git_commands.MoveCommitsChangedError
		if errors.As(err, &changed) {
			return fmt.Errorf(tr.MoveCommitsChanged, ShortBranchName(changed.Ref))
		}
		return errors.New(tr.MoveCommitsHeadChanged)
	case errors.Is(err, git_commands.ErrMoveCommitsNameOption):
		return errors.New(tr.MoveCommitsNameOption)
	case errors.Is(err, git_commands.ErrMoveCommitsNameExists):
		return fmt.Errorf(tr.BranchNameExists, names.newName)
	case errors.As(err, &invalid):
		return errors.New(utils.ResolvePlaceholderString(tr.InvalidBranchName, map[string]string{"name": invalid.Name}))
	}
	return err
}

func (self *RefsHelper) moveCommitsOldBranchError(cause error, names moveCommitsBranches) error {
	tr := self.c.Tr
	switch {
	case errors.Is(cause, git_commands.ErrMoveCommitsOldBranchChanged):
		return fmt.Errorf(tr.MoveCommitsOldBranchChanged, names.oldName, names.newName)
	case errors.Is(cause, git_commands.ErrMoveCommitsOldBranchInUse):
		return fmt.Errorf(tr.MoveCommitsOldBranchInUse, names.oldName, names.newName)
	case errors.Is(cause, git_commands.ErrMoveCommitsIncomplete):
		return fmt.Errorf(tr.MoveCommitsIncomplete, names.oldName, names.newName)
	}
	return fmt.Errorf(tr.MoveCommitsOldBranchNotMoved, names.newName, names.oldName, cause)
}

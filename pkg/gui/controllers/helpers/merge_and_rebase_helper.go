package helpers

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stefanhaller/git-todo-parser/todo"
)

type MergeAndRebaseHelper struct {
	c *HelperCommon

	// Whether the "continue the rebase/merge?" prompt is currently on screen.
	// We use this to auto-dismiss it if the operation stops being in the state
	// that the prompt is offering to act on (e.g. it was continued or aborted
	// externally), so the user isn't left with a stale prompt. Only accessed on
	// the UI thread.
	continueRebasePromptShowing bool

	// Fork: runs once, on the UI thread, when the operation that a pick stopped on
	// conflicts left in progress ends by continue or skip (see
	// settleOperationFinished in fork_operation_settle.go). Only accessed on the UI
	// thread. The fields below it are the guards and the notice for an operation
	// that ends outside lazygitk (see fork_operation_settle.go).
	onOperationFinished          func() error
	onOperationFinishedAbandoned func()
	onOperationFinishedEpoch     int64
	operationFinishedEpochs      atomic.Int64
	operationsInFlight           atomic.Int32
}

func NewMergeAndRebaseHelper(
	c *HelperCommon,
) *MergeAndRebaseHelper {
	return &MergeAndRebaseHelper{
		c: c,
	}
}

type RebaseOption string

const (
	REBASE_OPTION_CONTINUE string = "continue"
	REBASE_OPTION_ABORT    string = "abort"
	REBASE_OPTION_SKIP     string = "skip"
)

func (self *MergeAndRebaseHelper) CreateRebaseOptionsMenu() error {
	// Fork: a squash stopped at conflicts offers only its abort; see fork_squash_merge.go.
	if self.SquashMergeStoppedInModel() {
		return self.squashMergeOptionsMenu()
	}
	type optionAndKey struct {
		option         string
		keys           []gocui.Key
		disabledReason *types.DisabledReason
	}

	workingTreeState := self.c.Git().Status.WorkingTreeState()
	options := []optionAndKey{
		{option: REBASE_OPTION_CONTINUE, keys: menuKey('c')},
		{option: REBASE_OPTION_ABORT, keys: menuKey('a')},
	}

	if workingTreeState.CanSkip() {
		// Fork: a paused sequence whose pick is already committed has nothing
		// to skip, so skip stays in the menu, disabled with the reason.
		var disabledReason *types.DisabledReason
		if workingTreeState.SequencePaused {
			disabledReason = &types.DisabledReason{Text: self.c.Tr.SkipCommittedPickDisabled}
		}
		options = append(options, optionAndKey{
			option: REBASE_OPTION_SKIP, keys: menuKey('s'), disabledReason: disabledReason,
		})
	}

	menuItems := lo.Map(options, func(row optionAndKey, _ int) *types.MenuItem {
		return &types.MenuItem{
			Label:     row.option,
			CommandID: "operation." + row.option,
			Verb:      row.option,
			OnPress: func() error {
				return self.genericMergeCommand(row.option)
			},
			Keys:           row.keys,
			DisabledReason: row.disabledReason,
		}
	})

	title := workingTreeState.OptionsMenuTitle(self.c.Tr)
	return self.c.Menu(types.CreateMenuOptions{Title: title, Items: menuItems})
}

func (self *MergeAndRebaseHelper) ContinueRebase() error {
	return self.genericMergeCommand(REBASE_OPTION_CONTINUE)
}

func (self *MergeAndRebaseHelper) genericMergeCommand(command string) error {
	// The menu/prompt/confirm handlers that reach here run on the UI thread and
	// spin up a worker (via the waiting status below) to do the actual work.
	return self.genericMergeCommandImpl(command, true, false)
}

// genericMergeCommandImpl runs a merge/rebase continue/skip/abort and handles
// the result. Continuing can be slow (it may replay many commits), so the
// non-subprocess path runs on a worker with a waiting status.
//
// showWaitingStatus is false only for the recursive auto-skip in
// CheckMergeOrRebaseWithRefreshOptions, which already runs on a worker, so it
// must not spin up a second waiting status. calledFromWorker is used only by the
// subprocess path below: it's true for that recursive worker skip and false for
// genericMergeCommand's UI-thread invocation, so the post-action refresh picks
// RefreshFromWorker vs Refresh correctly.
func (self *MergeAndRebaseHelper) genericMergeCommandImpl(command string, showWaitingStatus bool, calledFromWorker bool) error {
	status := self.c.Git().Status.WorkingTreeState()

	if status.None() {
		return errors.New(self.c.Tr.NotMergingOrRebasing)
	}

	self.c.LogAction(fmt.Sprintf("Merge/Rebase: %s", command))
	effectiveStatus := status.Effective()
	if effectiveStatus == models.WORKING_TREE_STATE_REBASING {
		todoFile, err := os.ReadFile(
			filepath.Join(self.c.Git().RepoPaths.WorktreeGitDirPath(), "rebase-merge/git-rebase-todo"),
		)

		if err != nil {
			if !os.IsNotExist(err) {
				return err
			}
		} else {
			self.c.LogCommand(string(todoFile), false)
		}
	}

	// Fork: count this run as in flight until settleOperationFinished's UI callback
	// runs, so a refresh does not drop the step while lazygitk is still settling it.
	// Nothing returns between here and settleOperationFinished. See fork_operation_settle.go.
	self.operationsInFlight.Add(1)

	commandType := status.CommandName()
	selectHeadCommitOnSuccess := command == REBASE_OPTION_CONTINUE &&
		effectiveStatus == models.WORKING_TREE_STATE_MERGING

	// we should end up with a command like 'git merge --continue'

	// Fork: rebase continuation can need terminal signing interaction too;
	// the upstream merge/exec-only subprocess rule would hide that interaction.
	needsSubprocess := (effectiveStatus == models.WORKING_TREE_STATE_MERGING && command != REBASE_OPTION_ABORT && self.c.UserConfig().Git.Merging.ManualCommit) ||
		// but we'll also use a subprocess if we have exec todos; those are likely to be lengthy build
		// tasks whose output the user will want to see live in the terminal. The app returns when
		// they succeed, and a failure waits for Enter.
		(effectiveStatus == models.WORKING_TREE_STATE_REBASING && command != REBASE_OPTION_ABORT &&
			(self.c.Git().Config.NeedsGpgSubprocessForCommit() || self.hasExecTodos()))

	if needsSubprocess {
		// TODO: see if we should be calling more of the code from self.Git.Rebase.GenericMergeOrRebaseAction
		// Fork: the app returns on success and on conflicts; see ReturnToAppOnConflict.
		success, err := self.c.RunSubprocess(self.c.Git().Rebase.ReturnToAppOnConflict(
			self.c.Git().Rebase.GenericMergeOrRebaseActionCmdObj(commandType, command)))
		self.refreshAfterMergeOrRebase(types.RefreshOptions{
			CommitSelection: commitSelectionAfterMerge(success && selectHeadCommitOnSuccess),
		}, calledFromWorker)
		self.RecordWhetherMergeOrRebaseStartedInLazygit()
		// Fork: see settleOperationFinished (fork_operation_settle.go).
		self.settleOperationFinished(command, err)
		// Fork: a failed run that left unmerged files gets the conflict menu, as the
		// non-subprocess path does. A failed conflict query keeps the error.
		if err != nil {
			if unmerged, queryErr := self.c.Git().Rebase.HasUnmergedFiles(); queryErr == nil && unmerged {
				return self.PromptForConflictHandling()
			}
		}
		return err
	}

	// runAction always ends up on a worker: either the waiting status below spins
	// one up, or we're the recursive auto-skip reached from
	// CheckMergeOrRebaseWithRefreshOptions, which already runs on one.
	runAction := func() error {
		result := self.c.Git().Rebase.GenericMergeOrRebaseAction(commandType, command)
		// Fork: see settleOperationFinished (fork_operation_settle.go).
		self.settleOperationFinished(command, result)
		return self.CheckMergeOrRebaseWithRefreshOptions(result,
			types.RefreshOptions{
				CommitSelection: commitSelectionAfterMerge(result == nil && selectHeadCommitOnSuccess),
			})
	}

	if showWaitingStatus {
		return self.c.WithWaitingStatus(status.Title(self.c.Tr), func(gocui.Task) error {
			return runAction()
		})
	}
	return runAction()
}

// commitSelectionAfterMerge maps whether a merge/rebase/pull created a new
// commit at HEAD to the corresponding commit-selection behavior: select that
// new commit, or otherwise keep the previous selection by hash.
func commitSelectionAfterMerge(createdNewCommit bool) types.CommitSelectionBehavior {
	if createdNewCommit {
		return types.SelectHeadCommit
	}
	return types.KeepCommitSelectionByHash
}

// Fork: hasExecTodos reads the operation's todo rows from Git (see OperationTodoRows), so it
// runs on any goroutine and does not bounce to the UI thread to read the model.
func (self *MergeAndRebaseHelper) hasExecTodos() bool {
	rows, err := self.OperationTodoRows()
	if err != nil {
		self.c.Log.Errorf("reading the todo list of the operation in progress: %v", err)
		return false
	}
	for _, commit := range rows {
		if commit.Action == todo.Exec {
			return true
		}
	}
	return false
}

var conflictStrings = []string{
	"Failed to merge in the changes",
	"When you have resolved this problem",
	"fix conflicts",
	"Resolve all conflicts manually",
	"Merge conflict in file",
	"hint: after resolving the conflicts",
	"CONFLICT (content):",
	// Fork: Git prints "CONFLICT (<kind>):" for every kind of conflict (add/add,
	// modify/delete, rename/delete, ...), not only content conflicts. Without it, an
	// add/add cherry-pick conflict in a file not named "file" was reported as a plain
	// error instead of offering the conflict flow.
	"CONFLICT (",
}

func isMergeConflictErr(errStr string) bool {
	for _, str := range conflictStrings {
		if strings.Contains(errStr, str) {
			return true
		}
	}

	return false
}

// RecordWhetherMergeOrRebaseStartedInLazygit is called right after we run a
// merge/rebase/cherry-pick/revert step. If it left an operation in progress,
// that operation is one we started, which is what later lets us auto-prompt to
// continue it once its conflicts are resolved. If nothing is in progress
// anymore (the step completed or aborted the operation), we clear the flag.
func (self *MergeAndRebaseHelper) RecordWhetherMergeOrRebaseStartedInLazygit() {
	self.c.State().GetRepoState().SetMergeOrRebaseStartedInLazygit(
		self.c.Git().Status.WorkingTreeState().Any())
}

// CheckMergeOrRebaseWithRefreshOptions handles the result of a merge/rebase
// step and refreshes. It always runs on a worker (the WithWaitingStatus /
// WithWaitingStatusBlockingInput / WithInlineStatus handlers).
func (self *MergeAndRebaseHelper) CheckMergeOrRebaseWithRefreshOptions(result error, refreshOptions types.RefreshOptions) error {
	self.refreshAfterMergeOrRebase(refreshOptions, true)

	self.RecordWhetherMergeOrRebaseStartedInLazygit()

	if result == nil {
		return nil
	} else if strings.Contains(result.Error(), "No changes - did you forget to use") {
		return self.genericMergeCommandImpl(REBASE_OPTION_SKIP, false, true)
	} else if strings.Contains(result.Error(), "The previous cherry-pick is now empty") {
		return self.genericMergeCommandImpl(REBASE_OPTION_SKIP, false, true)
	} else if strings.Contains(result.Error(), "No rebase in progress?") {
		// assume in this case that we're already done
		return nil
	}
	return self.CheckForConflicts(result)
}

// refreshAfterMergeOrRebase issues the post-action refresh on the entry point
// that matches the thread the merge/rebase ran on: RefreshFromWorker for the
// worker callers, Refresh for the merge/rebase-continue subprocess path that
// stays on the UI thread.
func (self *MergeAndRebaseHelper) refreshAfterMergeOrRebase(refreshOptions types.RefreshOptions, calledFromWorker bool) {
	if calledFromWorker {
		self.c.RefreshFromWorker(refreshOptions)
	} else {
		self.c.Refresh(refreshOptions)
	}
}

func (self *MergeAndRebaseHelper) CheckMergeOrRebase(result error) error {
	return self.CheckMergeOrRebaseWithRefreshOptions(result, types.RefreshOptions{})
}

// Like CheckMergeOrRebase, but for operations that create a new commit at HEAD
// (a merge, or a pull that merges): on success it selects that new commit,
// which the keep-selection-by-hash logic can't do since the commit didn't exist
// before the refresh.
func (self *MergeAndRebaseHelper) CheckMergeOrRebaseAndSelectHeadCommit(result error) error {
	return self.CheckMergeOrRebaseWithRefreshOptions(result,
		types.RefreshOptions{CommitSelection: commitSelectionAfterMerge(result == nil)})
}

func (self *MergeAndRebaseHelper) CheckForConflicts(result error) error {
	if result == nil {
		return nil
	}

	if isMergeConflictErr(result.Error()) {
		return self.PromptForConflictHandling()
	}

	return result
}

func (self *MergeAndRebaseHelper) PromptForConflictHandling() error {
	mode := self.c.Git().Status.WorkingTreeState().CommandName()
	return self.c.Menu(types.CreateMenuOptions{
		Title: self.c.Tr.FoundConflictsTitle,
		Items: []*types.MenuItem{
			{
				Label:     self.c.Tr.ViewConflictsMenuItem,
				CommandID: "conflict.view",
				Verb:      "view-conflicts",
				OnPress: func() error {
					self.c.Context().Push(self.c.Contexts().Files, types.OnFocusOpts{})
					return nil
				},
			},
			{
				Label:     fmt.Sprintf(self.c.Tr.AbortMenuItem, mode),
				CommandID: "operation.abort",
				Verb:      "abort",
				OnPress: func() error {
					return self.genericMergeCommand(REBASE_OPTION_ABORT)
				},
				Keys: menuKey('a'),
			},
		},
		HideCancel: true,
	})
}

func (self *MergeAndRebaseHelper) AbortMergeOrRebaseWithConfirm() error {
	// prompt user to confirm that they want to abort, then do it
	mode := self.c.Git().Status.WorkingTreeState().CommandName()
	self.c.Confirm(types.ConfirmOpts{
		Title:  fmt.Sprintf(self.c.Tr.AbortTitle, mode),
		Prompt: fmt.Sprintf(self.c.Tr.AbortPrompt, mode),
		HandleConfirm: func() error {
			return self.genericMergeCommand(REBASE_OPTION_ABORT)
		},
	})

	return nil
}

// PromptToContinueRebase asks the user if they want to continue the rebase/merge that's in progress
func (self *MergeAndRebaseHelper) PromptToContinueRebase() {
	self.continueRebasePromptShowing = true
	self.c.Confirm(types.ConfirmOpts{
		Title:  self.c.Tr.Continue,
		Prompt: fmt.Sprintf(self.c.Tr.ConflictsResolved, self.c.Git().Status.WorkingTreeState().CommandName()),
		HandleClose: func() error {
			self.continueRebasePromptShowing = false
			return nil
		},
		HandleConfirm: func() error {
			self.continueRebasePromptShowing = false

			// By the time we get here, we might have unstaged changes again,
			// e.g. if the user had to fix build errors after resolving the
			// conflicts, but after lazygit opened the prompt already. Ask again
			// to auto-stage these.

			// Need to refresh the files to be really sure if this is the case.
			// We would otherwise be relying on lazygit's auto-refresh on focus,
			// but this is not supported by all terminals or on all platforms.
			//
			// The model.Files update is bounced onto the UI thread, so we have
			// to read it in Then; reading it inline here would see the previous
			// model.
			self.c.Refresh(types.RefreshOptions{
				Scope: []types.RefreshableView{types.FILES},
				Then: func() error {
					unstagedFiles := GetUnstagedFilesExceptSubmodules(self.c.Model().Files, self.c.Model().Submodules)
					if len(unstagedFiles) > 0 {
						self.c.Confirm(types.ConfirmOpts{
							Title:  self.c.Tr.Continue,
							Prompt: fmt.Sprintf(self.c.Tr.UnstagedFilesAfterConflictsResolved, self.c.Git().Status.WorkingTreeState().CommandName()),
							HandleConfirm: func() error {
								self.c.LogAction(self.c.Tr.Actions.StageAllFiles)
								if err := self.c.Git().WorkingTree.StageFiles(unstagedFiles, []string{}); err != nil {
									return err
								}

								return self.genericMergeCommand(REBASE_OPTION_CONTINUE)
							},
						})

						return nil
					}

					return self.genericMergeCommand(REBASE_OPTION_CONTINUE)
				},
			})

			return nil
		},
	})
}

// DismissContinueRebasePromptIfShowing closes the "continue the rebase/merge?"
// prompt if it's currently on screen. It's called when the operation is no
// longer in the state the prompt is offering to act on (e.g. it was continued
// or aborted outside lazygit, or new conflicts have appeared), so that the
// user isn't left with a prompt whose "continue" would now be wrong or fail.
// Must be called on the UI thread.
func (self *MergeAndRebaseHelper) DismissContinueRebasePromptIfShowing() {
	if !self.continueRebasePromptShowing {
		return
	}

	self.continueRebasePromptShowing = false

	// Guard against popping something else: while our prompt is up no other
	// popup can open, and confirming or closing it would have cleared the flag,
	// so if it's set the confirmation context is ours.
	if self.c.Context().Current() == self.c.Contexts().Confirmation {
		self.c.Context().Pop()
	}
}

func (self *MergeAndRebaseHelper) RebaseOntoRef(ref string) error {
	// Fork: retain upstream's simple/interactive/marked-base capabilities,
	// replacing live HEAD, marked-base and Git lookups in nested callbacks.
	return RebaseCurrentOntoCapturedRef(self.c, ref)
}

func (self *MergeAndRebaseHelper) MergeRefIntoCheckedOutBranch(refName string) error {
	// Fork: replace upstream’s live source/HEAD menu with captured native
	// reviews; retain merge modes, configured options and terminal signing.
	return MergeSelectedIntoCurrent(self.c, refName)
}

// Fork: unreachable, replaced by the captured merge flow (helpers/captured_merge.go). Do not reconnect: it reads live refs and config after the prompt.
func (self *MergeAndRebaseHelper) RegularMerge(refName string, variant git_commands.MergeVariant) func() error {
	return func() error {
		self.c.LogAction(self.c.Tr.Actions.Merge)
		return self.c.WithWaitingStatus(self.c.Tr.MergingStatus, func(gocui.Task) error {
			err := self.c.Git().Branch.Merge(refName, variant)
			return self.CheckMergeOrRebaseAndSelectHeadCommit(err)
		})
	}
}

// Fork: unreachable, replaced by the captured merge flow (helpers/captured_merge.go). Do not reconnect: it reads live refs and config after the prompt.
func (self *MergeAndRebaseHelper) SquashMergeUncommitted(refName string) func() error {
	return func() error {
		self.c.LogAction(self.c.Tr.Actions.SquashMerge)
		return self.c.WithWaitingStatus(self.c.Tr.MergingStatus, func(gocui.Task) error {
			err := self.c.Git().Branch.Merge(refName, git_commands.MERGE_VARIANT_SQUASH)
			return self.CheckMergeOrRebase(err)
		})
	}
}

// Fork: unreachable, replaced by the captured merge flow (helpers/captured_merge.go). Do not reconnect: it reads live refs and config after the prompt.
func (self *MergeAndRebaseHelper) SquashMergeCommitted(refName, checkedOutBranchName string) func() error {
	return func() error {
		self.c.LogAction(self.c.Tr.Actions.SquashMerge)
		return self.c.WithWaitingStatus(self.c.Tr.MergingStatus, func(gocui.Task) error {
			err := self.c.Git().Branch.Merge(refName, git_commands.MERGE_VARIANT_SQUASH)
			if err = self.CheckMergeOrRebase(err); err != nil {
				return err
			}
			message := utils.ResolvePlaceholderString(self.c.UserConfig().Git.Merging.SquashMergeMessage, map[string]string{
				"selectedRef":   refName,
				"currentBranch": checkedOutBranchName,
			})
			err = self.c.Git().Commit.CommitCmdObj(message, "", false).Run()
			if err != nil {
				return err
			}
			self.c.RefreshFromWorker(types.RefreshOptions{})
			return nil
		})
	}
}

func (self *MergeAndRebaseHelper) ResetMarkedBaseCommit() error {
	self.c.Modes().MarkedBaseCommit.Reset()
	self.c.PostRefreshUpdate(self.c.Contexts().LocalCommits)
	return nil
}

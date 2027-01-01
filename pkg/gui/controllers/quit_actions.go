package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type QuitActions struct {
	c *ControllerCommon
}

func (self *QuitActions) Quit() error {
	self.c.State().SetRetainOriginalDir(false)
	return self.quitAux()
}

func (self *QuitActions) QuitWithoutChangingDirectory() error {
	self.c.State().SetRetainOriginalDir(true)
	return self.quitAux()
}

func (self *QuitActions) quitAux() error {
	// Fork: unsaved edits of a working file are asked about first. The quit goes on once they are
	// dealt with, on the UI thread, where returning ErrQuit ends the program.
	var err error
	synchronous := true
	self.c.Contexts().Files.GuardLeaving(func() {
		if synchronous {
			err = self.quitWithoutAsking()
			return
		}
		self.c.OnUIThread(self.quitWithoutAsking)
	})
	synchronous = false
	return err
}

// quitWithoutAsking quits, confirming first when the user's settings ask for it.
func (self *QuitActions) quitWithoutAsking() error {
	if self.c.State().GetUpdating() {
		return self.confirmQuitDuringUpdate()
	}

	return self.c.ConfirmIf(self.c.UserConfig().ConfirmOnQuit,
		types.ConfirmOpts{
			Title:  "",
			Prompt: self.c.Tr.ConfirmQuit,
			HandleConfirm: func() error {
				return gocui.ErrQuit
			},
		})
}

func (self *QuitActions) confirmQuitDuringUpdate() error {
	self.c.Confirm(types.ConfirmOpts{
		Title:  self.c.Tr.ConfirmQuitDuringUpdateTitle,
		Prompt: self.c.Tr.ConfirmQuitDuringUpdate,
		HandleConfirm: func() error {
			return gocui.ErrQuit
		},
	})

	return nil
}

func (self *QuitActions) Escape() error {
	// If you make changes to this function, be sure to update EscapeEnabled and EscapeDescription accordingly.

	// Fork: in Commits, Escape stops a history search that runs, before anything else (fork_history_search.go).
	if self.historySearchEscapeEnabled() {
		self.c.Helpers().Mode.StopHistorySearch()
		return nil
	}

	// Fork: Escape stops a deletion of ignored files that runs, before its next file (fork_all_files_delete.go).
	if self.c.Contexts().AllFiles.StopDeleting() {
		return nil
	}

	// Fork: in Commits, Escape first clears the filter and then the multi-select set (see fork_commit_multi_select.go).
	if handled, err := self.forkCommitSelectionEscape(); handled {
		return err
	}
	// Fork: the ref lists' steps of Escape; see forkRefSelectionEscape.
	if handled, err := self.forkRefSelectionEscape(); handled {
		return err
	}

	currentContext := self.c.Context().Current()

	// Fork: over a comparison of files this goes from the command log back to it, and does nothing
	// else: the command log's parent is Status, and the rest acts on the repository. The list of a
	// directory comparison is unwound below as other lists are, and then left.
	inDirList := currentContext.GetKey() == context.DIR_DIFF_CONTEXT_KEY
	if self.c.Contexts().Status.Comparing() && !inDirList {
		if currentContext == self.c.Contexts().CommandLog {
			self.c.Context().Pop()
		}
		return nil
	}

	if listContext, ok := currentContext.(types.IListContext); ok {
		if listContext.GetList().IsSelectingRange() {
			listContext.GetList().CancelRangeSelect()
			self.c.PostRefreshUpdate(listContext)
			return nil
		}
	}

	// Cancelling searching (as opposed to filtering) is handled by gocui
	if ctx, ok := currentContext.(types.IFilterableContext); ok {
		if ctx.IsFiltering() {
			self.c.Helpers().Search.Cancel()
			return nil
		}
	}
	// Fork: unwind category and glob in reverse order after any text filter.
	if list, ok := currentContext.(*context.CommitFilesContext); ok && list.ClearCategoryFirst() {
		applyMergeFilter(self.c, context.MergeAll)
		return nil
	}
	if list, ok := currentContext.(globList); ok && list.Glob() != nil {
		applyGlob(self.c, list, nil, list.GetSelectedPath())
		return nil
	}

	// Fork: see above.
	if inDirList {
		leaveDirComparisonByEscape(self.c)
		return nil
	}

	// Fork: Escape restores the listing a temporary comparison borrowed, after a confirmation.
	if r := self.c.Contexts().CommitFiles.Comparison; r != nil && currentContext == self.c.Contexts().CommitFiles {
		leaveRevisionComparisonByEscape(self.c, r, func() {
			self.c.Contexts().Files.GuardLeaving(func() { leaveComparison(self.c, true) })
		})
		return nil
	}
	parentContext := currentContext.GetParentContext()
	if parentContext != nil {
		// TODO: think about whether this should be marked as a return rather than adding to the stack
		self.c.Context().Push(parentContext, types.OnFocusOpts{})
		return nil
	}

	for _, mode := range self.c.Helpers().Mode.Statuses() {
		if mode.IsActive() {
			// Fork: the custom patch is confirmed first.
			return resetModeByEscape(self.c, mode)
		}
	}

	if !self.c.State().GetRepoPathStack().IsEmpty() {
		return self.c.Helpers().Repos.SwitchToParentRepo()
	}

	// Fork: where Escape would do nothing else, it stops a running command (see fork_stop_operation_helper.go).
	if self.c.Helpers().StopOperation.Escape() {
		return nil
	}

	if self.c.UserConfig().QuitOnTopLevelReturn {
		return self.Quit()
	}

	return nil
}

func (self *QuitActions) EscapeEnabled() bool {
	// Fork: the Commits steps of Escape; see forkCommitSelectionEscape.
	if self.forkCommitSelectionEscapeEnabled() || self.forkRefSelectionEscapeEnabled() {
		return true
	}
	// Fork: see deletingEscapeEnabled.
	if self.deletingEscapeEnabled() {
		return true
	}
	// Fork: a history search that runs is stopped by Escape (see Escape).
	if self.historySearchEscapeEnabled() {
		return true
	}

	currentContext := self.c.Context().Current()

	if listContext, ok := currentContext.(types.IListContext); ok {
		if listContext.GetList().IsSelectingRange() {
			return true
		}
	}

	if ctx, ok := currentContext.(types.IFilterableContext); ok {
		if ctx.IsFiltering() {
			return true
		}
	}
	// Fork: unwind category and glob in reverse order after any text filter.
	if list, ok := currentContext.(*context.CommitFilesContext); ok && list.ClearCategoryFirst() {
		return true
	}
	if list, ok := currentContext.(globList); ok && list.Glob() != nil {
		return true
	}

	// Fork: the list of a directory comparison is left by Escape.
	if currentContext.GetKey() == context.DIR_DIFF_CONTEXT_KEY {
		return true
	}

	parentContext := currentContext.GetParentContext()
	if parentContext != nil {
		return true
	}

	for _, mode := range self.c.Helpers().Mode.Statuses() {
		if mode.IsActive() {
			return true
		}
	}

	repoPathStack := self.c.State().GetRepoPathStack()
	if !repoPathStack.IsEmpty() {
		return true
	}

	// Fork: see Escape.
	if self.c.Helpers().StopOperation.EscapeEnabled() {
		return true
	}

	if self.c.UserConfig().QuitOnTopLevelReturn {
		return true
	}

	return false
}

func (self *QuitActions) EscapeDescription() string {
	// Fork: the Commits steps of Escape; see forkCommitSelectionEscape.
	if description, ok := self.forkCommitSelectionEscapeDescription(); ok {
		return description
	}
	// Fork: the ref lists' steps of Escape; see forkRefSelectionEscape.
	if description, ok := self.forkRefSelectionEscapeDescription(); ok {
		return description
	}
	// Fork: see deletingEscapeDescription.
	if description, ok := self.deletingEscapeDescription(); ok {
		return description
	}
	if self.historySearchEscapeEnabled() {
		return self.c.Tr.StopSearching
	}

	currentContext := self.c.Context().Current()

	if listContext, ok := currentContext.(types.IListContext); ok {
		if listContext.GetList().IsSelectingRange() {
			return self.c.Tr.DismissRangeSelect
		}
	}

	if ctx, ok := currentContext.(types.IFilterableContext); ok {
		if ctx.IsFiltering() {
			return self.c.Tr.ExitFilterMode
		}
	}
	// Fork: unwind category and glob in reverse order after any text filter.
	if list, ok := currentContext.(*context.CommitFilesContext); ok && list.ClearCategoryFirst() {
		return "Clear merge category"
	}
	if list, ok := currentContext.(globList); ok && list.Glob() != nil {
		return "Clear file glob"
	}

	// Fork: see Escape.
	if currentContext.GetKey() == context.DIR_DIFF_CONTEXT_KEY {
		return self.c.Tr.LeaveComparison
	}

	parentContext := currentContext.GetParentContext()
	if parentContext != nil {
		return self.c.Tr.ExitSubview
	}

	for _, mode := range self.c.Helpers().Mode.Statuses() {
		if mode.IsActive() {
			return mode.CancelLabel()
		}
	}

	repoPathStack := self.c.State().GetRepoPathStack()
	if !repoPathStack.IsEmpty() {
		return self.c.Tr.BackToParentRepo
	}

	// Fork: see Escape.
	if self.c.Helpers().StopOperation.EscapeEnabled() {
		return self.c.Helpers().StopOperation.EscapeDescription()
	}

	if self.c.UserConfig().QuitOnTopLevelReturn {
		return self.c.Tr.Quit
	}

	return self.c.Tr.Cancel
}

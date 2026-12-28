package helpers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

type ModeHelper struct {
	c *HelperCommon

	diffHelper                   *DiffHelper
	customPatchHelper            *CustomPatchHelper
	cherryPickHelper             *CherryPickHelper
	mergeAndRebaseHelper         *MergeAndRebaseHelper
	bisectHelper                 *BisectHelper
	suppressWorkingTreeStateMode bool
}

func NewModeHelper(
	c *HelperCommon,
	diffHelper *DiffHelper,
	customPatchHelper *CustomPatchHelper,
	cherryPickHelper *CherryPickHelper,
	mergeAndRebaseHelper *MergeAndRebaseHelper,
	bisectHelper *BisectHelper,
) *ModeHelper {
	return &ModeHelper{
		c:                    c,
		diffHelper:           diffHelper,
		customPatchHelper:    customPatchHelper,
		cherryPickHelper:     cherryPickHelper,
		mergeAndRebaseHelper: mergeAndRebaseHelper,
		bisectHelper:         bisectHelper,
	}
}

// Fork: ModeKind tells apart the modes that Escape asks about before it resets them (see
// controllers/fork_leave_confirm.go).
type ModeKind int

const (
	ModeOther ModeKind = iota
	ModeDiffing
	ModeCustomPatch
)

type ModeStatus struct {
	Kind        ModeKind
	IsActive    func() bool
	InfoLabel   func() string
	CancelLabel func() string
	Reset       func() error
}

func (self *ModeHelper) Statuses() []ModeStatus {
	// Fork: no repository modes exist on the initial empty screen.
	if self.c.Git() == nil {
		return nil
	}
	return []ModeStatus{
		{
			Kind:     ModeDiffing,
			IsActive: self.c.Modes().Diffing.Active,
			InfoLabel: func() string {
				return self.withResetButton(
					fmt.Sprintf(
						"%s %s",
						self.c.Tr.ShowingGitDiff,
						"git diff "+strings.Join(self.diffHelper.DiffArgs(), " "),
					),
					style.FgMagenta,
				)
			},
			CancelLabel: func() string {
				return self.c.Tr.CancelDiffingMode
			},
			Reset: self.diffHelper.ExitDiffMode,
		},
		{
			Kind:     ModeCustomPatch,
			IsActive: self.c.Git().Patch.PatchBuilder.Active,
			InfoLabel: func() string {
				return self.withResetButton(self.c.Tr.BuildingPatch, style.FgYellow.SetBold())
			},
			CancelLabel: func() string {
				return self.c.Tr.ResetCustomPatch
			},
			Reset: self.customPatchHelper.Reset,
		},
		{
			IsActive: self.c.Modes().Filtering.Active,
			InfoLabel: func() string {
				return self.withResetButton(self.filterDescription(false), style.FgRed)
			},
			CancelLabel: func() string {
				return self.c.Tr.ExitFilterMode
			},
			Reset: self.ExitFilterMode,
		},
		{
			IsActive: self.c.Modes().MarkedBaseCommit.Active,
			InfoLabel: func() string {
				return self.withResetButton(
					self.c.Tr.MarkedBaseCommitStatus,
					style.FgCyan,
				)
			},
			CancelLabel: func() string {
				return self.c.Tr.CancelMarkedBaseCommit
			},
			Reset: self.mergeAndRebaseHelper.ResetMarkedBaseCommit,
		},
		{
			IsActive: self.c.Modes().CherryPicking.Active,
			InfoLabel: func() string {
				copiedCount := len(self.c.Modes().CherryPicking.CherryPickedCommits)
				text := self.c.Tr.CommitsCopied
				if copiedCount == 1 {
					text = self.c.Tr.CommitCopied
				}

				return self.withResetButton(
					fmt.Sprintf(
						"%d %s",
						copiedCount,
						text,
					),
					style.FgCyan,
				)
			},
			CancelLabel: func() string {
				return self.c.Tr.ResetCherryPickShort
			},
			Reset: self.cherryPickHelper.Reset,
		},
		{
			IsActive: func() bool {
				return !self.suppressWorkingTreeStateMode && self.c.Git().Status.WorkingTreeState().Any()
			},
			InfoLabel: func() string {
				workingTreeState := self.c.Git().Status.WorkingTreeState()
				return self.withResetButton(
					workingTreeState.Title(self.c.Tr), style.FgYellow,
				)
			},
			CancelLabel: func() string {
				return fmt.Sprintf(self.c.Tr.AbortTitle, self.c.Git().Status.WorkingTreeState().CommandName())
			},
			Reset: self.mergeAndRebaseHelper.AbortMergeOrRebaseWithConfirm,
		},
		{
			IsActive: func() bool {
				return self.c.Model().BisectInfo.Started()
			},
			InfoLabel: func() string {
				return self.withResetButton(self.c.Tr.Bisect.Bisecting, style.FgGreen)
			},
			CancelLabel: func() string {
				return self.c.Tr.Actions.ResetBisect
			},
			Reset: self.bisectHelper.Reset,
		},
	}
}

func (self *ModeHelper) withResetButton(content string, textStyle style.TextStyle) string {
	return textStyle.Sprintf(
		"%s %s",
		content,
		style.AttrUnderline.Sprint(self.c.Tr.ResetInParentheses),
	)
}

// filterDescription describes the active log filter in plain text, as the status bar
// shows it without the reset button. With marked, its values are marked for a prompt
// (see promptmark). The status bar and the show-in-Commits question both use it.
// Fork: a commit scope describes itself (fork_commit_scope_filter.go).
func (self *ModeHelper) filterDescription(marked bool) string {
	if self.c.Modes().Filtering.HasCommitScope() {
		return self.commitScopeDescription(marked)
	}
	path := self.c.Modes().Filtering.GetPath()
	content := lo.Ternary(path != "", path, self.c.Modes().Filtering.GetAuthor())
	if !marked {
		return fmt.Sprintf("%s '%s'", self.c.Tr.FilteringBy, content)
	}
	// A prompt marks a path and drops the quotes; promptmark has no author role, so
	// an author keeps them.
	if path != "" {
		return fmt.Sprintf("%s %s", self.c.Tr.FilteringBy, promptmark.Path(path))
	}
	return fmt.Sprintf("%s '%s'", self.c.Tr.FilteringBy, content)
}

// markValue returns s marked with role when marked is set, and s as it is otherwise, so
// that a prompt and a label can share one description.
func markValue(marked bool, role func(string) string, s string) string {
	if marked {
		return role(s)
	}
	return s
}

func (self *ModeHelper) GetActiveMode() (ModeStatus, bool) {
	return lo.Find(self.Statuses(), func(mode ModeStatus) bool {
		return mode.IsActive()
	})
}

func (self *ModeHelper) IsAnyModeActive() bool {
	return lo.SomeBy(self.Statuses(), func(mode ModeStatus) bool {
		return mode.IsActive()
	})
}

func (self *ModeHelper) ExitFilterMode() error {
	return self.ClearFiltering()
}

func (self *ModeHelper) SetFilteringPath(path string) error {
	return self.setFiltering(func() {
		self.c.Modes().Filtering.SetPath(path)
	})
}

func (self *ModeHelper) SetFilteringAuthor(author string) error {
	return self.setFiltering(func() {
		self.c.Modes().Filtering.SetAuthor(author)
	})
}

func (self *ModeHelper) setFiltering(setFilter func()) error {
	return self.changeFiltering(
		func() {
			// Whatever we were filtering by before is replaced, not added to
			self.c.Modes().Filtering.Reset()
			setFilter()
			self.c.Modes().Filtering.SetSelectedCommitHash(
				self.c.Contexts().LocalCommits.GetSelectedCommitHash())
		},
		func(land func()) {
			self.c.Contexts().LocalCommits.SetSelection(0)
			land()
		},
	)
}

func (self *ModeHelper) ClearFiltering() error {
	return self.ClearFilteringThen(nil)
}

// Fork: ClearFilteringThen clears the filter as ClearFiltering does, and then calls then on the UI
// thread, once the cursor has been placed and the screen has landed. The cursor may not be on the
// commit it was on, when the list has no such commit; then is for the caller to check that. Used by
// the guard of commands that need the whole log; see fork_filter_guard.go.
func (self *ModeHelper) ClearFilteringThen(then func()) error {
	selectedCommitHash := self.c.Contexts().LocalCommits.GetSelectedCommitHash()
	onRow := self.c.Contexts().LocalCommits.CursorOnCollapsedRow()

	// Fork: clearing a commit scope keeps the screen mode and focuses Commits (see fork_commit_scope_filter.go).
	layout := self.pathFilteringLayout
	if self.c.Modes().Filtering.HasCommitScope() {
		layout = self.commitScopeFilteringLayout
	}

	return self.changeFilteringWithLayout(
		self.c.Modes().Filtering.Reset,
		func(land func()) {
			// Fork: find the commit that was last selected in filtering mode, or else the
			// commit selected before filtering, and load the list further when it is outside
			// the limited list. See fork_show_in_commits.go.
			self.selectCommitAfterClearingFilter(selectedCommitHash, self.c.Modes().Filtering.GetSelectedCommitHash(), onRow, func() {
				land()
				if then != nil {
					then()
				}
			})
		},
		layout,
	)
}

// changeFiltering applies a change to the filtering mode: setFilter mutates the
// mode, then the views whose contents depend on the filter are reloaded, and
// selectCommit puts the selection where it belongs in the reloaded commit list,
// then calls land to apply the screen mode and focus.
//
// Reloading the commit list can take seconds in a big repo, so it happens on a
// worker with a waiting status. Everything the user can see of the change waits
// for it: the screen mode, the focused panel and the reloaded lists all land in
// the same frame, from the refresh's Then, rather than framing an unfiltered
// list as if it were the filtered one. Until then the pre-change state stays on
// screen, and it stays consistent, because the only thing that has changed
// behind it is the filter that the reload is in the middle of applying. The one
// thing that can't wait is the mode indicator in the information panel: the
// filter has to be set before the reload can use it, so the indicator leads the
// lists by however long the reload takes.
//
// Input is blocked for the duration: the keys the user presses arrive after the
// change, which is where they meant them to go, and it keeps a second filter
// change from racing this one — they would both refresh with whichever filter
// happened to be set when their git commands ran.
func (self *ModeHelper) changeFiltering(setFilter func(), selectCommit func(land func())) error {
	return self.changeFilteringWithLayout(setFilter, selectCommit, self.pathFilteringLayout)
}

// pathFilteringLayout focuses Commits when a path or author filter is applied.
// Fork: upstream also switched a normal screen to half here, and back to normal when
// any filter was cleared, undoing a half screen the user chose with +. The fork's
// filters never change the screen mode; only + and - do.
func (self *ModeHelper) pathFilteringLayout(filtering bool) {
	if filtering {
		self.c.Context().Push(self.c.Contexts().LocalCommits, types.OnFocusOpts{})
	}
}

// changeFilteringWithLayout is changeFiltering with the screen mode and focus
// applied by layout when the reloaded lists land, instead of the path filter's.
// selectCommit calls land once the selection is in place. Fork: it may first load
// the commit list further, so land can run later, on the UI thread.
func (self *ModeHelper) changeFilteringWithLayout(setFilter func(), selectCommit func(land func()), layout func(filtering bool)) error {
	// Fork: see endRunsBeforeFilterChange.
	self.endRunsBeforeFilterChange()
	setFilter()

	filtering := self.c.Modes().Filtering.Active()
	message := lo.Ternary(filtering, self.c.Tr.ApplyingFilterStatus, self.c.Tr.RemovingFilterStatus)

	return self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: message}, func(gocui.Task) error {
		self.c.RefreshFromWorker(types.RefreshOptions{
			Scope:          ScopesToRefreshWhenFilteringModeChanges(),
			BatchUIUpdates: true,
			Then: func() error {
				// Fork: selectCommit may load the list further before it calls land.
				selectCommit(func() {
					layout(filtering)
					self.c.PostRefreshUpdate(self.c.Contexts().LocalCommits)
				})
				return nil
			},
		})
		return nil
	})
}

// Stashes really only need to be refreshed when filtering by path, not by author, but it's too much
// work to distinguish this, and refreshing stashes is fast, so we don't bother
func ScopesToRefreshWhenFilteringModeChanges() []types.RefreshableView {
	return []types.RefreshableView{
		types.COMMITS,
		types.SUB_COMMITS,
		types.REFLOG,
		types.STASH,
	}
}

func (self *ModeHelper) SetSuppressWorkingTreeStateMode(value bool) {
	self.suppressWorkingTreeStateMode = value
}

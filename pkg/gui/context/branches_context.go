package context

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type BranchesContext struct {
	// Fork: the filtered list with its multi-select set (see fork_ref_multi_select.go).
	*refListViewModel[*models.Branch]
	*ListContextTrait
}

var (
	_ types.IListContext    = (*BranchesContext)(nil)
	_ types.DiffableContext = (*BranchesContext)(nil)
)

func NewBranchesContext(c *ContextCommon) *BranchesContext {
	viewModel := newRefListViewModel(
		func() []*models.Branch { return c.Model().Branches },
		func(branch *models.Branch) []string {
			return []string{branch.Name}
		},
	)

	getDisplayStrings := func(_ int, _ int) [][]string {
		return presentation.GetBranchListDisplayStrings(
			viewModel.GetItems(),
			c.State().GetItemOperation,
			c.Model().PullRequestsMap,
			c.State().GetRepoState().GetScreenMode() != types.SCREEN_NORMAL,
			c.Modes().Diffing.Ref,
			c.Views().Branches.InnerWidth()+c.Views().Branches.OriginX(),
			c.Tr,
			c.UserConfig(),
			c.Model().Worktrees,
		)
	}

	self := &BranchesContext{
		refListViewModel: viewModel,
		ListContextTrait: &ListContextTrait{
			Context: NewSimpleContext(NewBaseContext(NewBaseContextOpts{
				View:                       c.Views().Branches,
				WindowName:                 "branches",
				Key:                        LOCAL_BRANCHES_CONTEXT_KEY,
				Kind:                       types.SIDE_CONTEXT,
				Focusable:                  true,
				NeedsRerenderOnWidthChange: types.NEEDS_RERENDER_ON_WIDTH_CHANGE_WHEN_WIDTH_CHANGES,
			})),
			ListRenderer: ListRenderer{
				list:              viewModel,
				getDisplayStrings: getDisplayStrings,
			},
			c: c,
		},
	}

	// Fork: the set is drawn as the list renders; see syncRefSet.
	self.afterViewportRefresh = func() { syncRefSet[*models.Branch](self, c.Tr) }

	return self
}

// HandleFocus, FocusLine and HandleRender sync the set after the list's own work, as Commits
// does (see fork_commit_multi_select.go). ListContextTrait's HandleFocus calls its own FocusLine,
// so FocusLine is overridden too.

func (self *BranchesContext) HandleFocus(opts types.OnFocusOpts) {
	self.ListContextTrait.HandleFocus(opts)
	syncRefSet[*models.Branch](self, self.ListContextTrait.c.Tr)
}

func (self *BranchesContext) FocusLine(scrollIntoView bool) {
	self.ListContextTrait.FocusLine(scrollIntoView)
	syncRefSet[*models.Branch](self, self.ListContextTrait.c.Tr)
}

func (self *BranchesContext) HandleRender() {
	self.ListContextTrait.HandleRender()
	syncRefSet[*models.Branch](self, self.ListContextTrait.c.Tr)
}

// nameColumn is the column of the rows that holds the branch's name (see refSetView).
func (self *BranchesContext) nameColumn() int {
	return presentation.BranchNameColumn(self.isFullDescription(), self.ListContextTrait.c.UserConfig())
}

// isFullDescription reports whether the rows have their full description, as they do outside the
// normal screen mode (see getDisplayStrings).
func (self *BranchesContext) isFullDescription() bool {
	return self.ListContextTrait.c.State().GetRepoState().GetScreenMode() != types.SCREEN_NORMAL
}

func (self *BranchesContext) GetSelectedRef() models.Ref {
	branch := self.GetSelected()
	if branch == nil {
		return nil
	}
	return branch
}

func (self *BranchesContext) GetDiffTerminals() []string {
	// for our local branches we want to include both the branch and its upstream
	branch := self.GetSelected()
	if branch != nil {
		names := []string{branch.ID()}
		if branch.IsTrackingRemote() {
			names = append(names, branch.ID()+"@{u}")
		}
		return names
	}
	return nil
}

func (self *BranchesContext) RefForAdjustingLineNumberInDiff() string {
	branch := self.GetSelected()
	if branch != nil {
		return branch.ID()
	}
	return ""
}

func (self *BranchesContext) ShowBranchHeadsInSubCommits() bool {
	return true
}

package context

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

type RemoteBranchesContext struct {
	// Fork: the filtered list with its multi-select set (see fork_ref_multi_select.go).
	*refListViewModel[*models.RemoteBranch]
	*ListContextTrait
	*DynamicTitleBuilder
}

var (
	_ types.IListContext    = (*RemoteBranchesContext)(nil)
	_ types.DiffableContext = (*RemoteBranchesContext)(nil)
)

func NewRemoteBranchesContext(
	c *ContextCommon,
) *RemoteBranchesContext {
	viewModel := newRefListViewModel(
		func() []*models.RemoteBranch { return c.Model().RemoteBranches },
		func(remoteBranch *models.RemoteBranch) []string {
			return []string{remoteBranch.Name}
		},
	)

	getDisplayStrings := func(_ int, _ int) [][]string {
		return presentation.GetRemoteBranchListDisplayStrings(viewModel.GetItems(), c.Modes().Diffing.Ref)
	}

	self := &RemoteBranchesContext{
		refListViewModel:    viewModel,
		DynamicTitleBuilder: NewDynamicTitleBuilder(c.Tr.RemoteBranchesDynamicTitle),
		ListContextTrait: &ListContextTrait{
			Context: NewSimpleContext(NewBaseContext(NewBaseContextOpts{
				View:                        c.Views().RemoteBranches,
				WindowName:                  "branches",
				Key:                         REMOTE_BRANCHES_CONTEXT_KEY,
				Kind:                        types.SIDE_CONTEXT,
				Focusable:                   true,
				Transient:                   true,
				NeedsRerenderOnHeightChange: true,
			})),
			ListRenderer: ListRenderer{
				list:              viewModel,
				getDisplayStrings: getDisplayStrings,
			},
			c: c,
		},
	}
	// Fork: the set is drawn as the list renders; see syncRefSet.
	self.afterViewportRefresh = func() { syncRefSet[*models.RemoteBranch](self, c.Tr) }

	return self
}

// HandleFocus, FocusLine and HandleRender sync the set after the list's own work; see
// BranchesContext.
func (self *RemoteBranchesContext) HandleFocus(opts types.OnFocusOpts) {
	self.ListContextTrait.HandleFocus(opts)
	syncRefSet[*models.RemoteBranch](self, self.ListContextTrait.c.Tr)
}

func (self *RemoteBranchesContext) FocusLine(scrollIntoView bool) {
	self.ListContextTrait.FocusLine(scrollIntoView)
	syncRefSet[*models.RemoteBranch](self, self.ListContextTrait.c.Tr)
}

func (self *RemoteBranchesContext) HandleRender() {
	self.ListContextTrait.HandleRender()
	syncRefSet[*models.RemoteBranch](self, self.ListContextTrait.c.Tr)
}

// nameColumn is the column of the rows that holds the remote branch's name (see refSetView).
func (self *RemoteBranchesContext) nameColumn() int {
	return presentation.RemoteBranchNameColumn()
}

// SetRemote shows the branches of the named remote, which the title names. The set of the list
// holds branches of one remote, so a set made for another remote is dropped (see
// fork_ref_multi_select.go).
func (self *RemoteBranchesContext) SetRemote(name string) {
	if name != self.titleRef {
		self.ClearRefSelection()
	}
	self.SetTitleRef(name)
}

func (self *RemoteBranchesContext) GetSelectedRef() models.Ref {
	remoteBranch := self.GetSelected()
	if remoteBranch == nil {
		return nil
	}
	return remoteBranch
}

func (self *RemoteBranchesContext) GetSelectedRefs() ([]models.Ref, int, int) {
	items, startIdx, endIdx := self.GetSelectedItems()

	refs := lo.Map(items, func(item *models.RemoteBranch, _ int) models.Ref {
		return item
	})

	return refs, startIdx, endIdx
}

func (self *RemoteBranchesContext) GetDiffTerminals() []string {
	itemId := self.GetSelectedItemId()

	return []string{itemId}
}

func (self *RemoteBranchesContext) RefForAdjustingLineNumberInDiff() string {
	return self.GetSelectedItemId()
}

func (self *RemoteBranchesContext) ShowBranchHeadsInSubCommits() bool {
	return true
}

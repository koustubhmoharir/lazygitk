package context

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type TagsContext struct {
	// Fork: the filtered list with its multi-select set (see fork_ref_multi_select.go).
	*refListViewModel[*models.Tag]
	*ListContextTrait
}

var (
	_ types.IListContext    = (*TagsContext)(nil)
	_ types.DiffableContext = (*TagsContext)(nil)
)

func NewTagsContext(
	c *ContextCommon,
) *TagsContext {
	viewModel := newRefListViewModel(
		func() []*models.Tag { return c.Model().Tags },
		func(tag *models.Tag) []string {
			return []string{tag.Name, tag.Message}
		},
	)

	getDisplayStrings := func(_ int, _ int) [][]string {
		return presentation.GetTagListDisplayStrings(
			viewModel.GetItems(),
			c.State().GetItemOperation,
			c.Modes().Diffing.Ref, c.Tr, c.UserConfig())
	}

	self := &TagsContext{
		refListViewModel: viewModel,
		ListContextTrait: &ListContextTrait{
			Context: NewSimpleContext(NewBaseContext(NewBaseContextOpts{
				View:       c.Views().Tags,
				WindowName: "branches",
				Key:        TAGS_CONTEXT_KEY,
				Kind:       types.SIDE_CONTEXT,
				Focusable:  true,
			})),
			ListRenderer: ListRenderer{
				list:              viewModel,
				getDisplayStrings: getDisplayStrings,
			},
			c: c,
		},
	}
	// Fork: the set is drawn as the list renders; see syncRefSet.
	self.afterViewportRefresh = func() { syncRefSet[*models.Tag](self, c.Tr) }

	return self
}

// HandleFocus, FocusLine and HandleRender sync the set after the list's own work; see
// BranchesContext.
func (self *TagsContext) HandleFocus(opts types.OnFocusOpts) {
	self.ListContextTrait.HandleFocus(opts)
	syncRefSet[*models.Tag](self, self.ListContextTrait.c.Tr)
}

func (self *TagsContext) FocusLine(scrollIntoView bool) {
	self.ListContextTrait.FocusLine(scrollIntoView)
	syncRefSet[*models.Tag](self, self.ListContextTrait.c.Tr)
}

func (self *TagsContext) HandleRender() {
	self.ListContextTrait.HandleRender()
	syncRefSet[*models.Tag](self, self.ListContextTrait.c.Tr)
}

// nameColumn is the column of the rows that holds the tag's name (see refSetView).
func (self *TagsContext) nameColumn() int {
	return presentation.TagNameColumn()
}

func (self *TagsContext) GetSelectedRef() models.Ref {
	tag := self.GetSelected()
	if tag == nil {
		return nil
	}
	return tag
}

func (self *TagsContext) GetDiffTerminals() []string {
	itemId := self.GetSelectedItemId()

	return []string{itemId}
}

func (self *TagsContext) RefForAdjustingLineNumberInDiff() string {
	return self.GetSelectedItemId()
}

func (self *TagsContext) ShowBranchHeadsInSubCommits() bool {
	return true
}

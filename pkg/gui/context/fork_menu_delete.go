package context

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// Fork: RemoveMenuItem drops an item that Delete has handled, keeping the filter
// and the selection. The row that was highlighted is highlighted again, or the
// last row when there is none after it. See controllers/fork_menu_delete.go.
func (self *MenuViewModel) RemoveMenuItem(item *types.MenuItem, useFuzzySearch bool) {
	selected := self.GetSelectedLineIdx()
	self.menuItems = lo.Without(self.menuItems, item)
	// The filter keeps the positions of the items it matched, so it is applied again.
	self.FilteredList.ReApplyFilter(useFuzzySearch)
	self.SetSelection(min(selected, len(self.GetItems())-1))
}

// OnDelete is the menu's handler of Delete, or nil when the menu has none.
func (self *MenuViewModel) OnDelete() func(*types.MenuItem) error {
	return self.onDelete
}

package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: Delete in a menu that has a delete handler (CreateMenuOptions.HandleDelete)
// removes the highlighted item. The handler removes the item from what the menu was
// made from, such as the recent repositories, and the item then leaves the menu, with
// the filter and the selection kept. In a filter, Delete removes the row only when the
// cursor is at the end of the filter's text; inside the text it deletes a character.

func (self *MenuController) deleteBinding() *types.Binding {
	return &types.Binding{
		CommandID:       "menu.delete",
		Verb:            "delete",
		Keys:            []gocui.Key{gocui.NewKeyName(gocui.KeyDelete)},
		Handler:         self.withItemGraceful(self.deleteItem),
		Description:     self.c.Tr.ForkMenuRemoveFromList,
		DisplayOnScreen: true,
	}
}

func (self *MenuController) deleteItem(item *types.MenuItem) error {
	if item.CommandID == "menu.cancel" {
		return nil
	}
	if self.context().FilterStarted() && !self.c.Views().MenuFilter.TextArea.CursorAtEnd() {
		// The key edits the filter's text, as it does in any other filter.
		return gocui.ErrKeybindingNotHandled
	}
	if err := self.context().OnDelete()(item); err != nil {
		return err
	}
	self.context().RemoveMenuItem(item, self.c.UserConfig().Gui.UseFuzzySearch())
	self.c.PostRefreshUpdate(self.context())
	return nil
}

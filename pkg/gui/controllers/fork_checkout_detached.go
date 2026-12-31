package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: s d detaches HEAD at the commit of the selected item. It is the same
// captured detached checkout as the detached item of the old s c menu, and it is
// offered in every pane that has s c: branches, remote branches, tags, and the
// commit panes.
func checkoutDetachedBinding(c *ControllerCommon, disabled func() *types.DisabledReason, handler func() error) *types.Binding {
	return &types.Binding{
		CommandID:         "commit.checkout-detached",
		Verb:              "checkout-detached",
		Handler:           handler,
		GetDisabledReason: disabled,
		Description:       c.Tr.CheckoutDetached,
	}
}

// detachedDisabledReason is the reason s d is unavailable on a commit pane. Several
// selected commits get the checkout wording, which says that one can be checked out;
// otherwise the single-item reasons of upstream apply.
func (self *BasicCommitsController) detachedDisabledReason() *types.DisabledReason {
	if self.severalCommitsSelected() {
		return &types.DisabledReason{Text: self.c.Tr.NamedCheckoutSeveralCommits}
	}
	return self.require(self.singleItemSelected())()
}

func (self *BasicCommitsController) addSelectedCheckoutBindings(bindings []*types.Binding) []*types.Binding {
	detached := checkoutDetachedBinding(self.c, self.detachedDisabledReason, self.withItem(func(commit *models.Commit) error {
		return self.c.Helpers().Refs.CheckoutCommitDetached(commit.Hash())
	}))
	return append([]*types.Binding{detached}, bindings...)
}

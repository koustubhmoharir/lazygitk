package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: g n opens the name and email menu from any side pane (helpers/fork_identity.go).
// Git refuses a commit without them, and then the same menu opens by itself.
func forkIdentityBinding(c *ControllerCommon, opts types.KeybindingsOpts) *types.Binding {
	return &types.Binding{
		CommandID:   "repo.identity",
		Verb:        "set",
		Handler:     opts.Guards.NoPopupPanel(func() error { return helpers.OpenIdentityMenu(c.HelperCommon, "") }),
		Description: c.Tr.ForkIdentityMenuTitle,
		Tooltip:     c.Tr.ForkIdentityTooltip,
	}
}

package controllers

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// forkRemotePicker offers configured remote names, with the current choice selected.
func forkRemotePicker(c *ControllerCommon, title, current string, local bool, cancel func() error, choose func(string) error) error {
	names, err := c.Git().Sync.RemoteNames()
	if err != nil {
		return err
	}
	if local {
		names = append(names, ".")
	}
	if len(names) == 0 {
		return errors.New(c.Tr.ForkFetchNoRemotes)
	}
	items := make([]*types.MenuItem, 0, len(names))
	initial := 0
	for i, name := range names {
		if name == current {
			initial = i
		}
		item := &types.MenuItem{
			CommandID: "branch.sync.remote-choice",
			Verb:      "configure",
			Label:     name,
			OnPress:   func() error { return choose(name) },
		}
		if name == "." {
			item.Label = "Local repository (.)"
		}
		items = append(items, item)
	}
	return c.Menu(types.CreateMenuOptions{Title: title, Items: items, InitialIndex: initial, OnCancel: cancel})
}

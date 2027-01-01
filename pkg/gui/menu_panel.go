package gui

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/samber/lo"
)

// note: items option is mutated by this function
func (gui *Gui) createMenu(opts types.CreateMenuOptions) error {
	// Fork: replace any outstanding prefix token when a menu is replaced.
	// The new captured flow arms its token only after this menu is installed.
	gui.invalidateForkPrefix()
	// Fork: a click in a previous menu must not count toward a double-click
	// on the same row of this one, even though both share a view.
	gui.g.ResetClickHistory()
	if !opts.HideCancel {
		// this is mutative but I'm okay with that for now
		opts.Items = append(opts.Items, &types.MenuItem{
			LabelColumns: []string{gui.c.Tr.Cancel},
			CommandID:    "menu.cancel",
			Verb:         "cancel",
			OnPress: func() error {
				if opts.OnCancel != nil {
					return opts.OnCancel()
				}
				return nil
			},
		})
	}

	maxColumnSize := 1

	// Only the primary key of each navigation binding is reserved as
	// essential; alternates (e.g. the historical j/k that lived under
	// `*Alt` fields) stay available to be reused by menu items, which
	// take precedence over the inherited list bindings.
	var essentialKeys []gocui.Key
	if len(opts.BlockUnmatchedKeys) > 0 {
		// Fork: a prefix menu's essential keys are physical (fork_menu_panel.go).
		essentialKeys = forkPrefixEssentialKeys()
	} else {
		for _, binding := range []config.Keybinding{
			gui.c.UserConfig().Keybinding.Universal.ConfirmMenu,
			gui.c.UserConfig().Keybinding.Universal.Return,
			gui.c.UserConfig().Keybinding.Universal.PrevItem,
			gui.c.UserConfig().Keybinding.Universal.NextItem,
		} {
			if keys := config.GetValidatedKeyBindingKeys(binding); len(keys) > 0 {
				essentialKeys = append(essentialKeys, keys[0])
			}
		}
	}

	// Fork: Delete is essential in a menu with a delete handler (fork_menu_delete.go).
	if opts.HandleDelete != nil {
		essentialKeys = append(essentialKeys, gocui.NewKeyName(gocui.KeyDelete))
	}

	for _, item := range opts.Items {
		if item.LabelColumns == nil {
			item.LabelColumns = []string{item.Label}
		}

		if item.OpensMenu && !forkLabelEndsWithEllipsis(item.LabelColumns[0]) {
			// Fork: fork labels already end in "…", so the upstream "..." suffix is skipped.
			item.LabelColumns[0] = fmt.Sprintf("%s...", item.LabelColumns[0])
		}

		maxColumnSize = max(maxColumnSize, len(item.LabelColumns))

		// Remove all item keybindings that are the same as one of the essential bindings
		if !opts.KeepConflictingKeybindings {
			item.Keys = lo.Filter(item.Keys, func(k gocui.Key, _ int) bool {
				return !lo.Contains(essentialKeys, k)
			})
		}
	}

	// Fork: keyless items get the free digits 1-9 (fork_menu_panel.go).
	forkAssignDigitKeys(opts, gui.c.Tr.Cancel)

	for _, item := range opts.Items {
		if len(item.LabelColumns) < maxColumnSize {
			// we require that each item has the same number of columns so we're padding out with blank strings
			// if this item has too few
			item.LabelColumns = append(item.LabelColumns, make([]string, maxColumnSize-len(item.LabelColumns))...)
		}
	}

	gui.State.Contexts.Menu.SetMenuItems(opts.Items, opts.ColumnAlignment)
	// Fork: resolve role markers before the prompt is wrapped and measured (see fork_prompt_marks.go).
	gui.State.Contexts.Menu.PromptForWidth = opts.PromptForWidth
	gui.State.Contexts.Menu.SideTooltipWidth = opts.SideTooltipWidth
	gui.State.Contexts.Menu.Anchor = opts.Anchor
	gui.State.Contexts.Menu.ActivateOnClick = opts.ActivateOnClick
	gui.State.Contexts.Menu.SetPrompt(theme.ResolvePromptMarks(opts.Prompt))
	gui.State.Contexts.Menu.SetAllowFilteringKeybindings(opts.AllowFilteringKeybindings)
	gui.State.Contexts.Menu.SetKeybindingsTakePrecedence(!opts.KeepConflictingKeybindings)
	gui.State.Contexts.Menu.SetFilterAsYouType(opts.FilterAsYouType)
	gui.State.Contexts.Menu.SetOnCancel(opts.OnCancel)
	gui.State.Contexts.Menu.SetOnDelete(opts.HandleDelete)
	gui.State.Contexts.Menu.SetBeforeAccept(opts.BeforeAccept)
	gui.State.Contexts.Menu.SetBlockUnmatchedKeys(opts.BlockUnmatchedKeys)
	// Fork: apply the current choice when the queued menu actually opens.
	gui.State.Contexts.Menu.SetSelection(opts.InitialIndex)

	gui.Views.MenuFilter.ClearTextArea()
	gui.Views.MenuFilter.RenderTextArea()

	gui.Views.Menu.Title = opts.Title
	gui.Views.Menu.FgColor = theme.GocuiDefaultTextColor

	gui.Views.Tooltip.Wrap = true
	gui.Views.Tooltip.FgColor = theme.GocuiDefaultTextColor
	gui.Views.Tooltip.Visible = true

	// resetting keybindings so that the menu-specific keybindings are registered
	gui.resetKeybindings()

	gui.c.PostRefreshUpdate(gui.State.Contexts.Menu)

	// TODO: ensure that if we're opened a menu from within a menu that it renders correctly
	gui.c.Context().Push(gui.State.Contexts.Menu, types.OnFocusOpts{})
	return nil
}

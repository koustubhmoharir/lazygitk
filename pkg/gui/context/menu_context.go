package context

import (
	"errors"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

type MenuContext struct {
	// Fork: pickers can fit their prompt to the actual menu width and show
	// a diagram beside the selected item using the existing tooltip view.
	PromptForWidth   func(int) string
	SideTooltipWidth int
	Anchor           *types.MenuAnchor
	ActivateOnClick  bool
	c                *ContextCommon

	*MenuViewModel
	*ListContextTrait
}

var _ types.IListContext = (*MenuContext)(nil)

func NewMenuContext(
	c *ContextCommon,
) *MenuContext {
	viewModel := NewMenuViewModel(c)

	return &MenuContext{
		c:             c,
		MenuViewModel: viewModel,
		ListContextTrait: &ListContextTrait{
			Context: NewSimpleContext(NewBaseContext(NewBaseContextOpts{
				View:                  c.Views().Menu,
				WindowName:            "menu",
				Key:                   "menu",
				Kind:                  types.TEMPORARY_POPUP,
				Focusable:             true,
				HasUncontrolledBounds: true,
			})),
			ListRenderer: ListRenderer{
				list:                viewModel,
				getDisplayStrings:   viewModel.GetDisplayStrings,
				getColumnAlignments: func() []utils.Alignment { return viewModel.columnAlignment },
				getNonModelItems:    viewModel.GetNonModelItems,
			},
			// While the filter row is showing, its top border covers the menu's bottom
			// border, so the footer has to be rendered on the row instead.
			renderFooter: func(footer string) {
				onFilterRow := viewModel.FilterStarted()
				c.Views().Menu.Footer = lo.Ternary(onFilterRow, "", footer)
				c.Views().MenuFilterFrame.Footer = lo.Ternary(onFilterRow, footer, "")
			},
			c: c,
		},
	}
}

type MenuViewModel struct {
	c                         *ContextCommon
	menuItems                 []*types.MenuItem
	prompt                    string
	promptLines               []string
	columnAlignment           []utils.Alignment
	allowFilteringKeybindings bool
	keybindingsTakePrecedence bool
	filterAsYouType           bool
	filterStarted             bool
	onCancel                  func() error
	onDelete                  func(*types.MenuItem) error // Fork: see fork_menu_delete.go
	beforeAccept              func() bool
	blockUnmatchedKeys        []gocui.Key
	*FilteredListViewModel[*types.MenuItem]
}

func NewMenuViewModel(c *ContextCommon) *MenuViewModel {
	self := &MenuViewModel{
		menuItems: nil,
		c:         c,
	}

	filterKeybindings := false

	self.FilteredListViewModel = NewFilteredListViewModel(
		func() []*types.MenuItem { return self.menuItems },
		func(item *types.MenuItem) []string {
			if filterKeybindings {
				return item.KeyLabels()
			}

			// Fork: filter by the plain text of the columns (fork_menu_context.go).
			if item.FilterColumns != nil {
				return forkPlainColumns(item.FilterColumns)
			}

			return forkPlainColumns(item.LabelColumns)
		},
	)

	self.FilteredListViewModel.SetPreprocessFilterFunc(func(filter string) string {
		if self.allowFilteringKeybindings && strings.HasPrefix(filter, "@") {
			filterKeybindings = true
			return filter[1:]
		}

		filterKeybindings = false
		return filter
	})

	return self
}

func (self *MenuViewModel) SetMenuItems(items []*types.MenuItem, columnAlignment []utils.Alignment) {
	self.menuItems = items
	self.columnAlignment = columnAlignment
}

func (self *MenuViewModel) SetOnCancel(onCancel func() error) {
	self.onCancel = onCancel
}

// Fork: SetOnDelete sets the handler of Delete; see fork_menu_delete.go.
func (self *MenuViewModel) SetOnDelete(onDelete func(*types.MenuItem) error) {
	self.onDelete = onDelete
}

func (self *MenuViewModel) GetPrompt() string {
	return self.prompt
}

func (self *MenuViewModel) SetPrompt(prompt string) {
	self.prompt = prompt
	self.promptLines = nil
}

func (self *MenuViewModel) GetPromptLines() []string {
	return self.promptLines
}

func (self *MenuViewModel) SetPromptLines(promptLines []string) {
	self.promptLines = promptLines
}

func (self *MenuViewModel) SetAllowFilteringKeybindings(allow bool) {
	self.allowFilteringKeybindings = allow
}

func (self *MenuViewModel) AllowFilteringKeybindings() bool {
	return self.allowFilteringKeybindings
}

func (self *MenuViewModel) SetKeybindingsTakePrecedence(value bool) {
	self.keybindingsTakePrecedence = value
}

// Whether this menu has a filter row that filters the items as the user types,
// instead of being filtered through the search prompt.
func (self *MenuViewModel) SetFilterAsYouType(value bool) {
	self.filterAsYouType = value
	self.SetFilterStarted(false)
}

func (self *MenuViewModel) FilterAsYouType() bool {
	return self.filterAsYouType
}

// Whether the user has started to filter, which is when the filter row appears.
func (self *MenuViewModel) SetFilterStarted(value bool) {
	self.filterStarted = value
	// As long as there is nothing to type into, printable keys keep driving the
	// menu, so that the configured navigation keys work like in any other menu.
	self.c.Views().MenuFilter.KeybindOnEdit = !value
}

func (self *MenuViewModel) FilterStarted() bool {
	return self.filterStarted
}

// TODO: move into presentation package
func (self *MenuViewModel) GetDisplayStrings(_ int, _ int) [][]string {
	menuItems := self.FilteredListViewModel.GetItems()

	return lo.Map(menuItems, func(item *types.MenuItem, _ int) []string {
		// Fork: the columns are resolved into a new slice, so styling does not
		// accumulate on the item across renders (fork_menu_context.go).
		displayStrings := forkMenuDisplayColumns(item)
		if item.DisabledReason != nil {
			// Fork: an inapplicable reason means the command has nothing to act on
			// here, so it is faded; a failed precondition is struck through.
			if item.DisabledReason.Inapplicable {
				displayStrings[0] = style.FgDefault.SetDim().Sprint(displayStrings[0])
			} else {
				displayStrings[0] = style.FgDefault.SetStrikethrough().Sprint(displayStrings[0])
			}
		}

		keyLabel := ""
		labels := item.KeyLabels()
		if item.Binding == nil && len(labels) > 1 {
			labels = labels[:1]
		}
		if len(labels) > 0 {
			keyLabel = style.FgCyan.Sprint(strings.Join(labels, ", "))
		}

		checkMark := ""
		switch item.Widget {
		case types.MenuWidgetNone:
			// do nothing
		case types.MenuWidgetRadioButtonSelected:
			checkMark = "(•)"
		case types.MenuWidgetRadioButtonUnselected:
			checkMark = "( )"
		case types.MenuWidgetCheckboxSelected:
			checkMark = "[✓]"
		case types.MenuWidgetCheckboxUnselected:
			checkMark = "[ ]"
		}

		// Fork: the arrow column between the key and the check mark (fork_menu_context.go).
		displayStrings = utils.Prepend(displayStrings, keyLabel, forkKeyArrow(len(labels) > 0), checkMark)
		return displayStrings
	})
}

func (self *MenuViewModel) GetNonModelItems() []*NonModelItem {
	result := []*NonModelItem{}
	result = append(result, lo.Map(self.promptLines, func(line string, _ int) *NonModelItem {
		return &NonModelItem{
			Index:   0,
			Column:  0,
			Content: line,
		}
	})...)

	// Don't display section headers when we are filtering, and the filter mode
	// is fuzzy. The reason is that filtering changes the order of the items
	// (they are sorted by best match), so all the sections would be messed up.
	if self.FilteredListViewModel.IsFiltering() && self.c.UserConfig().Gui.UseFuzzySearch() {
		return result
	}

	menuItems := self.FilteredListViewModel.GetItems()
	var prevSection *types.MenuSection
	for i, menuItem := range menuItems {
		if menuItem.Section != nil && menuItem.Section != prevSection {
			if prevSection != nil {
				result = append(result, &NonModelItem{
					Index:   i,
					Column:  1,
					Content: "",
				})
			}

			result = append(result, &NonModelItem{
				Index:   i,
				Column:  1,
				Content: style.FgGreen.SetBold().Sprint(formatListSectionHeader(menuItem.Section.Title)),
			})
			prevSection = menuItem.Section
		}
	}

	return result
}

func (self *MenuContext) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	// Fork: a prefix menu reserves physical navigation (fork_menu_context.go).
	opts = self.applyForkPrefixKeys(opts)
	basicBindings := self.ListContextTrait.GetKeybindings(opts)

	if self.filterAsYouType {
		// A menu item's keys are shown as a reminder of what they do outside the
		// menu, but pressing one types it into the filter rather than executing the
		// item, so we don't bind them at all. That leaves the bindings that drive
		// the menu itself, and the printable ones among those give way to the filter
		// as soon as there is something to type into (see View.KeybindOnEdit).
		return basicBindings
	}

	menuItemsWithKeys := lo.Filter(self.menuItems, func(item *types.MenuItem, _ int) bool {
		return len(item.Keys) > 0
	})

	menuItemBindings := lo.Map(menuItemsWithKeys, func(item *types.MenuItem, _ int) *types.Binding {
		return &types.Binding{
			// Binding identity follows the item; disabled checks and row identity stay unchanged.
			Keys:           item.Keys,
			DefaultCommand: len(self.blockUnmatchedKeys) > 0,
			CommandID:      item.CommandID,
			CommandIDFunc:  item.GetCommandID,
			Verb:           item.Verb,
			VerbFunc:       item.GetVerb,
			Handler:        func() error { return self.OnMenuPress(item) },
		}
	})

	if self.keybindingsTakePrecedence {
		// This is used for all normal menus except the keybindings menu. In this case we want the
		// bindings of the menu items to have higher precedence than the builtin bindings; this
		// allows assigning a keybinding to a menu item that overrides a non-essential binding such
		// as 'j', 'k', 'H', 'L', etc. This is safe to do because the essential bindings such as
		// confirm and return have already been removed from the menu items in this case.
		// Fork: blocked keys of a prefix menu (fork_menu_context.go).
		return append(append(menuItemBindings, self.forkBlockedKeyBindings()...), basicBindings...)
	}

	// For the keybindings menu we didn't remove the essential bindings from the menu items, because
	// it is important to see all bindings (as a cheat sheet for what the keys are when the menu is
	// not open). Therefore we want the essential bindings to have higher precedence than the menu
	// item bindings.
	return append(basicBindings, menuItemBindings...)
}

// Fork: a command whose CommandActive is false does nothing when its item is
// pressed, and so does an inapplicable default command without ExplainDisabled.
// Any other disabled item shows its reason, as upstream does.
func (self *MenuContext) OnMenuPress(selectedItem *types.MenuItem) error {
	if selectedItem != nil && selectedItem.Binding != nil && selectedItem.Binding.CommandActive != nil && !selectedItem.Binding.CommandActive() {
		return nil
	}
	// Fork: a menu item's disabled reason, when it is inapplicable and the item is a
	// default command, stays silent here; the palette sets ExplainDisabled to say why.
	if selectedItem != nil && selectedItem.DisabledReason != nil {
		if selectedItem.Binding != nil && selectedItem.Binding.DefaultCommand && selectedItem.DisabledReason.Inapplicable && !selectedItem.ExplainDisabled {
			return nil
		}
		if selectedItem.DisabledReason.ShowErrorInPanel {
			return errors.New(selectedItem.DisabledReason.Text)
		}

		self.c.ErrorToast(self.c.Tr.DisabledMenuItemPrefix + selectedItem.DisabledReason.Text)
		return nil
	}

	if self.beforeAccept != nil && !self.beforeAccept() {
		return nil
	}

	self.c.Context().Pop()

	if selectedItem == nil {
		if self.onCancel != nil {
			return self.onCancel()
		}
		return nil
	}

	if err := selectedItem.OnPress(); err != nil {
		return err
	}

	return nil
}

// There is currently no need to use range-select in a menu so we're disabling it.
func (self *MenuContext) RangeSelectEnabled() bool {
	return false
}

// A menu that filters as you type points the keyboard at its filter input, so
// that whatever the user types ends up there. Keys that the input doesn't take
// still reach the menu, because the input view is embedded in the menu view.
func (self *MenuContext) GetInputViewName() string {
	if self.filterAsYouType {
		return self.c.Views().MenuFilter.Name()
	}

	return self.GetViewName()
}

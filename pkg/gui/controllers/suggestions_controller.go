package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type SuggestionsController struct {
	baseController
	*ListControllerTrait[*types.Suggestion]
	c              *ControllerCommon
	listController *ListController
}

var _ types.IController = &SuggestionsController{}

func NewSuggestionsController(
	c *ControllerCommon,
	listController *ListController,
) *SuggestionsController {
	return &SuggestionsController{
		baseController: baseController{},
		ListControllerTrait: NewListControllerTrait(
			c,
			c.Contexts().Suggestions,
			c.Contexts().Suggestions.GetSelected,
			c.Contexts().Suggestions.GetSelectedItems,
		),
		c:              c,
		listController: listController,
	}
}

func (self *SuggestionsController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	bindings := []*types.Binding{
		{
			Keys:              opts.GetKeys(opts.Config.Universal.ConfirmSuggestion),
			Handler:           func() error { return self.context().State.OnConfirm() },
			GetDisabledReason: self.require(self.singleItemSelected()),
			CommandID:         "suggestion.accept",
			Verb:              "accept-suggestion",
		},
		{
			Keys:      opts.GetKeys(opts.Config.Universal.Return),
			Handler:   func() error { return self.context().State.OnClose() },
			CommandID: "suggestion.cancel",
			Verb:      "cancel",
		},
		{
			Keys:      opts.GetKeys(opts.Config.Universal.TogglePanel),
			Handler:   self.switchToPrompt,
			CommandID: "prompt.focus-input",
			Verb:      "focus-prompt",
		},
		{
			// Fork: Up on the first suggestion returns to the prompt; elsewhere it
			// moves up the list. The list controller is attached before this
			// controller (see controllers.go), so this binding replaces its
			// previous-item binding.
			Tag:  "navigation",
			Keys: opts.GetKeys(opts.Config.Universal.PrevItem),
			Handler: func() error {
				if self.context().GetSelectedLineIdx() == 0 {
					return self.switchToPrompt()
				}
				return self.listController.HandlePrevLine()
			},
			CommandID: "suggestion.up-to-prompt",
			Verb:      "focus-prompt",
		},
		{
			Keys: opts.GetKeys(opts.Config.Universal.Remove),
			Handler: func() error {
				return self.context().State.OnDeleteSuggestion()
			},
			CommandID: "suggestion.delete",
			Verb:      "delete",
		},
		{
			Keys: opts.GetKeys(opts.Config.Universal.Edit),
			Handler: func() error {
				if self.context().State.AllowEditSuggestion {
					if selectedItem := self.c.Contexts().Suggestions.GetSelected(); selectedItem != nil {
						self.c.Contexts().Prompt.GetView().TextArea.Clear()
						self.c.Contexts().Prompt.GetView().TextArea.TypeString(selectedItem.Value)
						self.c.Contexts().Prompt.GetView().RenderTextArea()
						self.c.Contexts().Suggestions.RefreshSuggestions()
						return self.switchToPrompt()
					}
				}
				return nil
			},
			CommandID: "suggestion.edit",
			Verb:      "edit",
		},
	}

	return bindings
}

func (self *SuggestionsController) GetMouseKeybindings(opts types.KeybindingsOpts) []*gocui.ViewMouseBinding {
	return []*gocui.ViewMouseBinding{
		{
			ViewName:    self.c.Contexts().Prompt.GetViewName(),
			FocusedView: self.c.Contexts().Suggestions.GetViewName(),
			Key:         gocui.MouseLeft,
			Handler: func(gocui.ViewMouseBindingOpts) error {
				return self.switchToPrompt()
			},
		},
	}
}

func (self *SuggestionsController) switchToPrompt() error {
	self.c.Views().Suggestions.Subtitle = ""
	self.c.Context().Replace(self.c.Contexts().Prompt)
	return nil
}

func (self *SuggestionsController) GetOnFocusLost() func(types.OnFocusLostOpts) {
	return func(types.OnFocusLostOpts) {
		self.c.Helpers().Confirmation.DeactivatePrompt()
	}
}

func (self *SuggestionsController) context() *context.SuggestionsContext {
	return self.c.Contexts().Suggestions
}

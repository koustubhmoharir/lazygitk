package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the side panes' own keys. Tab and Shift+Tab move between the panes, and h and l between the
// tabs of the focused pane's window. They are not global, so they do nothing in the main view.
type SideWindowControllerFactory struct {
	c               *ControllerCommon
	previousTabFunc func() error
	nextTabFunc     func() error
}

func NewSideWindowControllerFactory(c *ControllerCommon, previousTabFunc func() error, nextTabFunc func() error) *SideWindowControllerFactory {
	return &SideWindowControllerFactory{c: c, previousTabFunc: previousTabFunc, nextTabFunc: nextTabFunc}
}

func (self *SideWindowControllerFactory) Create(context types.Context) types.IController {
	return NewSideWindowController(self.c, context, self.previousTabFunc, self.nextTabFunc)
}

type SideWindowController struct {
	baseController
	c               *ControllerCommon
	context         types.Context
	previousTabFunc func() error
	nextTabFunc     func() error
}

func NewSideWindowController(
	c *ControllerCommon,
	context types.Context,
	previousTabFunc func() error,
	nextTabFunc func() error,
) *SideWindowController {
	return &SideWindowController{
		baseController:  baseController{},
		c:               c,
		context:         context,
		previousTabFunc: previousTabFunc,
		nextTabFunc:     nextTabFunc,
	}
}

func (self *SideWindowController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	return []*types.Binding{
		{Keys: opts.GetKeys(opts.Config.Universal.PrevBlock), Handler: self.previousSideWindow, CommandID: "navigation.panel.previous", Verb: "previous-panel"},
		{Keys: opts.GetKeys(opts.Config.Universal.NextBlock), Handler: self.nextSideWindow, CommandID: "navigation.panel.next", Verb: "next-panel"},
		{Keys: opts.GetKeys(opts.Config.Universal.PrevTab), Handler: self.previousTabFunc, CommandID: "navigation.panel.previous-tab", Verb: "previous-tab"},
		{Keys: opts.GetKeys(opts.Config.Universal.NextTab), Handler: self.nextTabFunc, CommandID: "navigation.panel.next-tab", Verb: "next-tab"},
	}
}

func (self *SideWindowController) Context() types.Context {
	return nil
}

func (self *SideWindowController) previousSideWindow() error {
	windows := self.c.Helpers().Window.SideWindows()
	currentWindow := self.c.Helpers().Window.CurrentWindow()
	var newWindow string
	if currentWindow == "" || currentWindow == windows[0] {
		newWindow = windows[len(windows)-1]
	} else {
		for i := range windows {
			if currentWindow == windows[i] {
				newWindow = windows[i-1]
				break
			}
			if i == len(windows)-1 {
				return nil
			}
		}
	}

	context := self.c.Helpers().Window.GetContextForWindow(newWindow)

	self.c.Context().Push(context, types.OnFocusOpts{})
	return nil
}

func (self *SideWindowController) nextSideWindow() error {
	windows := self.c.Helpers().Window.SideWindows()
	currentWindow := self.c.Helpers().Window.CurrentWindow()
	var newWindow string
	if currentWindow == "" || currentWindow == windows[len(windows)-1] {
		newWindow = windows[0]
	} else {
		for i := range windows {
			if currentWindow == windows[i] {
				newWindow = windows[i+1]
				break
			}
			if i == len(windows)-1 {
				return nil
			}
		}
	}

	context := self.c.Helpers().Window.GetContextForWindow(newWindow)

	self.c.Context().Push(context, types.OnFocusOpts{})
	return nil
}

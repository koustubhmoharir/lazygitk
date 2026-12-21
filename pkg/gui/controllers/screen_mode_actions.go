package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type ScreenModeActions struct {
	c *ControllerCommon
}

func (self *ScreenModeActions) Next() error {
	// Fork: the mode is recorded for the area of the focused window, and cycles from
	// that area's own mode (fork_screen_mode_area.go)
	mode := nextIntInCycle(
		[]types.ScreenMode{types.SCREEN_NORMAL, types.SCREEN_HALF, types.SCREEN_FULL},
		self.focusedAreaScreenMode(),
	)
	if self.skipMainHalf(mode) {
		mode = types.SCREEN_FULL
	}
	self.setScreenModeInFocusedArea(mode)

	self.rerenderViewsWithScreenModeDependentContent()
	return nil
}

func (self *ScreenModeActions) Prev() error {
	// Fork: the mode is recorded for the area of the focused window (fork_screen_mode_area.go)
	mode := prevIntInCycle(
		[]types.ScreenMode{types.SCREEN_NORMAL, types.SCREEN_HALF, types.SCREEN_FULL},
		self.c.State().GetRepoState().GetScreenMode(),
	)
	if self.skipMainHalf(mode) {
		mode = types.SCREEN_NORMAL
	}
	self.setScreenModeInFocusedArea(mode)

	self.rerenderViewsWithScreenModeDependentContent()
	return nil
}

// these views need to be re-rendered when the screen mode changes. The commits view,
// for example, will show authorship information in half and full screen mode.
func (self *ScreenModeActions) rerenderViewsWithScreenModeDependentContent() {
	for _, context := range self.c.Context().AllList() {
		if context.NeedsRerenderOnWidthChange() == types.NEEDS_RERENDER_ON_WIDTH_CHANGE_WHEN_SCREEN_MODE_CHANGES {
			self.rerenderView(context.GetView())
		}
	}

	// Fork: blame and merge own the main window and reflow their cached text on resize.
	// Rendering the underlying file here would replace the blame view.
	if current := self.c.Context().CurrentStatic(); current == self.c.Contexts().Blame || current == self.c.Contexts().MergeWorkspace {
		return
	}

	// Rerender the main view; for views that display a diff this is necessary in case a custom diff
	// renderer depends on the width of the view. For other views it isn't needed, but we don't
	// bother making a distinction here, as rerendering the main view unnecessarily is not a big
	// deal.
	self.c.Context().CurrentSide().HandleRenderToMain()
}

func (self *ScreenModeActions) rerenderView(view *gocui.View) {
	context, ok := self.c.Helpers().View.ContextForView(view.Name())
	if !ok {
		self.c.Log.Errorf("no context found for view %s", view.Name())
		return
	}

	context.HandleRender()
}

func nextIntInCycle(sl []types.ScreenMode, current types.ScreenMode) types.ScreenMode {
	for i, val := range sl {
		if val == current {
			if i == len(sl)-1 {
				return sl[0]
			}
			return sl[i+1]
		}
	}
	return sl[0]
}

func prevIntInCycle(sl []types.ScreenMode, current types.ScreenMode) types.ScreenMode {
	for i, val := range sl {
		if val == current {
			if i > 0 {
				return sl[i-1]
			}
			return sl[len(sl)-1]
		}
	}
	return sl[len(sl)-1]
}

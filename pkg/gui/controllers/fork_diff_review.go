package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

func (self *MainViewController) toggleTextBinding() *types.Binding {
	return &types.Binding{
		CommandID:     "diff.toggle-text",
		Verb:          "toggle-text",
		Description:   self.c.Tr.DiffToggleTextDescription,
		CommandActive: func() bool { return self.context.Review != nil },
		GetDisabledReason: func() *types.DisabledReason {
			if self.context.Review == nil {
				return &types.DisabledReason{Inapplicable: true}
			}
			return nil
		},
		Handler: func() error {
			if self.context.Review != nil {
				self.context.Review.Toggle()
			}
			return nil
		},
	}
}

func (self *MainViewController) reviewRangeDisabledReason() *types.DisabledReason {
	if self.context.Review != nil {
		return &types.DisabledReason{Text: self.c.Tr.RangeNeedsShiftReason}
	}
	return self.diffSelectionDisabledReason()
}

func (self *MainViewController) reviewShiftClickBinding() *gocui.ViewMouseBinding {
	return &gocui.ViewMouseBinding{
		ViewName:    self.context.GetViewName(),
		Key:         gocui.MouseLeft,
		Modifier:    gocui.ModShift,
		FocusedView: self.context.GetViewName(),
		Handler: func(opts gocui.ViewMouseBindingOpts) error {
			if review := self.context.Review; review != nil {
				review.Click(opts.X, opts.Y, true, false)
				self.syncReviewSide()
				if !review.Text {
					return self.onDragInFocusedView(opts)
				}
				return nil
			}
			return self.editClickedLine(opts)
		},
	}
}

func (self *MainViewController) reviewClick(opts gocui.ViewMouseBindingOpts) error {
	review := self.context.Review
	gutter := review.Click(opts.X, opts.Y, false, opts.IsDoubleClick)
	self.syncReviewSide()
	if !review.Text {
		self.diffSelectState().Mode = types.DiffSelectModeLine
		self.selectClickedDiffLine(opts.Y)
		if gutter {
			// A click on a changed line never moves the view, also where its block starts above it. On an
			// unchanged line the nearest block is selected, which may have to be scrolled to.
			self.startHunkMode(!self.c.Helpers().DiffLine.IsChangeLine(self.context.GetView(), opts.Y))
		}
	}
	return nil
}

// startHunkMode selects the change block around the selected line, which the key and a click on a line number
// do. Leaving the block goes back to that line.
func (self *MainViewController) startHunkMode(scrollIntoView bool) {
	line := self.context.GetView().SelectedLineIdx()
	if review := self.context.Review; review != nil {
		review.BlockAnchor = line
	}
	sel := self.diffSelectState()
	sel.Mode = types.DiffSelectModeHunk
	sel.UserEnabledHunkMode = true
	self.selectHunkAround(line, scrollIntoView)
}

func (self *MainViewController) textReviewDisabledReason() *types.DisabledReason {
	if self.context.Review != nil && self.context.Review.Text {
		return &types.DisabledReason{Text: self.c.Tr.PressSpaceForRowsReason, SilentAsSingleKey: true}
	}
	return nil
}

// syncReviewSide keeps actions on the side selected by the review pointer.
func (self *MainViewController) syncReviewSide() {
	review := self.context.Review
	session := newWorkingFileEditor(self.c).shownIn(self.context)
	if review != nil && session != nil && session.CanSwitchSides() && session.Active() != review.Side {
		session.SwitchActive()
		self.context.GetView().Subtitle = newWorkingFileEditor(self.c).subtitle(session, builtinDiffOptions(self.c).Subtitle)
	}
}

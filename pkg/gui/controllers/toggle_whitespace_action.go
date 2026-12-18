package controllers

import "github.com/jesseduffield/lazygit/pkg/gui/context"

type ToggleWhitespaceAction struct {
	c *ControllerCommon
}

func (self *ToggleWhitespaceAction) Call() error {
	self.c.UserConfig().Git.IgnoreWhitespaceInDiffView = !self.c.UserConfig().Git.IgnoreWhitespaceInDiffView

	// Fork: the blame view is a main pane of its own, so the side panel beneath it is not the thing to draw
	// again: the blame is read again, since ignoring whitespace changes which commit a line comes from.
	if self.c.Context().Current().GetKey() == context.BLAME_CONTEXT_KEY {
		self.c.Helpers().Blame.Refresh()
		return nil
	}

	// You toggle this to see whether what you are looking at is more than
	// reindentation, so that is the thing to keep in front of you — even though
	// ignoring whitespace, unlike the other ways of re-rendering a diff, can take
	// the line away entirely along with the hunk or file it was in.
	self.c.Helpers().DiffLine.PreserveDiffPositionOnRerender(self.c.Contexts().Normal.GetView())
	self.c.Helpers().DiffLine.PreserveDiffPositionOnRerender(self.c.Contexts().NormalSecondary.GetView())
	self.c.Context().CurrentSide().HandleRenderToMain()
	return nil
}

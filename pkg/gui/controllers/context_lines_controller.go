package controllers

import (
	"fmt"
	"math"

	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// This controller lets you change the context size for diffs. The 'context' in 'context size' refers to the conventional meaning of the word 'context' in a diff, as opposed to lazygit's own idea of a 'context'.

type ContextLinesController struct {
	baseController
	c *ControllerCommon
}

var _ types.IController = &ContextLinesController{}

func NewContextLinesController(
	c *ControllerCommon,
) *ContextLinesController {
	return &ContextLinesController{
		baseController: baseController{},
		c:              c,
	}
}

func (self *ContextLinesController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	bindings := []*types.Binding{
		{
			CommandID:   "diff.context.increase",
			Verb:        "increase-context",
			Keys:        opts.GetKeys(opts.Config.Universal.IncreaseContextInDiffView),
			Handler:     self.Increase,
			Description: self.c.Tr.IncreaseContextInDiffView,
			Tooltip:     self.c.Tr.IncreaseContextInDiffViewTooltip,
		},
		{
			CommandID:   "diff.context.decrease",
			Verb:        "decrease-context",
			Keys:        opts.GetKeys(opts.Config.Universal.DecreaseContextInDiffView),
			Handler:     self.Decrease,
			Description: self.c.Tr.DecreaseContextInDiffView,
			Tooltip:     self.c.Tr.DecreaseContextInDiffViewTooltip,
		},
		// Fork: the whole file in place of the context, in the built-in view (see ToggleWholeFile).
		{
			CommandID:         "diff.toggle-whole-file",
			Verb:              "toggle-whole-file",
			Handler:           self.ToggleWholeFile,
			GetDisabledReason: self.canToggleWholeFile,
			Description:       self.c.Tr.ToggleWholeFileInDiffView,
			Tooltip:           self.c.Tr.ToggleWholeFileInDiffViewTooltip,
			Checked:           self.wholeFileChecked,
		},
		// Fork: the built-in view's layout, cycled through automatic, side by side and inline (see CycleLayout).
		{
			CommandID:         "diff.cycle-layout",
			Verb:              "cycle-layout",
			Handler:           self.CycleLayout,
			GetDisabledReason: self.canCycleLayout,
			Description:       self.c.Tr.CycleDiffLayoutInDiffView,
			DescriptionFunc:   func() string { return fmt.Sprintf(self.c.Tr.DiffLayoutMenuLabel, self.layoutName()) },
			Tooltip:           self.c.Tr.CycleDiffLayoutInDiffViewTooltip,
		},
		// Fork: the language that the file's text is coloured as, chosen for its extension (see SyntaxLanguage).
		{
			CommandID:         "diff.syntax-language",
			Verb:              "syntax-language",
			Handler:           self.SyntaxLanguage,
			GetDisabledReason: self.canSyntaxLanguage,
			Description:       self.c.Tr.SyntaxLanguageInDiffView,
			Tooltip:           self.c.Tr.SyntaxLanguageInDiffViewTooltip,
		},
	}

	return bindings
}

func (self *ContextLinesController) Context() types.Context {
	return nil
}

func (self *ContextLinesController) Increase() error {
	if self.c.UserConfig().Git.DiffContextSize < math.MaxUint64 {
		self.c.UserConfig().Git.DiffContextSize++
	}
	return self.applyChange()
}

func (self *ContextLinesController) Decrease() error {
	if self.c.UserConfig().Git.DiffContextSize > 0 {
		self.c.UserConfig().Git.DiffContextSize--
	}
	return self.applyChange()
}

func (self *ContextLinesController) applyChange() error {
	self.c.Toast(self.contextSizeToast(self.c.UserConfig().Git.DiffContextSize))
	return self.rerender()
}

// contextSizeToast says how many lines of context are shown around changes. One line and no
// lines have their own wording.
func (self *ContextLinesController) contextSizeToast(size uint64) string {
	switch size {
	case 0:
		return self.c.Tr.ContextLinesShowingNone
	case 1:
		return self.c.Tr.ContextLinesShowingOne
	default:
		return fmt.Sprintf(self.c.Tr.ContextLinesShowing, size)
	}
}

// rerender renders the diff again with the changed options, keeping the place the user is
// reading (see PreserveDiffPositionOnRerender).
func (self *ContextLinesController) rerender() error {
	currentContext := self.c.Context().CurrentSide()
	// The diff is about to be rendered again with more or less context around
	// each change, which reads as the lines you were looking at moving up or down
	// the view; keep them where they are instead.
	self.c.Helpers().DiffLine.PreserveDiffPositionOnRerender(self.c.Contexts().Normal.GetView())
	self.c.Helpers().DiffLine.PreserveDiffPositionOnRerender(self.c.Contexts().NormalSecondary.GetView())
	currentContext.HandleRenderToMain()
	return nil
}

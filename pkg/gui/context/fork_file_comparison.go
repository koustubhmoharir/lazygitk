package context

import "github.com/jesseduffield/lazygit/pkg/gui/types"

// Fork: the comparison of two files (n f) is a workspace of its own, which the Status panel
// owns: the focus stack is Status with the diff or the diff editor over it, so what renders
// "the current side panel" again renders the comparison. The comparison itself is the edit
// session, which the Files context holds as it does a working file's.

// StatusContext is the Status panel's context.
type StatusContext struct {
	*SimpleContext
	// restore is how the screen was before the open comparison, and nil when none is open.
	restore *ScreenBeforeComparison
	// comparisonSource is what the focused diff acts on while the comparison is open.
	comparisonSource types.FocusedMainViewDiffSource
	// editorAwaited is set until the comparison's first rows are on screen, when the editor opens.
	editorAwaited bool
}

// AwaitEditor asks for the diff editor to be opened once the files are on screen.
func (self *StatusContext) AwaitEditor() {
	self.editorAwaited = true
}

// TakeAwaitedEditor reports whether the editor is to be opened now, and only once.
func (self *StatusContext) TakeAwaitedEditor() bool {
	awaited := self.editorAwaited
	self.editorAwaited = false
	return awaited
}

// ScreenBeforeComparison is what a comparison changes of the screen, and puts back when it is left.
type ScreenBeforeComparison struct {
	ScreenMode       types.ScreenMode
	ScreenModeArea   types.ScreenModeArea
	ShowExtrasWindow bool
}

var _ types.DiffMainViewContext = &StatusContext{}

func NewStatusContext(baseContext *BaseContext) *StatusContext {
	return &StatusContext{SimpleContext: NewSimpleContext(baseContext)}
}

// Comparing reports whether a comparison of files is open.
func (self *StatusContext) Comparing() bool {
	return self.restore != nil
}

func (self *StatusContext) StartComparing(restore ScreenBeforeComparison) {
	self.restore = &restore
}

// StopComparing ends the comparison, and returns how the screen was before it.
func (self *StatusContext) StopComparing() ScreenBeforeComparison {
	restore := *self.restore
	self.restore = nil
	self.editorAwaited = false
	return restore
}

func (self *StatusContext) SetComparisonSource(source types.FocusedMainViewDiffSource) {
	self.comparisonSource = source
}

func (self *StatusContext) GetFocusedMainViewDiffSource() types.FocusedMainViewDiffSource {
	if !self.Comparing() {
		return nil
	}
	return self.comparisonSource
}

// GetDiffMainViewType says that the diff over the comparison has lines to act on, as a working
// file's diff does. The dashboard and the log are not diffs.
func (self *StatusContext) GetDiffMainViewType() types.DiffMainViewType {
	if !self.Comparing() {
		return types.DiffMainViewTypeNone
	}
	return types.DiffMainViewTypeStaging
}

// ShowsBuiltinDiff says that the built-in view shows the comparison (see builtinDiffShower).
func (self *StatusContext) ShowsBuiltinDiff() bool {
	return self.Comparing()
}

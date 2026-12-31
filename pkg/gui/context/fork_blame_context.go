package context

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/blame"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the blame view is a main-window view, as the merge conflicts view is. It holds the stack of
// blames that Escape steps back through (see pkg/gui/blame), and the blame of the one shown, which
// is kept so that returning to it from the commit it lists needs no git.
type BlameContext struct {
	Review BlameReview
	types.Context
	// SearchTrait searches the blame's lines as the main view does, in the view's text.
	*SearchTrait
	stack blame.Stack
	// result is the blame of the frame on top of the stack, once it has loaded.
	result *git_commands.BlameResult
	// title is the view's title for that frame: the path and the version.
	title string
	// detectMoves is the blame's option to detect moved and copied lines, which stays for the session.
	detectMoves bool
	// originStack is the context stack the blame was opened on, which Escape in the first blame puts
	// back: its last context is the pane the blame was opened from.
	originStack []types.Context
	// commitFiles is the commit files list as it was before the blame entered it for a commit, nil when
	// the blame has not entered it. It is put back when the blame is left.
	commitFiles *CommitFilesState
}

func NewBlameContext(c *ContextCommon) *BlameContext {
	return &BlameContext{
		SearchTrait: NewSearchTrait(c),
		Context: NewSimpleContext(
			NewBaseContext(NewBaseContextOpts{
				Kind:                 types.MAIN_CONTEXT,
				View:                 c.Views().Blame,
				WindowName:           "main",
				Key:                  BLAME_CONTEXT_KEY,
				Focusable:            true,
				HasSelectableContent: true,
			}),
		),
	}
}

// BlameReview is installed while the view displays source text.
type BlameReview interface {
	Click(x, y int, extend, double bool)
	Selected() bool
	Clear()
	FollowLine()
	// Close ends the work for a blame that is not shown any more.
	Close()
	// SyntaxFile returns the file of the blame and the language its text is coloured as.
	SyntaxFile() (string, highlight.FileLanguage)
}

// ClearReview releases the source buffer and hooks on leave, loading or error.
func (self *BlameContext) ClearReview() {
	if self.Review != nil {
		self.Review.Close()
	}
	self.Review = nil
	view := self.GetView()
	view.ReviewLine, view.ReviewKey, view.ReviewCaret = nil, nil, nil
	view.FixedColumns = 0
}

// Stack returns the stack of blames, which the controller pushes and steps back through.
func (self *BlameContext) Stack() *blame.Stack {
	return &self.stack
}

// Result returns the blame of the frame on top of the stack, or nil when it has not loaded.
func (self *BlameContext) Result() *git_commands.BlameResult {
	return self.result
}

// SetResult records the blame of the frame on top of the stack.
func (self *BlameContext) SetResult(result *git_commands.BlameResult) {
	self.result = result
}

// Title returns the view's title for the frame on top of the stack.
func (self *BlameContext) Title() string {
	return self.title
}

// SetTitle records the view's title for the frame on top of the stack.
func (self *BlameContext) SetTitle(title string) {
	self.title = title
}

// DetectMoves reports whether the blame detects lines moved or copied within the file or from another
// file (the blame's own option, t d m). It stays on for the session.
func (self *BlameContext) DetectMoves() bool {
	return self.detectMoves
}

// SetDetectMoves sets whether the blame detects moved and copied lines.
func (self *BlameContext) SetDetectMoves(value bool) {
	self.detectMoves = value
}

// ModelSearchResults returns nothing: the blame is searched in the text of its view, as the main view is.
func (self *BlameContext) ModelSearchResults(searchStr string, caseSensitive bool) []gocui.SearchPosition {
	return nil
}

// OnSearchSelect puts the caret on the match, even on a long line whose
// start is off screen. Matches in the fixed prefix keep the source column.
func (self *BlameContext) OnSearchSelect(index int) {
	if self.Review != nil {
		self.Review.Click(self.GetView().SearchMatchColumn(), index, false, false)
	}
}

// Origin returns the pane the blame was opened from, or nil when there is none.
func (self *BlameContext) Origin() types.Context {
	if len(self.originStack) == 0 {
		return nil
	}
	return self.originStack[len(self.originStack)-1]
}

// OriginStack returns the context stack the blame was opened on, from the bottom.
func (self *BlameContext) OriginStack() []types.Context {
	return self.originStack
}

// SetOriginStack records the context stack the blame is opened on.
func (self *BlameContext) SetOriginStack(stack []types.Context) {
	self.originStack = stack
}

// SavedCommitFiles returns the commit files list as it was before the blame entered it, or nil.
func (self *BlameContext) SavedCommitFiles() *CommitFilesState {
	return self.commitFiles
}

// SetSavedCommitFiles records the commit files list as it was before the blame entered it.
func (self *BlameContext) SetSavedCommitFiles(state *CommitFilesState) {
	self.commitFiles = state
}

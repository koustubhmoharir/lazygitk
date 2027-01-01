package context

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type MainContext struct {
	// Fork: only a rendered built-in text comparison has a review cursor.
	Review     *DiffReview
	PreferText bool
	// Fork: CommitViewReturn is set while the pane shows a file opened from a commit's page, and
	// RestorePlace while the page is being shown again where it was left.
	CommitViewReturn *CommitViewReturn
	RestorePlace     CommitViewPlace

	// Fork: what the pane is still to show at its first occurrence, or empty (see PlanLanding).
	landing string
	// Fork: JumpPlace is where the page was left by the last jump from its file list, which Escape
	// goes back to. It is nil once the pane has lost the focus or shows other content.
	JumpPlace CommitViewPlace
	// Fork: CopySelection copies the selection, for Ctrl+C on a range of rows of a commit's page.
	CopySelection func() error
	*SimpleContext
	*SearchTrait

	diffSelect types.DiffSelectState
	// dragAnchorViewLine is the view line a mouse-down landed on, remembered so that a
	// drag that follows can anchor its range there. The click may have selected a whole
	// hunk, whose range anchor is the block's far end, so the clicked line can't be
	// read back from the view.
	dragAnchorViewLine int
	// selectableContentRenderKey names the render whose content HasSelectableContent
	// was worked out from. What there is to select is a property of the content, so an
	// answer about the content of another render says nothing about this one.
	selectableContentRenderKey string
	// contentIsDiff says the render this pane was last given is the diff the panel
	// beneath offers here, rather than a message or an explanation (see
	// types.ContentIsDiff). It is known as the render is asked for, well before there
	// is any content to look at.
	contentIsDiff bool
	// showsWorkingFileComparison says the render this pane was last given is a working file's
	// comparison in the built-in view, whose editing keys act on this pane (see
	// ShowsWorkingFileComparison). The Files selection says nothing about what the pane shows.
	showsWorkingFileComparison bool
	// showsCommitFileDiff says the render this pane was last given is a commit's or stash entry's
	// changed file in the built-in view, which is read-only (see fork_command_projection.go).
	showsCommitFileDiff bool
	// Fork: see ShowsCommitView.
	showsCommitView bool
	// Fork: see ShowsWorkingFolder.
	showsWorkingFolder bool
	// Fork: see ShowsCommitFolder and ShowsStashEntry.
	showsCommitFolder bool
	showsStashEntry   bool
	// Fork: the file whose content the pane shows, while it shows a file's content (see FileContent).
	fileContent *FileContent
}

// FileContent is a file whose content the pane shows as text, and the language that its text is coloured as.
type FileContent struct {
	Path     string
	Language highlight.FileLanguage
}

// FileContent returns the file whose content the pane shows as text, or nil when it shows none. It is set
// once the text is highlighted, and cleared by any other render of the pane.
func (self *MainContext) FileContent() *FileContent {
	return self.fileContent
}

// SetFileContent records the file whose content the pane shows, or nil.
func (self *MainContext) SetFileContent(value *FileContent) {
	self.fileContent = value
}

var (
	_ types.ISearchableContext = (*MainContext)(nil)
	_ types.DiffPaneContext    = (*MainContext)(nil)
)

// DiffSelectState returns the focused main view's selection mode state, for the
// controllers to read and mutate directly.
func (self *MainContext) DiffSelectState() *types.DiffSelectState {
	return &self.diffSelect
}

// ResetDiffSelectMode returns the pane's selection to the default mode — a single
// line, no range — for whenever it is established from scratch rather than moved. The
// view's range anchor is cleared too, so the next render highlights the cursor line
// only.
func (self *MainContext) ResetDiffSelectMode() {
	self.diffSelect.Mode = types.DiffSelectModeLine
	self.diffSelect.RangeIsSticky = false
	self.diffSelect.UserEnabledHunkMode = false
	self.GetView().CancelRangeSelect()
}

// SetDragAnchorViewLine records the view line a mouse-down landed on, so that a drag
// that follows can anchor its range there (see dragAnchorViewLine).
func (self *MainContext) SetDragAnchorViewLine(viewLine int) {
	self.dragAnchorViewLine = viewLine
}

// DragAnchorViewLine returns the view line the last mouse-down landed on.
func (self *MainContext) DragAnchorViewLine() int {
	return self.dragAnchorViewLine
}

// SelectableContentRenderKey returns the render HasSelectableContent describes (see
// selectableContentRenderKey).
func (self *MainContext) SelectableContentRenderKey() string {
	return self.selectableContentRenderKey
}

// SetSelectableContentRenderKey records which render HasSelectableContent describes.
func (self *MainContext) SetSelectableContentRenderKey(key string) {
	self.selectableContentRenderKey = key
}

// ContentIsDiff reports whether this pane is showing the panel's diff (see
// contentIsDiff).
func (self *MainContext) ContentIsDiff() bool {
	return self.contentIsDiff
}

// SetContentIsDiff records what kind of render the pane is being given.
func (self *MainContext) SetContentIsDiff(value bool) {
	self.contentIsDiff = value
}

// ShowsWorkingFileComparison reports whether the pane is showing a working file's comparison.
func (self *MainContext) ShowsWorkingFileComparison() bool {
	return self.showsWorkingFileComparison
}

// SetShowsWorkingFileComparison records whether the render the pane is being given is one.
func (self *MainContext) SetShowsWorkingFileComparison(value bool) {
	self.showsWorkingFileComparison = value
}

// ShowsCommitFileDiff reports whether the pane is showing a commit's or stash entry's changed file
// in the built-in view.
func (self *MainContext) ShowsCommitFileDiff() bool {
	return self.showsCommitFileDiff
}

// SetShowsCommitFileDiff records whether the render the pane is being given is one.
func (self *MainContext) SetShowsCommitFileDiff(value bool) {
	self.showsCommitFileDiff = value
}

// ShowsCommitView reports whether the pane is showing the built-in view's page of a commit.
func (self *MainContext) ShowsCommitView() bool {
	return self.showsCommitView
}

// SetShowsCommitView records whether the render the pane is being given is one.
func (self *MainContext) SetShowsCommitView(value bool) {
	self.showsCommitView = value
}

// ShowsWorkingFolder reports whether the pane is showing the built-in view's page of a folder of the
// working tree. It is a commit's page, read-only, whose files are the working tree's (see
// fork_working_folder_page.go).
func (self *MainContext) ShowsWorkingFolder() bool {
	return self.showsWorkingFolder
}

// SetShowsWorkingFolder records whether the render the pane is being given is one.
func (self *MainContext) SetShowsWorkingFolder(value bool) {
	self.showsWorkingFolder = value
}

// ShowsFolderPage reports whether the pane is showing the built-in view's page of a folder, of Files or of the
// Commit files panel.
func (self *MainContext) ShowsFolderPage() bool {
	return self.showsWorkingFolder || self.showsCommitFolder
}

// ShowsCommitFolder reports whether the pane is showing the built-in view's page of a folder of the Commit
// files panel's files: a commit's, a range's, a stash's or a comparison's. It is read-only as a folder of
// Files is, but Enter and Escape go to the Commit files panel.
func (self *MainContext) ShowsCommitFolder() bool {
	return self.showsCommitFolder
}

// SetShowsCommitFolder records whether the render the pane is being given is one.
func (self *MainContext) SetShowsCommitFolder(value bool) {
	self.showsCommitFolder = value
}

// ShowsStashEntry reports whether the pane is showing the built-in view's page of a stash entry. It is
// read-only, as a commit's page is, but its reasons say to open the file.
func (self *MainContext) ShowsStashEntry() bool {
	return self.showsStashEntry
}

// SetShowsStashEntry records whether the render the pane is being given is one.
func (self *MainContext) SetShowsStashEntry(value bool) {
	self.showsStashEntry = value
}

func NewMainContext(
	view *gocui.View,
	windowName string,
	key types.ContextKey,
	c *ContextCommon,
) *MainContext {
	ctx := &MainContext{
		SimpleContext: NewSimpleContext(
			NewBaseContext(NewBaseContextOpts{
				Kind:       types.MAIN_CONTEXT,
				View:       view,
				WindowName: windowName,
				Key:        key,
				Focusable:  true,
			})),
		SearchTrait: NewSearchTrait(c),
	}

	return ctx
}

func (self *MainContext) ModelSearchResults(searchStr string, caseSensitive bool) []gocui.SearchPosition {
	return nil
}

// When selecting a search result, collapse a range selection (whether sticky or not)
// or a hunk selection to just the matching line.
func (self *MainContext) OnSearchSelect(int) {
	self.ResetDiffSelectMode()
}

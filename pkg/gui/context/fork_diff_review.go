package context

import (
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// DiffReview connects the main controller to the currently displayed
// built-in render. A Git fallback has no review geometry.
type DiffReview struct {
	Resize         func(width int)
	Split          bool
	BlockAnchor    int
	Comparison     string
	Path           string
	Column, Scroll int
	Text           bool
	Side           filediff.Side
	SwitchSide     func()
	Toggle         func()
	Block          func()
	Clear          func() bool
	Caret          func() (filediff.Caret, bool)
	Position       func() (filediff.Position, bool)
	Restore        func(filediff.Side, filediff.Position)
	Click          func(x, y int, extend, double bool) (gutter bool)
	// Fork: Language is the language of the text of a file that the review shows, as its renderer found it,
	// and whether the review shows that file. It is nil for a review that shows no file.
	Language func(path string) (highlight.FileLanguage, bool)

	// The rest is set for a commit's page only (see gui/fork_commit_view_review.go).

	// CopySpans splits the buffer lines first to last into the parts to copy, in page order.
	CopySpans func(first, last int) []CopySpan
	// Enter says what Enter does on the row under the cursor, and Target what it does it to.
	Enter  func() CommitViewEnter
	Target func() *CommitViewTarget
	// Place returns where the page is, for showing it there again.
	Place func() CommitViewPlace
	// ListLine returns the view line of the file list's line for the path. JumpOrigin returns the
	// place to come back to after a jump from there, which has no selection, and ReturnTo shows the
	// page there, unless the place is another page's.
	ListLine   func(path string) (int, bool)
	JumpOrigin func() CommitViewPlace
	ReturnTo   func(CommitViewPlace) bool
}

// CopySpan is a part of a selection in a commit's page: text to copy as it stands, or, when Text is
// empty, the buffer lines First to Last, which are rows of one file's diff.
type CopySpan struct {
	Text        string
	First, Last int
}

// CommitViewEnter is what Enter does on a row of a commit's page.
type CommitViewEnter int

const (
	CommitViewEnterNothing CommitViewEnter = iota
	CommitViewEnterDiff
	CommitViewEnterFile
)

// CommitViewTarget is what Enter opens from a row of a commit's page.
type CommitViewTarget struct {
	// ListPath is the file of a line of the file list, whose diff Enter goes to. The rest is for
	// opening a file on its own.
	ListPath  string
	Path      string
	Submodule bool
	// Untracked is set for a file that a stash saved as untracked, which the stash's files do not list.
	Untracked bool
	// Line is the source line under the cursor, or nil for the file's first change.
	Line *CommitViewLine
}

// CommitViewLine is a line of a file's diff: what states it in a rendering, without its path, and
// the text cursor's side and position.
type CommitViewLine struct {
	Info     types.DiffLineInfo
	Side     filediff.Side
	Position filediff.Position
}

// CommitViewPlace is where a commit's page was left: the row, the scroll position and the mode.
type CommitViewPlace interface{ IsCommitViewPlace() }

// CommitViewReturn is the way back from a file opened from a commit's page.
type CommitViewReturn struct {
	// Parent is the pane whose selection the page shows.
	Parent types.Context
	Place  CommitViewPlace
	// Jump is the pane's JumpPlace, which leaving the page for the file would otherwise forget.
	Jump CommitViewPlace
	// Folder, when set, is the internal path of the folder whose page the file was opened from, which
	// Escape selects in Files again.
	Folder string
}

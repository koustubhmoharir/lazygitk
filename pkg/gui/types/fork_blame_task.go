package types

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
)

// Fork: a BlameTask draws the blame of a file in the blame view. The view's own drawing, the columns for
// its width, is done by the gui (see fork_blame_task.go in pkg/gui).

// ErrBlameBinary is what a blame's load returns for a binary file, whose text is not blamed.
var ErrBlameBinary = errors.New("binary file")

// BlamePosition is the cursor line and the scroll of the blame view.
type BlamePosition struct {
	Cursor int
	Origin int
}

// BlameTask is the blame of one version of a file: its key tells which blame it is, so that a render
// already superseded is not drawn.
type BlameTask struct {
	Key          string
	Path         string
	NotCommitted string
	Binary       string
	// Loading is the text the view shows while the blame loads. Empty keeps the view's text.
	Loading string
	// Load reads the blame, on a goroutine of its own.
	Load func() (git_commands.BlameResult, error)
	// Shown runs on the UI thread once the blame is drawn. previous is the position the view was at when
	// it was drawn, which a reload of the same blame keeps.
	Shown func(result git_commands.BlameResult, err error, previous BlamePosition)
}

// IsUpdateTask marks a BlameTask as a task of the main views, which the gui runs.
func (*BlameTask) IsUpdateTask() {}

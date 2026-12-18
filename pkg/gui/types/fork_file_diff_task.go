package types

import (
	"os/exec"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
)

// Fork: FileDiffTask shows the inline diff of one file, between two revisions of it, in the
// built-in view (see fork_file_diff_render.go). Its two versions are read on the render's own
// goroutine, through Reader, and the rows are drawn from them. A file the built-in view can't
// show (binary, or over the size the view highlights) is shown as git's own coloured diff,
// Fallback, instead.
type FileDiffTask struct {
	// Key says what the diff is of, so that a re-render of the same diff keeps its place in the
	// view, and a render of other content does not.
	Key string
	// Path is the file's path after the change, which the rows state and the highlighter reads
	// the language from.
	Path string
	// Old and New are the revisions and paths of the file's two versions.
	Old, New FileRevision
	Reader   FileReader
	// Fallback is git's own coloured diff of the file, run in place of the rows when the file
	// can't be shown by the built-in view.
	Fallback *exec.Cmd
	Options  FileDiffOptions
}

func (t *FileDiffTask) IsUpdateTask() {}

// FileRevision names a file as it is in one revision. A file that the revision doesn't have is
// empty on that side of the diff.
type FileRevision struct {
	Rev  string
	Path string
}

// FileReader reads files out of the repository for a FileDiffTask. It is called on the render's
// own goroutine, so it may run git.
type FileReader interface {
	// GetTreeEntries lists the entries of ref that pathspec names, which is none when ref has
	// no such path.
	GetTreeEntries(ref string, pathspec string) ([]git_commands.TreeEntry, error)
	// BlobContent returns the content of a blob, by its object name.
	BlobContent(object string) (string, error)
}

// FileDiffOptions is how the built-in view lays out its rows and what it says about them.
type FileDiffOptions struct {
	// Context is how many unchanged lines are shown next to each change, or a negative value
	// for the whole file.
	Context int
	// IgnoreWhitespace makes lines that differ only in their whitespace match.
	IgnoreWhitespace bool
	// FoldFormat is the text of a row that stands for folded lines, with the number of them.
	FoldFormat string
	// NoFinalNewlineNote and CarriageReturnNote are the notes shown at the end of a row.
	NoFinalNewlineNote string
	CarriageReturnNote string
	// LargeSubtitle is the view's subtitle when the file is too large for the built-in view.
	LargeSubtitle string
}

// ShowsPlaceableRows reports whether the render of task fills a main pane with rows that state
// which line of which file each row shows. The built-in view's rows do so whatever renderer
// would show them otherwise, so the line actions work on them (see DiffRowsCanBePlaced).
func ShowsPlaceableRows(task UpdateTask) bool {
	_, ok := task.(*FileDiffTask)
	return ok
}

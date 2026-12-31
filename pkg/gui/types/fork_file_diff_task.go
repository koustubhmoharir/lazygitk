package types

import (
	"fmt"
	"os/exec"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

// Fork: FileDiffTask shows the inline diff of one file, between two of its versions, in the
// built-in view (see fork_file_diff_render.go). The two versions are read on the render's own
// goroutine, through Reader, and the rows are drawn from them. A file the built-in view can't
// show (binary, over the size it highlights, a symlink, or a path with a filter) is shown as
// git's own coloured diff, Fallback, instead.
type FileDiffTask struct {
	// Key says what the diff is of, so that a re-render of the same diff keeps its place in the
	// view, and a render of other content does not.
	Key string
	// Path is the file's path after the change, which the rows state and the highlighter reads
	// the language from.
	Path string
	// Old and New are the two versions the diff compares.
	Old, New FileRevision
	// Staged, when set, is the index's version of the file, whose changes the comparison may
	// not show: the view says so when some are hidden (see filediff.HiddenBlocks).
	Staged *FileRevision
	Reader FileReader
	// Fallback is git's own coloured diff of the file, run in place of the rows when the file
	// can't be shown by the built-in view.
	Fallback *exec.Cmd
	Options  FileDiffOptions
	// Working, when set, says the task is a working file's comparison, whose sides the editing keys
	// may change (see MainContext.ShowsWorkingFileComparison).
	Working bool
	// Tabs, when set, are the comparisons that the main view's tabs name, and TabIndex is the
	// one the diff shows. Only a working file has them.
	Tabs       []string
	TabIndex   int
	HeaderPath string
	// Edits, when a side is set, is that side's edited text, which the render draws in place of
	// reading the side (see fork_working_file_edit.go). Only a working file has them.
	Edits [2]*filediff.Document
	// Prepare resolves revisions on the render goroutine before reading.
	Prepare func(*FileDiffTask) error
	// Loaded, when set, is called on the render's goroutine with the sides it read, so that the
	// view can keep the documents its rows were drawn from. It must not touch the UI's state.
	Loaded func(FileDiffLoad)
	// ReviewPaint runs on the UI thread with the exact reading whose review
	// is being installed. A failed read has no documents.
	ReviewPaint func(*FileDiffLoad)
}

// FileDiffLoad is what a render read of the two sides of a FileDiffTask: each side's document,
// its stat, and its text as it is on disk, which the save of the working file compares with.
type FileDiffLoad struct {
	// Fallback says that the render drew git's diff, so the sides were not read.
	Fallback bool
	Old, New FileLoad
	// Differ matched the sides' lines. The render is done with it when the rows are painted.
	Differ *filediff.Differ
}

// FileLoad is one side of a FileDiffLoad.
type FileLoad struct {
	Doc  filediff.Document
	Stat FileStat
	Text string
}

func (t *FileDiffTask) IsUpdateTask() {}

// FileSource says where a FileRevision's file is kept.
type FileSource int

const (
	// FileInCommit is the file as the commit Rev has it.
	FileInCommit FileSource = iota
	// FileInHead is the file as HEAD has it, which is absent when HEAD has no commit yet.
	FileInHead
	// FileInIndex is the file's entry in the index.
	FileInIndex
	// FileInWorkingTree is the file on disk.
	FileInWorkingTree
	// FileAbsent is no file at all, such as the committed side of a repository without commits.
	FileAbsent
	// FileOnDisk is a file at an absolute path, in no particular repository. A symlink is followed,
	// unless the FileRevision has a Root.
	FileOnDisk
	// FileUntitled is typed text with no file yet: it starts empty, and the task's Edits hold what
	// was typed.
	FileUntitled
)

// OutsideRepository reports whether the side is one of a comparison that needs no repository.
func (s FileSource) OutsideRepository() bool {
	return s == FileOnDisk || s == FileUntitled
}

// FileRevision names one side of a FileDiffTask: a file of a commit, the index, or the working
// tree, a file on disk, or typed text. Rev is the commit, for FileInCommit only.
type FileRevision struct {
	Source FileSource
	Rev    string
	Path   string
	// Root, when set on a FileOnDisk side, is the compared directory that Path is an entry of
	// (n d): no link below it is followed.
	Root string
}

// Key returns a string that tells the sides of a diff apart, for FileDiffTask.Key.
func (r FileRevision) Key() string {
	return fmt.Sprintf("%d\x00%s\x00%s", r.Source, r.Rev, r.Path)
}

// FileStat says what a side holds, without its content: whether there is a file at the path,
// and if so its mode and size, and the object name of a file that git stores.
type FileStat struct {
	// Exists is false when the side has no file at its path.
	Exists bool
	// Mode is git's mode of the file, such as 100644, 100755, 120000 or 160000; "" when there is
	// no file.
	Mode string
	// Size is the file's size in bytes.
	Size int64
	// Object is the object name of the file's blob, for a side that git stores.
	Object string
}

// IsRegularFile reports whether the stat is a file that the built-in view can show as text: a
// regular file, or no file at all.
func (s FileStat) IsRegularFile() bool {
	return !s.Exists || s.Mode == "100644" || s.Mode == "100755"
}

// FileReader reads the sides of a FileDiffTask. Its methods are called on the render's own
// goroutine, so they may run git or read the disk.
type FileReader interface {
	// Stat says what the side holds, without reading its content.
	Stat(side FileRevision) (FileStat, error)
	// Read returns the content of a side that Stat found to be a regular file, in working-tree
	// form for a file that git stores.
	Read(side FileRevision, stat FileStat) (string, error)
	// HasFilter reports whether git applies a filter to any of the paths.
	HasFilter(paths []string) (bool, error)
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
	// Subtitle is the view's subtitle as the user has set it, which a note about the diff keeps.
	Subtitle string
	// HiddenStagedNote is the subtitle's note when Staged has changes that the comparison hides.
	HiddenStagedNote string
	// NoChangesNote is the one line shown when the two sides are the same.
	NoChangesNote string
	// Layout is how the rows are laid out: side by side, inline, or chosen by the pane's width.
	Layout config.DiffLayout
	// TabWidth is the width a tab stops at, as the view counts it, and WrapLines says whether a
	// line too long for its column wraps (as the view wraps) or is cut with an ellipsis.
	TabWidth  int
	WrapLines bool
	// ActiveSide, when set, is the side that the editing keys act on, whose line numbers are drawn
	// in the text colour in a side-by-side layout. Only a working file's Staged and Working
	// comparison has one.
	ActiveSide *filediff.Side
}

// ShowsCommitFileDiff reports whether the render of task is a file's diff in the built-in view that
// is not a working file's comparison, which is how a commit's or stash entry's changed file is shown.
func ShowsCommitFileDiff(task UpdateTask) bool {
	fileDiff, ok := task.(*FileDiffTask)
	return ok && !fileDiff.Working
}

// ShowsPlaceableRows reports whether the render of task fills a main pane with rows that state
// which line of which file each row shows. The built-in view's rows do so whatever renderer
// would show them otherwise, so the line actions work on them (see DiffRowsCanBePlaced).
func ShowsPlaceableRows(task UpdateTask) bool {
	switch task.(type) {
	case *FileDiffTask, *CommitViewTask:
		return true
	}
	return false
}

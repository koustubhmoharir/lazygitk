package types

import "github.com/jesseduffield/lazygit/pkg/commands/git_commands"

// Fork: CommitViewTask shows a commit, or a range of commits, as a page of its own in the built-in
// view (see gui/fork_commit_view_task.go): the header, the list of the changed files, and then each
// file's diff. All of it is read on the render's own goroutine, and a file's diff only once the view
// reads that far. A folder of the working tree has a page of the same kind (see CommitViewFolder).
type CommitViewTask struct {
	// Key says what the page is of, as FileDiffTask.Key does.
	Key string
	// Identity is what the page is of, without its options: a page is shown again at the same place
	// when only its identity is the same.
	Identity string
	// Commit is the commit the page is of, or "" for a range, which RangeTitle names and which
	// compares From with To.
	Commit     string
	From, To   string
	RangeTitle string
	// Paths limit the files, as a log filter does; empty for all of them.
	Paths []string
	// Folder, when set, makes the page one of a folder of the working tree, which Commit and the
	// others do not name.
	Folder *CommitViewFolder
	// Stash makes the page one of a stash entry, which To names. Its files are the stash's (see
	// CommitViewSource.StashChangedFiles).
	Stash bool
	// InCommitFiles says the page is a folder of the Commit files panel's files, whose Enter and
	// Escape go to that panel, as a folder of Files goes to Files.
	InCommitFiles bool
	// Text, when set, is the text of the text filter: the page shows its occurrences, in the changed
	// lines of the files that Git names for it (see CommitViewSource.FilesWithTextChange).
	Text    string
	Source  CommitViewSource
	Options FileDiffOptions
}

func (t *CommitViewTask) IsUpdateTask() {}

// CommitViewFolder is what a folder's page is of: the folder's path, and the files that it lists
// under it, as the Files panel shows them.
type CommitViewFolder struct {
	// Heading is the folder's path, drawn in bold above the list.
	Heading string
	// TabIndex is the comparison that the page shows, among CommitViewFiles.Tabs.
	TabIndex int
	// List returns the files of the page, on the render's goroutine. It is called once per render.
	List func() (CommitViewFiles, error)
}

// CommitViewFiles is what a CommitViewFolder lists.
type CommitViewFiles struct {
	// Changed are the files to list, in order. A file that has no change in the comparison is not
	// among them.
	Changed []git_commands.ChangedFile
	// Sides are the two sides that each file's diff compares, by path, as the view of one file names
	// them.
	Sides map[string][2]FileRevision
	// Notes are the lines that stand for the diff of a file, by path, where the file has no diff of
	// its own to show, such as a conflicted file.
	Notes map[string]string
	// Reader reads the sides of the files.
	Reader FileReader
	// NoChanges is what the page says instead of the list when no file is listed.
	NoChanges string
	// Tabs name the comparisons of the page.
	Tabs []string
}

// CommitViewSource is what a CommitViewTask asks git about. Its methods are called on the render's
// own goroutine (see git_commands.CommitCommands, which implements them).
type CommitViewSource interface {
	CommitHeader(rev string) (git_commands.CommitHeader, error)
	ChangedFilesBetween(from string, to string, paths []string) ([]git_commands.ChangedFile, error)
	StashChangedFiles(stash string) ([]git_commands.ChangedFile, error)
	FileAttributes(paths []string) (filtered map[string]bool, generated map[string]bool, err error)
	ObjectSizes(objects []string) (map[string]int64, error)
	ObjectContents(objects []string) (map[string]string, error)
	// FilesWithTextChange returns the paths of the files whose number of occurrences of the text
	// changes from one revision to the other.
	FilesWithTextChange(from string, to string, text string, paths []string) ([]string, error)
}

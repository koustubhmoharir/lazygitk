package types

import "github.com/jesseduffield/lazygit/pkg/commands/git_commands"

// Fork: CommitViewTask shows a commit, or a range of commits, as a page of its own in the built-in
// view (see gui/fork_commit_view_task.go): the header, the list of the changed files, and then each
// file's diff. All of it is read on the render's own goroutine, and a file's diff only once the view
// reads that far.
type CommitViewTask struct {
	// Key says what the page is of, as FileDiffTask.Key does.
	Key string
	// Commit is the commit the page is of, or "" for a range, which RangeTitle names and which
	// compares From with To.
	Commit     string
	From, To   string
	RangeTitle string
	// Paths limit the files, as a log filter does; empty for all of them.
	Paths   []string
	Source  CommitViewSource
	Options FileDiffOptions
}

func (t *CommitViewTask) IsUpdateTask() {}

// CommitViewSource is what a CommitViewTask asks git about. Its methods are called on the render's
// own goroutine (see git_commands.CommitCommands, which implements them).
type CommitViewSource interface {
	CommitHeader(rev string) (git_commands.CommitHeader, error)
	ChangedFilesBetween(from string, to string, paths []string) ([]git_commands.ChangedFile, error)
	FileAttributes(paths []string) (filtered map[string]bool, generated map[string]bool, err error)
	ObjectSizes(objects []string) (map[string]int64, error)
	ObjectContents(objects []string) (map[string]string, error)
}

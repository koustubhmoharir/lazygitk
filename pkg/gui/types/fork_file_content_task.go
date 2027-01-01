package types

import (
	"io"
	"os/exec"
)

// Fork: FileContentTask shows a command's output as the content of a file: a binary file
// shows a note instead of its bytes, and text is highlighted by the built-in highlighter
// (see fork_file_content.go). A file on disk is read by Open instead of a command.
type FileContentTask struct {
	Cmd *exec.Cmd
	// Open opens the content of a file, when there is no command: a file on disk is read in Go.
	Open func() (io.ReadCloser, error)
	// Path is the file's path, which the highlighter reads the language from.
	Path string
}

func (t *FileContentTask) IsUpdateTask() {}

func NewFileContentTask(cmd *exec.Cmd, path string) *FileContentTask {
	return &FileContentTask{Cmd: cmd, Path: path}
}

// NewDiskFileContentTask shows the content that open returns, for the file at path.
func NewDiskFileContentTask(open func() (io.ReadCloser, error), path string) *FileContentTask {
	return &FileContentTask{Open: open, Path: path}
}

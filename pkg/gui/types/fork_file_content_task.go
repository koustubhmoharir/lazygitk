package types

import (
	"os/exec"
)

// Fork: FileContentTask shows a command's output as the content of a file: a binary file
// shows a note instead of its bytes, and text is highlighted by the built-in highlighter
// (see fork_file_content.go).
type FileContentTask struct {
	Cmd *exec.Cmd
	// Path is the file's path, which the highlighter reads the language from.
	Path string
}

func (t *FileContentTask) IsUpdateTask() {}

func NewFileContentTask(cmd *exec.Cmd, path string) *FileContentTask {
	return &FileContentTask{Cmd: cmd, Path: path}
}

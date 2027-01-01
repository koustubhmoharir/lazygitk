package gui

import (
	"bytes"
	"io"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/tasks"
)

// Fork: renders a types.FileContentTask. It runs like a plain command render, except that
// the first bytes of the output are read before anything is shown, to tell whether the
// file is binary the way git does: a NUL byte among the first binaryDetectionSize bytes.
// A binary file's command is stopped at once, so a large file is never read through; a
// text file's output is highlighted (see fork_file_highlight.go).
//
// The reading happens in the render's start function, which the task runs on its own
// goroutine, not on the UI thread.

// binaryDetectionSize is how much of a file is read to tell whether it is binary.
const binaryDetectionSize = utils.BinaryDetectionSize

func (gui *Gui) newFileContentTask(view *gocui.View, task *types.FileContentTask) error {
	// The terminal's appearance is read here, on the UI thread, as the task is made.
	appearance := gui.fileHighlightAppearance()
	if task.Open != nil {
		return gui.newDiskFileContentTask(view, task, appearance)
	}
	// The key of the render is the one that newCmdTaskWithRender gives it.
	key := strings.Join(task.Cmd.Args, " ")
	run := func(spec renderSpec) (startRender, onCloseRender) {
		return gui.fileContentRender(spec, key, task, appearance)
	}
	return gui.newCmdTaskWithRenderKeyed(view, task.Cmd, nil, key, run)
}

// fileContentRender runs the command as a plain render does, and decides between streaming
// its output and showing the binary note once it has the first bytes. A text file is
// highlighted, and a file of a language the highlighter doesn't know is shown as plain text
// with its line numbers.
func (gui *Gui) fileContentRender(spec renderSpec, key string, task *types.FileContentTask, appearance fileHighlightAppearance) (startRender, onCloseRender) {
	plainStart, plainClose := gui.plainRender(spec)
	start := func() (tasks.Cmd, io.Reader) {
		cmd, output := plainStart()
		cmd, output, isText := sniffFileContent(cmd, output, plainClose, gui.c.Tr.BinaryFileNote)
		if !isText {
			return cmd, output
		}
		return gui.highlightFileStream(spec, key, cmd, task.Path, output, appearance)
	}
	return start, plainClose
}

// newDiskFileContentTask shows a file's content that task.Open reads, in Go rather than by a command.
// It goes through the same sniffing and highlighting as a command's output.
func (gui *Gui) newDiskFileContentTask(view *gocui.View, task *types.FileContentTask, appearance fileHighlightAppearance) error {
	key := "file:" + task.Path
	run := func(spec renderSpec) (startRender, onCloseRender) {
		return gui.diskFileContentRender(spec, key, task, appearance)
	}
	return gui.newRenderTaskKeyed(view, nil, nil, key, run)
}

// diskFileContentRender is fileContentRender for content that is read by task.Open.
func (gui *Gui) diskFileContentRender(spec renderSpec, key string, task *types.FileContentTask, appearance fileHighlightAppearance) (startRender, onCloseRender) {
	var r io.ReadCloser
	closeOutput := func() {
		if r != nil {
			_ = r.Close()
			r = nil
		}
	}
	start := func() (tasks.Cmd, io.Reader) {
		// The view wraps to this width; see plainRender.
		spec.view.SetContentWidth(spec.width)
		opened, err := task.Open()
		if err != nil {
			gui.c.Log.Error(err)
			return diskReadCmd{}, strings.NewReader(err.Error() + "\n")
		}
		r = opened
		cmd, output, isText := sniffFileContent(diskReadCmd{closer: opened}, opened, closeOutput, gui.c.Tr.BinaryFileNote)
		if !isText {
			return cmd, output
		}
		return gui.highlightFileStream(spec, key, cmd, task.Path, output, appearance)
	}
	return start, closeOutput
}

// diskReadCmd is the task's handle on a file that is read in Go: stopping it closes the file.
type diskReadCmd struct {
	closer io.Closer
}

func (c diskReadCmd) Wait() error    { return nil }
func (c diskReadCmd) String() string { return "read file" }
func (c diskReadCmd) Terminate() error {
	if c.closer == nil {
		return nil
	}
	return c.closer.Close()
}

// highlightFileStream returns the built-in highlighter's output for a text file whose output is output. The file
// is read whole, for its line numbers and its colours. One that can't be is shown as plain text.
func (gui *Gui) highlightFileStream(spec renderSpec, key string, cmd tasks.Cmd, path string, output io.Reader, appearance fileHighlightAppearance) (tasks.Cmd, io.Reader) {
	data, err := io.ReadAll(output)
	if err != nil {
		// A read error is left to repeat in the stream, as it is for plain text.
		return cmd, io.MultiReader(bytes.NewReader(data), output)
	}
	rows, language := newFileContentRowsWithLanguage(path, data, appearance, gui.syntaxWork(spec))
	err = gui.g.OnUIThreadAndWaitBackground(func() {
		if !spec.superseded() {
			gui.showFreshLines(spec.view, key, rows.fresh)
			if pane := gui.mainContextForView(spec.view); pane != nil {
				pane.SetFileContent(&context.FileContent{Path: path, Language: language})
			}
		}
	})
	if err != nil {
		gui.c.Log.Error(err)
	}
	return cmd, rows.reader()
}

// setSubtitleIfCurrent sets the view's subtitle to text. The subtitle is set on the UI thread,
// and only if no newer render has been asked for since this one, which would set the subtitle
// for its own content.
func (gui *Gui) setSubtitleIfCurrent(spec renderSpec, text string) {
	err := gui.g.OnUIThreadAndWaitBackground(func() {
		if spec.superseded() {
			return
		}
		spec.view.Subtitle = text
	})
	if err != nil {
		gui.c.Log.Error(err)
	}
}

// sniffFileContent reads at most binaryDetectionSize bytes of output. For text it returns
// the command with output that yields those bytes and then the rest, and true. For binary
// it stops the command, closes the output (closeOutput), reaps the command, and returns a
// reader of note, and false.
func sniffFileContent(cmd tasks.Cmd, output io.Reader, closeOutput func(), note string) (tasks.Cmd, io.Reader, bool) {
	head := make([]byte, binaryDetectionSize)
	// A short read is the end of the output. A read error is not handled here: the stream
	// repeats it when the view reads on, where it is reported as any command's error is.
	n, _ := io.ReadFull(output, head)
	head = head[:n]

	if bytes.IndexByte(head, 0) < 0 {
		return cmd, io.MultiReader(bytes.NewReader(head), output), true
	}

	_ = cmd.Terminate()
	closeOutput()
	_ = cmd.Wait()
	return reapedCmd{cmd: cmd}, strings.NewReader(note), false
}

// reapedCmd is a command that has been stopped and reaped already, so that the task has
// nothing left to wait for or to terminate.
type reapedCmd struct {
	cmd tasks.Cmd
}

func (c reapedCmd) Wait() error      { return nil }
func (c reapedCmd) Terminate() error { return nil }
func (c reapedCmd) String() string   { return c.cmd.String() }

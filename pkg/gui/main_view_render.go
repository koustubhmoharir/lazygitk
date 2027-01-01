package gui

import (
	"fmt"
	"io"
	"os/exec"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/tasks"
)

// renderSpec describes a render of a command's output into a view: what a way
// of running the command (see runRender) needs to know about it.
type renderSpec struct {
	view *gocui.View
	cmd  *exec.Cmd
	// Fork: reports whether a newer render has been asked for since this one. Only set for
	// a render made by newCmdTaskWithRender; see setSubtitleIfCurrent.
	isSuperseded func() bool
	// The width the view counts its own wrapping against, which the render lays
	// out to as well. Read after the layout pass, which settles it.
	width int
}

// renderWidth is the width a render into view is laid out to: the view's own, less the
// columns the custom patch's marks take from it where they are drawn over the render
// (see DiffLineHelper.ShowsInclusionGutter).
func (gui *Gui) renderWidth(view *gocui.View) int {
	// Fork: the width is read by the diff line helper, which the side-by-side layout's clicks share.
	return gui.helpers.DiffLine.RenderWidth(view)
}

// The start and onClose functions a render hands to its task: how to get the
// command running and the output reader for it, and how to tear it down again
// once the task is stopped.
type (
	startRender   func() (tasks.Cmd, io.Reader)
	onCloseRender func()
)

// runRender is a way of running a render's command and getting at its output. It
// returns the functions the task drives the command by.
type runRender func(spec renderSpec) (startRender, onCloseRender)

// newTaskForRender creates the task that reads the render's output into its
// view, running the command the given way. The task takes the place that the
// reservation holds among the view's tasks. key names what is rendered, so that
// a re-render of the same content can be told from a render of other content.
func (gui *Gui) newTaskForRender(reservation tasks.TaskReservation, spec renderSpec, prefix types.Prefix, key string, run runRender) error {
	setColumnsEnvVar(spec.cmd, spec.width)

	start, onClose := run(spec)

	// The prefix is laid out here, on the UI thread, now that the width is
	// known; its text is produced on the task's goroutine.
	var producePrefix func() string
	if prefix != nil {
		producePrefix = prefix(spec.width)
	}

	manager := gui.getManager(spec.view)
	linesToRead := gui.linesToReadFromCmdTask(spec.view)
	return manager.NewReservedTask(reservation, manager.NewCmdTask(start, producePrefix, linesToRead, onClose), key)
}

// setColumnsEnvVar tells a command how wide the view its output goes into is.
// git reads COLUMNS in preference to the size of the terminal it is talking to,
// and lays the diffstat graph out to it. A command told nothing renders for 80
// columns.
func setColumnsEnvVar(cmd *exec.Cmd, width int) {
	// Fork: a render without a command has no environment to set.
	if cmd == nil {
		return
	}
	cmd.Env = append(cmd.Env, fmt.Sprintf("COLUMNS=%d", width))
}

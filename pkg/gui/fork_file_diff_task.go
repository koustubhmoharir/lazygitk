package gui

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/tasks"
)

// Fork: renders a types.FileDiffTask, the built-in view of one file's inline diff (see
// fork_file_diff_render.go). The render's start function reads both versions of the file, on
// the task's goroutine and not on the UI thread, and draws the rows from them. A file the rows
// can't show is run as git's own diff instead, through the plain render of the task's command,
// which streams it as any diff is shown.

func (gui *Gui) newFileDiffTask(view *gocui.View, task *types.FileDiffTask) error {
	// The terminal's appearance is read here, on the UI thread, as the task is made.
	appearance := fileHighlightAppearance{
		lightBackground: gui.terminalHasLightBackground(),
		trueColor:       gui.g.TrueColor(),
	}
	comparison := task.Old.Key() + "\x00" + task.New.Key()
	offset := 0
	if pane := gui.mainContextForView(view); pane != nil && pane.Review != nil && pane.Review.Path == task.Path && pane.Review.Comparison == comparison {
		offset = pane.Review.Scroll
	}
	run := func(spec renderSpec) (startRender, onCloseRender) {
		return gui.fileDiffRender(spec, task, appearance, offset, comparison)
	}
	return gui.newCmdTaskWithRenderKeyed(view, task.Fallback, nil, task.Key, run)
}

// fileDiffRender returns the start and close functions of a render of the task. The start
// function reads the sides; it returns the rows as text, or runs the fallback command when the
// view can't show the file, and shows a git failure as the text of the error.
func (gui *Gui) fileDiffRender(spec renderSpec, task *types.FileDiffTask, appearance fileHighlightAppearance, offset int, comparison string) (startRender, onCloseRender) {
	fallbackStart, fallbackClose := gui.plainRender(spec)
	start := func() (tasks.Cmd, io.Reader) {
		// The view wraps to this width, as a plain render does (see plainRender).
		spec.view.SetContentWidth(spec.width)
		var review *diffReview
		var reading *types.FileDiffLoad
		defer func() {
			if spec.view != gui.Views.Main {
				return
			}
			err := gui.g.OnUIThreadAndWaitBackground(func() {
				if spec.isSuperseded == nil || !spec.isSuperseded() {
					if review != nil {
						review.Comparison = comparison
					}
					gui.getManager(spec.view).AddPaintHookForNextTask(task.Key, func() {
						if task.ReviewPaint != nil {
							task.ReviewPaint(reading)
						}
						gui.installReview(spec.view, review)
					}, func() {})
				}
			})
			if err != nil {
				gui.c.Log.Error(err)
			}
		}()

		if task.Prepare != nil {
			if err := task.Prepare(task); err != nil {
				return reapedCmd{cmd: tasks.ExecCmd{Cmd: spec.cmd}}, strings.NewReader(err.Error() + "\n")
			}
		}
		sides, err := loadFileDiffSides(task)
		if err != nil {
			return reapedCmd{cmd: tasks.ExecCmd{Cmd: spec.cmd}}, strings.NewReader(err.Error() + "\n")
		}
		// The callback hands what was read to the UI thread before anything is drawn, so that
		// the view keeps the documents its rows come from (see fork_working_file_edit.go).
		if task.ReviewPaint != nil {
			load := sides.load()
			reading = &load
		}
		if task.Loaded != nil {
			task.Loaded(sides.load())
		}
		if sides.fallback {
			if sides.reason == fallbackTooLarge {
				gui.setSubtitleIfCurrent(spec, task.Options.LargeSubtitle)
			}
			// git's diff of two equal files that it shows no rows of is empty, so the view says it.
			if task.Old.Source == types.FileOnDisk && sameFileContent(task.Old.Path, task.New.Path) {
				return reapedCmd{cmd: tasks.ExecCmd{Cmd: spec.cmd}}, strings.NewReader(task.Options.NoChangesNote)
			}
			return fallbackStart()
		}
		if sides.hiddenStaged {
			gui.setSubtitleIfCurrent(spec, joinSubtitles(task.Options.Subtitle, task.Options.HiddenStagedNote))
		}

		// Identical sides would be drawn as one row of folded lines, which says nothing changed in
		// a less useful way than the note does, so the note is shown instead when there is one.
		text := task.Options.NoChangesNote
		if sides.old != sides.new || text == "" {
			text, review = renderReview(task.Path, sides.old, sides.new, task.Options, appearance, spec.width, offset)
		}
		return reapedCmd{cmd: tasks.ExecCmd{Cmd: spec.cmd}}, strings.NewReader(text)
	}
	return start, fallbackClose
}

// joinSubtitles returns the subtitle that says both of the notes, which are either of them when
// the other is empty.
func joinSubtitles(base string, note string) string {
	if base == "" {
		return note
	}
	return base + ", " + note
}

// sameFileContent reports whether two files hold the same bytes, reading both a block at a time.
// A file that can't be read is not the same as another.
func sameFileContent(a string, b string) bool {
	var files [2]*os.File
	var sizes [2]int64
	for i, path := range []string{a, b} {
		file, err := os.Open(path)
		if err != nil {
			return false
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil {
			return false
		}
		files[i], sizes[i] = file, info.Size()
	}
	if sizes[0] != sizes[1] {
		return false
	}
	var blocks [2][64 * 1024]byte
	for {
		n, errA := io.ReadFull(files[0], blocks[0][:])
		m, errB := io.ReadFull(files[1], blocks[1][:])
		if !bytes.Equal(blocks[0][:n], blocks[1][:m]) {
			return false
		}
		if errA != nil || errB != nil {
			ended := func(err error) bool { return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) }
			return ended(errA) && ended(errB)
		}
	}
}

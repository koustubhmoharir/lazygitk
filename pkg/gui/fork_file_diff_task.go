package gui

import (
	"context"
	"io"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/dirdiff"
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
	appearance := gui.fileHighlightAppearance()
	comparison := task.Old.Key() + "\x00" + task.New.Key()
	offset := 0
	// Fork: a file shown for the first time with a text filter lands on its first occurrence (see
	// landOnOccurrence). A refresh of the same file keeps its place.
	if pane := gui.mainContextForView(view); pane != nil {
		shown := pane.Review != nil && pane.Review.Path == task.Path && pane.Review.Comparison == comparison
		if shown {
			offset = pane.Review.Scroll
		}
		pane.PlanLanding(task.Path+"\x00"+comparison, task.Text != "", shown)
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
		var rows *lazyRows
		var reading *types.FileDiffLoad
		defer func() {
			if spec.view != gui.Views.Main && rows == nil {
				return
			}
			err := gui.g.OnUIThreadAndWaitBackground(func() {
				if !spec.superseded() {
					if rows != nil {
						gui.showFreshLines(spec.view, task.Key, rows.fresh)
					}
					if spec.view != gui.Views.Main {
						return
					}
					if review != nil {
						review.Comparison = comparison
					}
					gui.getManager(spec.view).AddPaintHookForNextTask(task.Key, func() {
						if task.ReviewPaint != nil {
							task.ReviewPaint(reading)
						}
						gui.installReview(spec.view, review)
						if pane := gui.mainContextForView(spec.view); pane != nil {
							gui.landOnOccurrence(spec.view, pane, task.Path+"\x00"+comparison)
						}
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
			// git's diff of two equal files that it shows no rows of is empty, so the view says it.
			if task.Old.Source == types.FileOnDisk && sides.reason != fallbackNotRegular && sameFileContent(task.Old.Path, task.New.Path) {
				return reapedCmd{cmd: tasks.ExecCmd{Cmd: spec.cmd}}, strings.NewReader(task.Options.NoChangesNote)
			}
			return fallbackStart()
		}
		if sides.hiddenStaged {
			gui.setSubtitleIfCurrent(spec, joinSubtitles(task.Options.Subtitle, task.Options.HiddenStagedNote))
		}

		// Identical sides would be drawn as one row of folded lines, which says nothing changed in
		// a less useful way than the note does, so the note is shown instead when there is one.
		note := task.Options.NoChangesNote
		if sides.old == sides.new && note != "" {
			return reapedCmd{cmd: tasks.ExecCmd{Cmd: spec.cmd}}, strings.NewReader(note)
		}
		rows, review = renderReview(task.Path, sides.pair, task.Options, appearance, spec.width, offset, gui.syntaxWork(spec))
		// Fork: the occurrences of the text filter are those of the rows (see occurrenceStops).
		review.occurrenceText = task.Text
		review.stops = review.occurrenceStops(task.Text)
		return reapedCmd{cmd: tasks.ExecCmd{Cmd: spec.cmd}}, rows.reader()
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

// sameFileContent reports whether two files hold the same bytes. A file that can't be read is
// not the same as another.
func sameFileContent(a string, b string) bool {
	same, err := dirdiff.SameContent(context.Background(), a, b)
	return same && err == nil
}

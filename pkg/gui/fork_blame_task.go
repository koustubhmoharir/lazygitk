package gui

import (
	"errors"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/tasks"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: renders a types.BlameTask, the blame of a file in the blame view. The blame is read on the
// render's goroutine and drawn there too, and the view is set on the UI thread, only if no newer
// render has been asked for meanwhile, so that a superseded blame never paints. Git's error is
// shown as the text, in place of the blame. The drawing is the one in fork_blame_render.go.
func (gui *Gui) newBlameTask(view *gocui.View, task *types.BlameTask) error {
	manager := gui.getManager(view)
	// The view is set to a new blame, so whatever it was going to be put back to is dropped.
	manager.DropRestoreForNextTask()
	// The view shows what is loading, in place of the blame it held, when the task says so.
	if task.Loading != "" {
		gui.installBlameReview(view, nil)
		view.Subtitle = ""
		gui.c.SetViewContent(view, task.Loading)
	}

	// A resize must not supersede an in-flight Git read with an older cached
	// result. Once painted, the next layout compares the actual render width.
	gui.PrevLayout.BlameWidth = -1
	width := view.InnerWidth()
	appearance := fileHighlightAppearance{
		lightBackground: gui.terminalHasLightBackground(),
		trueColor:       gui.g.TrueColor(),
	}
	formats := blameFormats{
		tabWidth:        gui.UserConfig().Gui.TabWidth,
		hashLength:      utils.COMMIT_HASH_SHORT_SIZE,
		timeFormat:      gui.UserConfig().Gui.TimeFormat,
		shortTimeFormat: gui.UserConfig().Gui.ShortTimeFormat,
	}

	f := func(opts tasks.TaskOpts) error {
		result, err := task.Load()
		text, review := gui.drawBlame(task, result, err, width, appearance, formats)
		return gui.g.OnUIThreadAndWaitBackground(func() {
			// A newer refresh can arrive while this paint waits in the UI queue.
			select {
			case <-opts.Stop:
				return
			default:
			}
			// The position is read before the text replaces the view's, which resets it.
			previous := types.BlamePosition{Cursor: view.SelectedLineIdx(), Origin: view.OriginY()}
			gui.c.SetViewContent(view, text)
			gui.PrevLayout.BlameWidth = width
			task.Shown(result, err, previous)
			gui.installBlameReview(view, review)
			gui.reApplySearch(view)
		})
	}

	return manager.NewTask(f, task.Key)
}

// drawBlame returns the text of a blame: the blame drawn, or git's error in its place.
func (gui *Gui) drawBlame(task *types.BlameTask, result git_commands.BlameResult, err error, width int, appearance fileHighlightAppearance, formats blameFormats) (string, *blameReview) {
	if errors.Is(err, types.ErrBlameBinary) {
		return task.Binary, nil
	}
	if err != nil {
		return err.Error(), nil
	}
	return renderBlame(result, task.Path, width, appearance, formats, time.Now(), task.NotCommitted)
}

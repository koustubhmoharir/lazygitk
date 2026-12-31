package gui

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// Fork: while a comparison of files is open (see context/fork_file_comparison.go), a binding of a
// pane or a global one is registered only when its command is listed here. So a new command is off
// in a comparison until it is added: most act on the repository or go to a side panel. The gate is
// applied where the bindings are made, so the keys, the palette and the hints agree. The list of
// a directory comparison keeps all of its own bindings, which are made for it.
var fileComparisonCommands = lo.Keyify([]string{
	// In the command log only (see QuitActions.Escape).
	"app.cancel",
	"app.command-palette", "app.context-menu", "app.quit", "app.quit-without-cd", "app.suspend",
	// Reads the two files again (see GlobalController.refresh).
	"app.refresh",
	"ui.screen.next-mode", "ui.screen.previous-mode",
	"command-log.options-menu", "navigation.focus-command-log",
	"navigation.command-log.scroll-up", "navigation.command-log.scroll-down",
	"navigation.command-log.page-up", "navigation.command-log.page-down",
	"navigation.command-log.first", "navigation.command-log.last",
	"navigation.main.scroll-up", "navigation.main.scroll-down",
	"navigation.page.previous", "navigation.page.next",
	"navigation.scroll.left", "navigation.scroll.right",
	"navigation.diff.escape", "navigation.diff.previous-line", "navigation.diff.next-line",
	"navigation.diff.first", "navigation.diff.last",
	"navigation.diff.previous-hunk", "navigation.diff.next-hunk",
	"navigation.diff.previous-file", "navigation.diff.next-file",
	"search.open",
	"selection.diff.toggle-hunk", "selection.diff.toggle-range",
	"selection.diff.extend-up", "selection.diff.extend-down",
	"clipboard.copy-diff-selection",
	"diff.toggle-text", "diff.toggle-whitespace", "diff.toggle-whole-file", "diff.cycle-layout",
	"diff.syntax-language",
	"diff.context.increase", "diff.context.decrease",
	"diff.working-file.edit", "diff.working-file.undo", "diff.working-file.redo",
	"diff.working-file.save", "diff.working-file.switch-side", "diff.working-file.take",
	"diff.editor.back", "diff.editor.save", "diff.editor.switch-side",
})

// gateForFileComparison returns the bindings that a comparison of files registers. The popups'
// bindings and the comparison's list's are theirs alone, and are all kept.
func gateForFileComparison(bindings []*types.Binding) []*types.Binding {
	return lo.Filter(bindings, func(binding *types.Binding, _ int) bool {
		switch binding.ViewName {
		case "menu", "confirmation", "prompt", "suggestions", "search", "dirDiff":
			return true
		}
		_, allowed := fileComparisonCommands[binding.GetCommandID()]
		return allowed
	})
}

func (gui *Gui) comparingFiles() bool {
	return gui.State.Contexts.Status.Comparing()
}

// showsFileComparison reports whether a render of the main panes is the comparison's own. Any
// other, such as one that a background refresh asks for, is dropped while a comparison is open.
func showsFileComparison(opts types.RefreshMainOpts) bool {
	if opts.OfComparison {
		return true
	}
	if opts.Main == nil {
		return false
	}
	task, ok := opts.Main.Task.(*types.FileDiffTask)
	return ok && task.Old.Source.OutsideRepository()
}

// stopDirComparisonListing ends a listing of compared directories before the program does.
func (gui *Gui) stopDirComparisonListing() {
	if gui.State == nil {
		return
	}
	list := gui.State.Contexts.DirDiff
	list.CancelListing()
	list.Listings.Wait()
}

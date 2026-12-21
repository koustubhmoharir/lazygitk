package gui

import (
	"github.com/jesseduffield/lazygit/pkg/gui/blame"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Use the cached blame to decide availability. Asking for a disabled reason
// at a history boundary can require a Git command.
func (self *OptionsMapMgr) blameHints(current types.Context) bool {
	pane := self.c.Contexts().Blame
	if current != pane {
		return false
	}
	hints := []string{}
	add := func(id, label string) {
		key := self.c.CommandKeyLabel(id, pane.GetViewName())
		switch key {
		case "":
			return
		case "<shift+enter>":
			key = "Shift+Enter"
		case "<enter>":
			key = "Enter"
		case "<f5>":
			key = "F5"
		}
		hints = append(hints, key+" "+label)
	}
	if pane.Review != nil && pane.Review.Selected() {
		hints = append(hints, "Ctrl+C Copy", "Esc Clear")
	}
	if result := pane.Result(); result != nil && len(result.Lines) > 0 {
		line := result.Lines[min(max(0, pane.GetView().SelectedLineIdx()), len(result.Lines)-1)]
		if line.CommitHash != "" {
			add("blame.show-message", "Message")
			add("commits.show-selected", "Commits")
			add("navigation.open-diff-files", "Files")
		}
		if _, ok := result.Commits[line.CommitHash].Previous[line.Path]; ok || line.Previous != nil {
			add("blame.open", "Previous")
		}
		if line.CommitHash != "" {
			add("clipboard.copy-commit-hash", "Hash")
		}
		add("clipboard.copy-diff-selection", "Line")
		add("search.open", "Search")
	}
	add("app.command-palette", "Help")
	add("app.refresh", "Reload")
	add("diff.toggle-whitespace", "Whitespace")
	add("blame.toggle-moves", "Moves")
	if frame, ok := pane.Stack().Top(); ok && frame.Version.Kind == blame.KindWorking {
		add("file.edit-line", "External editor")
	}
	self.renderReviewHints("BLAME", hints)
	return true
}

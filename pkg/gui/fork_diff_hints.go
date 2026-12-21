package gui

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// diffHints puts the mode and the way out of a selection first. A short
// terminal drops complete hints from the right. File warnings live separately
// in the subtitle and never have to compete for this space.
func (self *OptionsMapMgr) diffHints(current types.Context) bool {
	pane := self.c.Contexts().Normal
	var mode string
	var hints []string
	session := self.c.Contexts().Files.EditSession()
	switch {
	case current.GetKey() == context.DIFF_EDITOR_CONTEXT_KEY:
		mode = "EDIT"
		hints = []string{"Alt+[ ] Changes", "Alt+B Block", "Alt+X Take", "Ctrl+S Save", "Esc Review"}
		if session != nil && session.CanSwitchSides() {
			hints = append(hints, "F6 Side")
		}
	case current == pane && pane.Review != nil && pane.GetView().Highlight:
		review := pane.Review
		working := pane.ShowsWorkingFileComparison() && session != nil && session.CanEdit()
		if review.Text {
			mode = "TEXT"
			hints = []string{"Space Row", "Ctrl+C Copy", "b Block"}
		} else {
			mode = "ROW"
			hints = []string{"b Block", "Space Text"}
			switch pane.DiffSelectState().Mode {
			case types.DiffSelectModeLine: // Default hints above.
			case types.DiffSelectModeHunk:
				mode = "BLOCK"
				hints = []string{"b Line", "Space Text"}
			case types.DiffSelectModeRange:
				mode = "RANGE"
				hints = []string{"Esc Clear", "b Block", "Space Text"}
			}
			if working {
				hints = append(hints, "x Take")
			}
		}
		// Even an unpaired row or two read-only sides need a visible focus indicator.
		if review.Side == filediff.SideOld {
			mode += " · Left"
		} else {
			mode += " · Right"
		}
		hints = append(hints, "F6 Side")
		if working && session.Editable(review.Side) {
			hints = append(hints, "Enter Edit")
		} else {
			mode += " · Read only"
		}
		bindings, _ := self.c.GetInitialKeybindingsWithCustomCommands()
		for _, b := range bindings {
			if b.ViewName == pane.GetViewName() && b.GetCommandID() == "blame.open" && len(b.KeyLabels()) > 0 && !b.IsDisabled() {
				hints = append(hints, b.KeyLabels()[0]+" Blame")
				break
			}
		}
		hints = append(hints, "[ ] Changes", "\\ Layout", "~ Whole-file", "? Help")
	default:
		return false
	}
	self.renderReviewHints(mode, hints)
	return true
}

func (self *OptionsMapMgr) renderReviewHints(mode string, hints []string) {
	width := self.c.Views().Options.InnerWidth()
	var b strings.Builder
	b.WriteString(style.FgCyan.Sprint(mode))
	width -= utils.StringWidth(mode)
	for _, hint := range hints {
		width -= 2 + utils.StringWidth(hint)
		if width < 0 {
			break
		}
		separator := strings.LastIndexByte(hint, ' ')
		key, label := hint[:separator], hint[separator+1:]
		fmt.Fprintf(&b, "  %s %s", style.FgCyan.Sprint(key), theme.OptionsFgColor.Sprint(label))
	}
	self.renderOptions(b.String())
}

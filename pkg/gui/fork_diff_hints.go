package gui

import (
	"slices"

	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// diffHints puts the mode and the way out of a selection first. A short
// terminal drops complete hints from the right. File warnings live separately
// in the subtitle and never have to compete for this space.
func (self *OptionsMapMgr) diffHints(current types.Context) bool {
	pane := self.c.Contexts().Normal
	var mode string
	var hints []bindingInfo
	session := self.c.Contexts().Files.EditSession()
	switch {
	case current.GetKey() == context.DIFF_EDITOR_CONTEXT_KEY:
		mode = "EDIT"
		hints = []bindingInfo{
			reviewHint("<a-[>", "Previous"),
			reviewHint("<a-]>", "Next"),
			reviewHint("<a-b>", "Block"),
			reviewHint("<a-x>", "Take"),
			reviewHint("<c-s>", "Save"),
			reviewHint("<esc>", "Review"),
		}
		if session != nil && session.CanSwitchSides() {
			hints = append(hints, reviewHint("<f6>", "Side"))
		}
	case current == pane && pane.Review != nil && pane.GetView().Highlight:
		review := pane.Review
		working := pane.ShowsWorkingFileComparison() && session != nil && session.CanEdit()
		if review.Text {
			mode = "TEXT"
			hints = []bindingInfo{reviewHint("<space>", "Row"), reviewHint("<c-c>", "Copy"), reviewHint("b", "Block")}
		} else {
			mode = "ROW"
			hints = []bindingInfo{reviewHint("b", "Block"), reviewHint("<space>", "Text")}
			switch pane.DiffSelectState().Mode {
			case types.DiffSelectModeLine: // Default hints above.
			case types.DiffSelectModeHunk:
				mode = "BLOCK"
				hints = []bindingInfo{reviewHint("b", "Line"), reviewHint("<space>", "Text")}
			case types.DiffSelectModeRange:
				mode = "RANGE"
				hints = []bindingInfo{reviewHint("<esc>", "Clear"), reviewHint("b", "Block"), reviewHint("<space>", "Text")}
			}
			if working {
				hints = append(hints, reviewHint("x", "Take"))
			}
		}
		// Even an unpaired row or two read-only sides need a visible focus indicator.
		if review.Side == filediff.SideOld {
			mode += " · Left"
		} else {
			mode += " · Right"
		}
		hints = append(hints, reviewHint("<f6>", "Side"))
		if working && session.Editable(review.Side) {
			hints = append(hints, reviewHint("<enter>", "Edit"))
		} else {
			mode += " · Read only"
		}
		// A commit's page says what Enter does on the row under the cursor, next to Space so that
		// a narrow bar keeps both.
		if review.Enter != nil {
			space := slices.IndexFunc(hints, func(hint bindingInfo) bool { return hint.key == "<space>" })
			switch review.Enter() {
			case context.CommitViewEnterDiff:
				hints = slices.Insert(hints, space+1, reviewHint("<enter>", self.c.Tr.CommitViewGoToDiffHint))
			case context.CommitViewEnterFile:
				hints = slices.Insert(hints, space+1, reviewHint("<enter>", self.c.Tr.CommitViewOpenFileHint))
			case context.CommitViewEnterNothing:
			}
		}
		bindings, _ := self.c.GetInitialKeybindingsWithCustomCommands()
		for _, b := range bindings {
			if b.ViewName == pane.GetViewName() && b.GetCommandID() == "blame.open" && len(b.KeyLabels()) > 0 && !b.IsDisabled() {
				hints = append(hints, bindingInfo{key: b.KeyLabels()[0], description: "Blame", commandID: b.GetCommandID()})
				break
			}
		}
		hints = append(hints,
			reviewHint("[", "Previous"),
			reviewHint("]", "Next"),
			reviewHint("\\", "Layout"),
			reviewHint("~", "Whole-file"),
			reviewHint("?", "Help"),
		)
	default:
		return false
	}
	self.renderReviewHints(mode, hints)
	return true
}

func reviewHint(key, label string) bindingInfo {
	return bindingInfo{key: key, description: label}
}

package components

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// CherryPickSelection presses the paste key in view, which cherry-picks the commits
// the view's selection covers. The selection must be made first.
func (self *Common) CherryPickSelection(view *ViewDriver) {
	view.Press(self.t.keys.Commits.PasteCommits)
}

// CherryPickSelectionWithDefaultKeys picks the view's selection with the default
// keys, c then p, for tests that load the real defaults with shared.UseDefaultKeymap.
func (self *Common) CherryPickSelectionWithDefaultKeys(view *ViewDriver) {
	view.Press(config.Keybinding{"c"})
	self.t.ExpectPopup().Menu().Title(Equals("c"))
	self.t.Views().Menu().Press(config.Keybinding{"p"})
}

// ConfirmCherryPickList checks the reviewed question, which names the destination branch, and
// the ordered rows. Callers capture the commit OIDs before changing branches.
func (self *Common) ConfirmCherryPickList(destination string, rows ...string) {
	self.confirmCherryPickReview(cherryPickQuestion(len(rows), strings.TrimPrefix(destination, "refs/heads/")), rows)
}

// ConfirmCherryPickListOnDetached is ConfirmCherryPickList for a detached HEAD, which the question
// names by its short ID.
func (self *Common) ConfirmCherryPickListOnDetached(headOID string, rows ...string) {
	self.confirmCherryPickReview(cherryPickQuestion(len(rows), "the detached HEAD at "+utils.ShortHash(headOID)), rows)
}

func (self *Common) confirmCherryPickReview(question string, rows []string) {
	// A single commit has no number.
	if len(rows) == 1 {
		rows = []string{strings.TrimPrefix(rows[0], "1. ")}
	}
	content := question + "\n\n" + strings.Join(rows, "\n")
	self.t.ExpectPopup().Alert().Title(Equals("Cherry-pick")).Content(Contains(content)).Confirm()
}

// cherryPickQuestion is the question of a cherry-pick of count commits onto the destination.
func cherryPickQuestion(count int, destination string) string {
	if count == 1 {
		return "Cherry-pick this commit onto " + destination + "?"
	}
	return fmt.Sprintf("Cherry-pick %d commits onto %s?", count, destination)
}

// CherryPickReviewRow is a numbered row of the review.
func CherryPickReviewRow(index int, oid, subject string) string {
	return fmt.Sprintf("%d. %s %s", index, utils.ShortHash(oid), subject)
}

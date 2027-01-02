package components

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// ReviewFastForwardFetch opens and approves the fetch review.
func (self *TestDriver) ReviewFastForwardFetch(branchName, remote, upstreamName string) {
	self.ExpectPopup().Menu().
		Title(Equals(fmt.Sprintf("Pull %s from where?", branchName))).
		Select(Contains("Fetch and continue")).
		Confirm()
	self.ConfirmFastForwardFetch(branchName, remote, upstreamName)
}

// ConfirmFastForwardFetch covers fixtures with standard remote-tracking refs.
// Custom namespaces must assert their exact chosen storage separately instead
// of relying on this test-only convenience convention.
func (self *TestDriver) ConfirmFastForwardFetch(branchName, remote, upstreamName string) {
	self.ExpectPopup().Confirmation().
		Title(Equals("Fetch the branch?")).
		Content(Contains(upstreamName + " on " + remote).
			Contains(remote + "/" + upstreamName).
			Contains(branchName + " will not change yet.")).
		Confirm()
}

// Return the checked confirmation so callers can assert that nothing moved
// before approval. This also distinguishes native current-worktree integration
// from a ref-only off-branch update.
func (self *TestDriver) ExpectFastForwardReview(branchName, sourceOID, targetOID string, current bool) *ConfirmationDriver {
	title := fmt.Sprintf("Fast-forward %s?", branchName)
	if current {
		title = "Update"
	}
	content := Contains(utils.ShortHash(sourceOID)).Contains(utils.ShortHash(targetOID))
	if current {
		content = Contains(fmt.Sprintf("Fast-forward %s to ", branchName)).Contains(utils.ShortHash(targetOID))
	}
	return self.ExpectPopup().Confirmation().Title(Equals(title)).Content(content)
}

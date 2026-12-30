package components

import "fmt"

// ReviewCurrentBranchPull covers the standard named-remote tracking namespace.
// It approves only the fetch and configured method, returning the checked final
// integration confirmation so callers can verify state before approving it.
// Custom storage and local upstream fixtures review those choices explicitly.
func (self *TestDriver) ReviewCurrentBranchPull(name, remote, upstream, sourceOID, targetOID string) *ConfirmationDriver {
	self.ExpectPopup().Menu().Title(Equals("Pull checked-out branch")).
		Select(Contains("Fetch upstream for review")).Confirm()
	self.ConfirmFastForwardFetch(name, remote, upstream)
	self.ExpectPopup().Menu().Title(Equals("Integrate reviewed incoming commit")).
		Select(MatchesRegexp(`Use Git's configured pull method|Configured (merge|rebase)`)).Confirm()
	return self.ExpectPopup().Confirmation().Title(Equals("Review current-branch integration")).
		Content(Contains(fmt.Sprintf("branch %q", name)).Contains(sourceOID).Contains(targetOID))
}

// ReviewBranchForcePush returns the reviewed force push menu, asserting that
// its force push row is selected by default. The caller confirms or cancels it.
// The question names the branch and destination, and the lease commit the push
// replaces.
func (self *TestDriver) ReviewBranchForcePush(name, destination, leaseOID string) *MenuDriver {
	self.ExpectPopup().Menu().Title(Equals("Push")).
		Select(Contains("Force push (with lease)")).Confirm()
	menu := self.ExpectPopup().Menu().Title(Equals("Force push"))
	self.Views().Menu().Content(Contains(fmt.Sprintf("Force push %s to ", name)).
		Contains(fmt.Sprintf("/%s?", destination)).Contains("at " + leaseOID[:8]))
	menu.ContainsLines(Contains("Force push (with lease)").IsSelected())
	return menu
}

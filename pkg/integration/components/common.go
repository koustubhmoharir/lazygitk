package components

import "fmt"

// for running common actions
type Common struct {
	t *TestDriver
}

func (self *Common) ContinueMerge() {
	self.t.GlobalPress(self.t.keys.Universal.CreateRebaseOptionsMenu)

	self.t.ExpectPopup().Menu().
		Title(Equals("Rebase options")).
		Select(Contains("continue")).
		Confirm()
}

func (self *Common) ContinueRebase() {
	self.ContinueMerge()
}

// ReviewBranchRebase verifies and approves the explicit current-branch rebase
// confirmation shown after choosing a branch rebase mode.
func (self *Common) ReviewBranchRebase() {
	self.t.ExpectPopup().Confirmation().
		Title(MatchesRegexp(`^Rebase `)).
		Content(Contains("Rebase current branch").
			Contains("onto selected source").
			Contains("Mode:").
			Contains("Marked range base:").
			Contains("Only the current branch is rebased.")).
		Confirm()
}

func (self *Common) AbortRebase() {
	self.t.GlobalPress(self.t.keys.Universal.CreateRebaseOptionsMenu)

	self.t.ExpectPopup().Menu().
		Title(Equals("Rebase options")).
		Select(Contains("abort")).
		Confirm()
}

// StartInteractiveRebaseForBranch starts an interactive rebase from the base of the
// checked-out branch, by choosing the branch item of the g i menu. Commits must be focused.
func (self *Common) StartInteractiveRebaseForBranch() {
	self.t.Views().Commits().
		Focus().
		Press(self.t.keys.Commits.StartInteractiveRebase)

	self.t.ExpectPopup().Menu().
		Title(Equals("Start interactive rebase")).
		Select(Contains("All commits of the branch")).
		Confirm()
}

// StartInteractiveRebaseFromSelection starts an interactive rebase from the selected commit,
// by choosing the selected item of the g i menu. Commits must be focused.
func (self *Common) StartInteractiveRebaseFromSelection() {
	self.t.Views().Commits().
		Focus().
		Press(self.t.keys.Commits.StartInteractiveRebase)

	self.t.ExpectPopup().Menu().
		Title(Equals("Start interactive rebase")).
		Select(Contains("From the selected commit")).
		Confirm()
}

func (self *Common) AbortMerge() {
	self.t.GlobalPress(self.t.keys.Universal.CreateRebaseOptionsMenu)

	self.t.ExpectPopup().Menu().
		Title(Equals("Merge options")).
		Select(Contains("abort")).
		Confirm()
}

// PretendMergeOrRebaseStartedInLazygit tells lazygit to treat the in-progress
// rebase/merge/etc. as one that it started, so that it will prompt to continue
// once the conflicts are resolved. Use it when a test sets up an operation by
// running git directly rather than through lazygit's UI.
func (self *Common) PretendMergeOrRebaseStartedInLazygit() {
	self.t.gui.PretendMergeOrRebaseStartedInLazygit()
}

func (self *Common) AcknowledgeConflicts() {
	self.t.ExpectPopup().Menu().
		Title(Equals("Conflicts!")).
		Select(Contains("View conflicts")).
		Confirm()
}

func (self *Common) ContinueOnConflictsResolved(command string) {
	self.t.ExpectPopup().Confirmation().
		Title(Equals("Continue")).
		Content(Contains(fmt.Sprintf("All merge conflicts resolved. Continue the %s?", command))).
		Confirm()
}

func (self *Common) ConfirmDiscardLines() {
	self.t.ExpectPopup().Confirmation().
		Title(Equals("Discard change")).
		Content(Contains("Discard the selected unstaged changes from the working tree?")).
		Confirm()
}

func (self *Common) SelectPatchOption(matcher *TextMatcher) {
	self.t.GlobalPress(self.t.keys.Universal.CreatePatchOptionsMenu)

	self.t.ExpectPopup().Menu().Title(Equals("Patch options")).Select(matcher).Confirm()
}

func (self *Common) ResetBisect() {
	self.t.Views().Commits().
		Focus().
		Press(self.t.keys.Commits.ViewBisectOptions).
		Tap(func() {
			self.t.ExpectPopup().Menu().
				Title(Equals("Bisect")).
				Select(Contains("Reset bisect")).
				Confirm()

			self.t.ExpectPopup().Confirmation().
				Title(Equals("Reset 'git bisect'")).
				Content(Contains("Are you sure you want to reset 'git bisect'?")).
				Confirm()
		})
}

func (self *Common) ResetCustomPatch() {
	self.t.GlobalPress(self.t.keys.Universal.CreatePatchOptionsMenu)

	self.t.ExpectPopup().Menu().
		Title(Equals("Patch options")).
		Select(Contains("Reset patch")).
		Confirm()
}

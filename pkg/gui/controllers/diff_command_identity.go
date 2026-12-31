package controllers

// diffSelectionCommandIdentity returns the command, and its verb, that Space (discard false)
// or x (discard true) is over the focused main view. An empty ID means the key is not offered
// there. It performs no Git calls.
//
// Space over a commit's diff takes its lines into the custom patch, and in the pane previewing
// the patch it takes them back out. x takes the lines of a working file's built-in comparison
// (fork_working_file_edit.go). Git's diff of the working tree has neither: its lines are not
// acted on, so no command is named there.
func (self *MainViewController) diffSelectionCommandIdentity(discard bool) (string, string) {
	if discard {
		if showsWorkingFileIn(self.c, self.context) {
			return "diff.working-file.take", "take"
		}
		return "", ""
	}
	if _, ok := self.diffSource().(*CommitDiffActions); !ok {
		return "", ""
	}
	if self.context.GetKey() == self.c.Contexts().NormalSecondary.GetKey() {
		return "patch.remove-selection", "remove-from-patch"
	}
	return "patch.toggle-selection", "toggle-patch-selection"
}

func (self *MainViewController) primaryActionCommandID() string {
	id, _ := self.diffSelectionCommandIdentity(false)
	return id
}

func (self *MainViewController) primaryActionVerb() string {
	_, verb := self.diffSelectionCommandIdentity(false)
	return verb
}

func (self *MainViewController) discardSelectionCommandID() string {
	id, _ := self.diffSelectionCommandIdentity(true)
	return id
}

func (self *MainViewController) discardSelectionVerb() string {
	_, verb := self.diffSelectionCommandIdentity(true)
	return verb
}

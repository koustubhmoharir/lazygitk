package controllers

// discardSelectionCommandID returns the command that x is over the focused main view, or "" where
// the key is not offered there. x takes lines only in a working file's built-in comparison
// (fork_working_file_edit.go). Git's diff of the working tree and a commit's diff have none, so no
// command is named over them.
func (self *MainViewController) discardSelectionCommandID() string {
	if showsWorkingFileIn(self.c, self.context) {
		return "diff.working-file.take"
	}
	return ""
}

// discardSelectionVerb is the verb of discardSelectionCommandID, and "" where that is "".
func (self *MainViewController) discardSelectionVerb() string {
	if showsWorkingFileIn(self.c, self.context) {
		return "take"
	}
	return ""
}

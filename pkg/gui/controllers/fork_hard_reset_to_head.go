package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
)

// hardResetToHead is "Hard reset" of the reset menu of Files. It is the hard reset
// of the captured flow to HEAD itself, which asks about the submodules with changes
// and about the files at risk, as a reset of a commit does (fork_reset_prompt.go).
func (self *FilesController) hardResetToHead() error {
	return helpers.ResetCurrentToHeadHard(self.c.HelperCommon)
}

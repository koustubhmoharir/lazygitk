package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: a popup that a blocked operation waits on must get input, so it lets
// input through while it is shown. Credential prompts and the questions of
// stopping a command use this (see credentials_helper.go and
// fork_stop_operation_helper.go).

// inputLetter is what lets input through a block. The gocui Gui is one.
type inputLetter interface {
	LetBlockedInputThrough()
	EndLettingBlockedInputThrough()
}

type blockedInputLet struct {
	gui   func() inputLetter
	popup func() *types.CreatePopupPanelOpts
	// lettingInputThrough is set while a popup of this helper lets input
	// through. UI thread only.
	lettingInputThrough bool
}

func newBlockedInputLet(c *HelperCommon) blockedInputLet {
	return blockedInputLet{
		gui:   func() inputLetter { return c.GocuiGui() },
		popup: func() *types.CreatePopupPanelOpts { return c.State().GetRepoState().GetCurrentPopupOpts() },
	}
}

// letInputThrough returns what lets input through once the popup titled title is
// shown, and what ends that when it is answered. Input stays blocked when another
// popup kept the popup from being shown, since then nothing would answer it.
func (self *blockedInputLet) letInputThrough(title string) (func() error, func()) {
	before := self.popup()
	let, answered := false, false

	unblock := func() error {
		shown := self.popup()
		if !answered && !self.lettingInputThrough && shown != nil && shown != before && shown.Title == title {
			let, self.lettingInputThrough = true, true
			self.gui().LetBlockedInputThrough()
		}
		return nil
	}
	reblock := func() {
		answered = true
		if let {
			let, self.lettingInputThrough = false, false
			self.gui().EndLettingBlockedInputThrough()
		}
	}
	return unblock, reblock
}

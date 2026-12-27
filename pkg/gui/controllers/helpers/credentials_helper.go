package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type CredentialsHelper struct {
	c *HelperCommon
	// Fork: a prompt is letting input through a block. UI thread only.
	lettingInputThrough bool
}

func NewCredentialsHelper(
	c *HelperCommon,
) *CredentialsHelper {
	return &CredentialsHelper{
		c: c,
	}
}

// PromptUserForCredential wait for a username, password or passphrase input from the credentials popup
// We return a channel rather than returning the string directly so that the calling function knows
// when the prompt has been created (before the user has entered anything) so that it can
// note that we're now waiting on user input and lazygit isn't processing anything.
func (self *CredentialsHelper) PromptUserForCredential(passOrUname oscommands.CredentialType) <-chan string {
	ch := make(chan string)

	self.c.OnUIThread(func() error {
		title, mask := self.getTitleAndMask(passOrUname)
		// Fork: the command asking can run with input blocked, so the prompt lets
		// input through until it is answered.
		unblock, reblock := self.letInputThrough(title)

		self.c.Prompt(types.PromptOpts{
			Title: title,
			Mask:  mask,
			HandleConfirm: func(input string) error {
				reblock()
				ch <- input + "\n"

				self.c.Refresh(types.RefreshOptions{})
				return nil
			},
			HandleClose: func() error {
				reblock()
				ch <- "\n"

				return nil
			},
			AllowEmptyInput: true,
		})
		// Queued behind the prompt's creation, which is queued too.
		self.c.OnUIThread(unblock)

		return nil
	})

	return ch
}

// Fork: letInputThrough returns what lets input through once the prompt is shown,
// and what ends that when it is answered. Input stays blocked when another popup
// kept the prompt from being shown, since then nothing would answer it.
func (self *CredentialsHelper) letInputThrough(title string) (func() error, func()) {
	popup := func() *types.CreatePopupPanelOpts {
		return self.c.State().GetRepoState().GetCurrentPopupOpts()
	}
	before := popup()
	let, answered := false, false

	unblock := func() error {
		shown := popup()
		if !answered && !self.lettingInputThrough && shown != nil && shown != before && shown.Title == title {
			let, self.lettingInputThrough = true, true
			self.c.GocuiGui().LetBlockedInputThrough()
		}
		return nil
	}
	reblock := func() {
		answered = true
		if let {
			let, self.lettingInputThrough = false, false
			self.c.GocuiGui().EndLettingBlockedInputThrough()
		}
	}
	return unblock, reblock
}

func (self *CredentialsHelper) getTitleAndMask(passOrUname oscommands.CredentialType) (string, bool) {
	switch passOrUname {
	case oscommands.Username:
		return self.c.Tr.CredentialsUsername, false
	case oscommands.Password:
		return self.c.Tr.CredentialsPassword, true
	case oscommands.Passphrase:
		return self.c.Tr.CredentialsPassphrase, true
	case oscommands.PIN:
		return self.c.Tr.CredentialsPIN, true
	case oscommands.Token:
		return self.c.Tr.CredentialsToken, true
	}

	// should never land here
	panic("unexpected credential request")
}

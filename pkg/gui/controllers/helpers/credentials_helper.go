package helpers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

type CredentialsHelper struct {
	c *HelperCommon
	// Fork: the prompt lets input through a block (see fork_blocked_input.go).
	input blockedInputLet
}

func NewCredentialsHelper(
	c *HelperCommon,
) *CredentialsHelper {
	return &CredentialsHelper{
		c:     c,
		input: newBlockedInputLet(c),
	}
}

// PromptUserForCredential wait for a username, password or passphrase input from the credentials popup
// We return a channel rather than returning the string directly so that the calling function knows
// when the prompt has been created (before the user has entered anything) so that it can
// note that we're now waiting on user input and lazygit isn't processing anything.
// Fork: name is what Git's prompt names, such as the URL, without any password; see getTitleAndMask.
func (self *CredentialsHelper) PromptUserForCredential(passOrUname oscommands.CredentialType, name string) <-chan string {
	ch := make(chan string)

	self.c.OnUIThread(func() error {
		title, mask := self.getTitleAndMask(passOrUname, name)
		// Fork: the command asking can run with input blocked, so the prompt lets
		// input through until it is answered.
		unblock, reblock := self.input.letInputThrough(title)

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

// getTitleAndMask returns the title of the prompt, which names the URL or key file when Git's
// prompt named one. The title is plain text: prompt titles do not take promptmark markers.
func (self *CredentialsHelper) getTitleAndMask(passOrUname oscommands.CredentialType, name string) (string, bool) {
	switch passOrUname {
	case oscommands.Username:
		if name != "" {
			return fmt.Sprintf(self.c.Tr.CredentialUsernameNamed, name), false
		}
		return self.c.Tr.CredentialsUsername, false
	case oscommands.Password:
		if name != "" {
			return fmt.Sprintf(self.c.Tr.CredentialPasswordNamed, name), true
		}
		return self.c.Tr.CredentialsPassword, true
	case oscommands.Passphrase:
		if name != "" {
			return fmt.Sprintf(self.c.Tr.CredentialPassphraseNamed, name), true
		}
		return self.c.Tr.CredentialsPassphrase, true
	case oscommands.PIN:
		return self.c.Tr.CredentialsPIN, true
	case oscommands.Token:
		return self.c.Tr.CredentialsToken, true
	}

	// should never land here
	panic("unexpected credential request")
}

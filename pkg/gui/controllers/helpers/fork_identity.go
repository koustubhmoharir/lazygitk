package helpers

import (
	"fmt"
	"os"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// Fork: the name and email that commits are made with (g n, repo.identity). The
// menu shows what Git uses here and where each setting comes from, and sets it for
// this repository or for all of them. It is also opened when Git refuses a commit
// for want of a name or an email (see gpg_helper.go), with the refusal above its
// prompt. The Git side is git_commands/fork_identity.go.

// OpenIdentityMenu opens the name and email menu. refusal, when it is not empty,
// is shown above the prompt.
func OpenIdentityMenu(c *HelperCommon, refusal string) error {
	identity, err := c.Git().Identity.ReadIdentity()
	if err != nil {
		return err
	}
	hasLocal, err := c.Git().Identity.HasLocalIdentity()
	if err != nil {
		return err
	}

	items := []*types.MenuItem{
		identityScopeItem(c, identity, false),
		identityScopeItem(c, identity, true),
	}
	if hasLocal {
		items = append(items, &types.MenuItem{
			CommandID: "repo.identity.remove-local",
			Verb:      "remove",
			Label:     c.Tr.ForkIdentityRemoveLocal,
			Keys:      []gocui.Key{gocui.NewKeyRune('d')},
			OnPress:   func() error { return removeLocalIdentity(c) },
		})
	}

	prompt := identityPrompt(c.Tr, identity)
	if refusal != "" {
		prompt = refusal + "\n\n" + prompt
	}
	return c.Menu(types.CreateMenuOptions{
		Title:  c.Tr.ForkIdentityMenuTitle,
		Prompt: prompt,
		Items:  items,
	})
}

// identityScopeItem sets the name and email for this repository or for all of them.
func identityScopeItem(c *HelperCommon, identity git_commands.Identity, global bool) *types.MenuItem {
	item := &types.MenuItem{
		CommandID: "repo.identity.local",
		Verb:      "set",
		Label:     c.Tr.ForkIdentityOnlyRepo,
		Keys:      []gocui.Key{gocui.NewKeyRune('r')},
	}
	if global {
		item.CommandID = "repo.identity.global"
		item.Label = c.Tr.ForkIdentityAllRepos
		item.Keys = []gocui.Key{gocui.NewKeyRune('a')}
	}
	item.OnPress = func() error { return promptIdentity(c, identity, global) }
	return item
}

// identityPrompt says what Git uses here. When the name and the email come from
// the same file, they share a line; otherwise each has one.
func identityPrompt(tr *i18n.TranslationSet, identity git_commands.Identity) string {
	name, email := identity.Name, identity.Email
	if name.IsSet() && email.IsSet() && name.Scope == email.Scope && name.Origin == email.Origin {
		return utils.ResolvePlaceholderString(tr.ForkIdentityBothFrom, map[string]string{
			"name": name.Value, "email": email.Value, "origin": promptmark.Path(displayOrigin(name.Origin)),
		})
	}
	lines := []string{identityLine(tr, name, tr.ForkIdentityNameFrom, tr.ForkIdentityNoName, "name"),
		identityLine(tr, email, tr.ForkIdentityEmailFrom, tr.ForkIdentityNoEmail, "email")}
	return strings.Join(lines, "\n")
}

func identityLine(tr *i18n.TranslationSet, value git_commands.IdentityValue, fromTemplate string, missing string, key string) string {
	if !value.IsSet() {
		return missing
	}
	return utils.ResolvePlaceholderString(fromTemplate, map[string]string{
		key: value.Value, "origin": promptmark.Path(displayOrigin(value.Origin)),
	})
}

// promptIdentity asks for the name, then the email, and writes both only once the
// email is entered. Each prompt starts with the value in effect now.
func promptIdentity(c *HelperCommon, identity git_commands.Identity, global bool) error {
	c.Prompt(types.PromptOpts{
		Title:          c.Tr.ForkIdentityNamePrompt,
		InitialContent: identity.Name.Value,
		HandleConfirm: func(name string) error {
			name = strings.TrimSpace(name)
			c.Prompt(types.PromptOpts{
				Title:          c.Tr.ForkIdentityEmailPrompt,
				InitialContent: identity.Email.Value,
				HandleConfirm: func(email string) error {
					return writeIdentity(c, global, name, strings.TrimSpace(email))
				},
			})
			return nil
		},
	})
	return nil
}

// writeIdentity sets both values and says which identity commits are made with now.
// A repository's own value can hide a new global one, and then the toast says so.
func writeIdentity(c *HelperCommon, global bool, name string, email string) error {
	c.LogAction(c.Tr.ForkIdentityAction)
	if err := c.Git().Identity.SetIdentity(global, name, email); err != nil {
		return err
	}
	identity, err := c.Git().Identity.ReadIdentity()
	if err != nil {
		return err
	}
	written := fmt.Sprintf("%s <%s>", name, email)
	effective := identityText(identity)
	if effective == written {
		c.Toast(utils.ResolvePlaceholderString(c.Tr.ForkIdentitySetToast, map[string]string{"identity": written}))
	} else {
		c.Toast(utils.ResolvePlaceholderString(c.Tr.ForkIdentityKeptToast, map[string]string{"identity": effective}))
	}
	return nil
}

// removeLocalIdentity removes this repository's own name and email. The toast says
// what applies now, which may be a global value.
func removeLocalIdentity(c *HelperCommon) error {
	c.LogAction(c.Tr.ForkIdentityAction)
	if err := c.Git().Identity.RemoveLocalIdentity(); err != nil {
		return err
	}
	identity, err := c.Git().Identity.ReadIdentity()
	if err != nil {
		return err
	}
	switch {
	case !identity.Name.IsSet() && !identity.Email.IsSet():
		c.Toast(c.Tr.ForkIdentityRemovedNone)
	case !identity.Name.IsSet():
		c.Toast(c.Tr.ForkIdentityNoNameNow)
	case !identity.Email.IsSet():
		c.Toast(c.Tr.ForkIdentityNoEmailNow)
	default:
		c.Toast(utils.ResolvePlaceholderString(c.Tr.ForkIdentityRemovedToast, map[string]string{"identity": identityText(identity)}))
	}
	return nil
}

// identityText is the name and email as commits show them.
func identityText(identity git_commands.Identity) string {
	return fmt.Sprintf("%s <%s>", identity.Name.Value, identity.Email.Value)
}

// displayOrigin shortens a path in the home folder to ~, as the prompt shows it.
func displayOrigin(origin string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return origin
	}
	if rest, ok := strings.CutPrefix(origin, home); ok && strings.HasPrefix(rest, string(os.PathSeparator)) {
		return "~" + rest
	}
	return origin
}

// takeIdentityRefusal handles a commit, amend or reword that failed. When Git has
// no name or email for the commit, the name and email menu opens with the refusal
// above its prompt, in place of the error; the message the user typed is kept as
// for other failures. It reports whether it took the failure.
func (self *GpgHelper) takeIdentityRefusal() bool {
	if !self.c.Git().Identity.CommitIdentityMissing() {
		return false
	}
	refusal := self.c.Tr.ForkIdentityCommitRefused
	self.c.OnUIThread(func() error { return OpenIdentityMenu(self.c, refusal) })
	return true
}

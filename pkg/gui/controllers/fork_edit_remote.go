package controllers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/samber/lo"
)

// Fork: F2 on a remote opens the menu "Edit origin" instead of prompting for the name and then the
// URL. RemotesController.edit calls this
// menu; upstream's two prompts are gone. A remote with several URLs or push URLs can't be edited
// here, because Git refuses to set one of them (see git_commands/fork_remote_edit.go).

func (self *RemotesController) editRemoteMenu(remote *models.Remote) error {
	items := []*types.MenuItem{
		self.remoteChangeURLItem(remote),
		self.remoteOtherProtocolItem(remote),
		self.remotePushURLItem(remote),
	}
	if len(remote.PushUrls) > 0 {
		items = append(items, self.remoteRemovePushURLItem(remote))
	}
	items = append(items, self.remoteRenameItem(remote))

	return self.c.Menu(types.CreateMenuOptions{
		Title: fmt.Sprintf(self.c.Tr.EditURLMenuTitle, remote.Name),
		Items: items,
	})
}

func (self *RemotesController) remoteChangeURLItem(remote *models.Remote) *types.MenuItem {
	return &types.MenuItem{
		Label:          self.c.Tr.EditURLChange,
		CommandID:      "remote.edit-url.change-url",
		Verb:           "change-url",
		OnPress:        func() error { return self.promptRemoteURL(remote) },
		DisabledReason: severalURLsReason(self.c.Tr, remote.Name, remote.Urls, false),
		Keys:           menuKey('u'),
	}
}

// remoteOtherProtocolItem offers the SSH or HTTPS form of the fetch URL, and applies it at once.
func (self *RemotesController) remoteOtherProtocolItem(remote *models.Remote) *types.MenuItem {
	tr := self.c.Tr
	unavailable := func(reason *types.DisabledReason) *types.MenuItem {
		return &types.MenuItem{
			Label:          tr.EditRemoteUseSSHOrHTTPS,
			CommandID:      "remote.edit-url.other-protocol",
			Verb:           "use-other-protocol",
			DisabledReason: reason,
			Keys:           menuKey('s'),
		}
	}
	if reason := severalURLsReason(tr, remote.Name, remote.Urls, false); reason != nil {
		return unavailable(reason)
	}
	converted, protocol, refusal := git_commands.OtherProtocolURL(firstOrEmpty(remote.Urls))
	if refusal != git_commands.URLRefusalNone {
		return unavailable(&types.DisabledReason{Text: urlRefusalText(tr, refusal, protocol)})
	}
	label := fmt.Sprintf(tr.EditRemoteUseHTTPS, converted)
	if protocol == git_commands.URLProtocolSSH {
		label = fmt.Sprintf(tr.EditRemoteUseSSH, converted)
	}
	return &types.MenuItem{
		Label:     label,
		CommandID: "remote.edit-url.other-protocol",
		Verb:      "use-other-protocol",
		OnPress: func() error {
			return self.setRemoteFetchURL(remote.Name, converted, tr.EditRemoteLogURL)
		},
		Keys: menuKey('s'),
	}
}

func (self *RemotesController) remotePushURLItem(remote *models.Remote) *types.MenuItem {
	label := self.c.Tr.EditRemoteSetPushURL
	if len(remote.PushUrls) > 0 {
		label = fmt.Sprintf(self.c.Tr.EditRemoteChangePushURL, remote.PushUrls[0])
	}
	return &types.MenuItem{
		Label:          label,
		CommandID:      "remote.edit-url.push-url",
		Verb:           "change-push-url",
		OnPress:        func() error { return self.promptRemotePushURL(remote) },
		DisabledReason: severalURLsReason(self.c.Tr, remote.Name, remote.PushUrls, true),
		Keys:           menuKey('p'),
	}
}

func (self *RemotesController) remoteRemovePushURLItem(remote *models.Remote) *types.MenuItem {
	return &types.MenuItem{
		Label:     self.c.Tr.EditRemoteRemovePushURL,
		CommandID: "remote.edit-url.remove-push-url",
		Verb:      "remove-push-url",
		OnPress: func() error {
			self.c.LogAction(fmt.Sprintf(self.c.Tr.EditRemoteLogRemovePushURL, remote.Name))
			if err := self.c.Git().Remote.RemovePushURLs(remote.Name); err != nil {
				return err
			}
			self.refreshRemoteURLs(nil)
			return nil
		},
		Keys: menuKey('d'),
	}
}

func (self *RemotesController) remoteRenameItem(remote *models.Remote) *types.MenuItem {
	return &types.MenuItem{
		Label:     self.c.Tr.EditRemoteRename,
		CommandID: "remote.edit-url.rename",
		Verb:      "rename",
		OnPress:   func() error { return self.promptRemoteName(remote) },
		Keys:      menuKey('r'),
	}
}

func (self *RemotesController) promptRemoteURL(remote *models.Remote) error {
	current := firstOrEmpty(remote.Urls)
	self.c.Prompt(types.PromptOpts{
		Title:          fmt.Sprintf(self.c.Tr.EditRemoteURLPrompt, remote.Name),
		InitialContent: current,
		HandleConfirm: func(newURL string) error {
			newURL = strings.TrimSpace(newURL)
			if newURL == "" {
				return errors.New(self.c.Tr.EditRemoteEmptyURL)
			}
			if newURL == current {
				return nil
			}
			return self.setRemoteFetchURL(remote.Name, newURL, self.c.Tr.EditRemoteLogURL)
		},
	})
	return nil
}

func (self *RemotesController) promptRemotePushURL(remote *models.Remote) error {
	// Without a push URL of its own, the remote pushes to its fetch URL, which the prompt shows.
	current := firstOrEmpty(lo.Ternary(len(remote.PushUrls) > 0, remote.PushUrls, remote.Urls))
	self.c.Prompt(types.PromptOpts{
		Title:          fmt.Sprintf(self.c.Tr.EditRemotePushURLPrompt, remote.Name),
		InitialContent: current,
		HandleConfirm: func(newURL string) error {
			newURL = strings.TrimSpace(newURL)
			if newURL == "" {
				return errors.New(self.c.Tr.EditRemoteEmptyURL)
			}
			if newURL == current {
				return nil
			}
			self.c.LogAction(fmt.Sprintf(self.c.Tr.EditRemoteLogPushURL, remote.Name))
			if err := self.c.Git().Remote.SetPushURL(remote.Name, newURL); err != nil {
				return err
			}
			self.refreshRemoteURLs(nil)
			return nil
		},
	})
	return nil
}

func (self *RemotesController) promptRemoteName(remote *models.Remote) error {
	self.c.Prompt(types.PromptOpts{
		Title:          fmt.Sprintf(self.c.Tr.EditRemoteNamePrompt, remote.Name),
		InitialContent: remote.Name,
		HandleConfirm: func(newName string) error {
			newName = strings.TrimSpace(newName)
			if newName == "" {
				return errors.New(self.c.Tr.EditRemoteEmptyName)
			}
			if newName == remote.Name {
				return nil
			}
			self.c.LogAction(fmt.Sprintf(self.c.Tr.EditRemoteLogRename, remote.Name, newName))
			if err := self.c.Git().Remote.RenameRemoteSafe(remote.Name, newName); err != nil {
				return err
			}
			// The list is sorted by name, so the renamed remote may move; its selection follows it.
			self.refreshRemoteURLs(func() error {
				// The list as shown: a filter leaves some remotes out.
				for idx, other := range self.context().GetItems() {
					if other.Name == newName {
						self.context().SetSelection(idx)
						self.c.PostRefreshUpdate(self.context())
						break
					}
				}
				return nil
			})
			return nil
		},
	})
	return nil
}

// setRemoteFetchURL changes the fetch URL, and logs it as logFormat with the remote's name.
func (self *RemotesController) setRemoteFetchURL(name string, newURL string, logFormat string) error {
	self.c.LogAction(fmt.Sprintf(logFormat, name))
	if err := self.c.Git().Remote.SetFetchURL(name, newURL); err != nil {
		return err
	}
	self.refreshRemoteURLs(nil)
	return nil
}

// refreshRemoteURLs reloads the remotes and their branches, as the URLs and names of the remote show in both.
func (self *RemotesController) refreshRemoteURLs(then func() error) {
	self.c.Refresh(types.RefreshOptions{
		Scope: []types.RefreshableView{types.BRANCHES, types.REMOTES},
		// then sees the new list, and a selection that it changes is drawn with that list.
		BatchUIUpdates: true,
		Then:           then,
	})
}

// severalURLsReason refuses to edit a remote with several URLs (or push URLs), which Git can't set one of.
func severalURLsReason(tr *i18n.TranslationSet, name string, urls []string, push bool) *types.DisabledReason {
	if len(urls) < 2 {
		return nil
	}
	text := tr.EditRemoteSeveralURLs
	if push {
		text = tr.EditRemoteSeveralPushURLs
	}
	return &types.DisabledReason{Text: fmt.Sprintf(text, name, len(urls))}
}

// urlRefusalText says why a URL has no form in the other protocol. It is shared by the menus of
// remotes and of submodules.
func urlRefusalText(tr *i18n.TranslationSet, refusal git_commands.URLRefusal, protocol git_commands.URLProtocol) string {
	switch refusal {
	case git_commands.URLRefusalPort:
		return fmt.Sprintf(tr.URLRefusalPort, lo.Ternary(protocol == git_commands.URLProtocolSSH, "SSH", "HTTPS"))
	case git_commands.URLRefusalAzureDevOps:
		return tr.URLRefusalAzureDevOps
	case git_commands.URLRefusalCodeCommit:
		return tr.URLRefusalCodeCommit
	case git_commands.URLRefusalHostAlias:
		return tr.URLRefusalHostAlias
	case git_commands.URLRefusalNoUser:
		return tr.URLRefusalNoUser
	case git_commands.URLRefusalPath:
		return tr.URLRefusalPath
	}
	return tr.URLRefusalUnsupported
}

func firstOrEmpty(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

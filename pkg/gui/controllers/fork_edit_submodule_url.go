package controllers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: F2 on a submodule opens "Edit <name>", which changes the URL this clone uses, and then asks
// whether the change is for this clone only or for everyone, in .gitmodules. The menu replaces upstream's single prompt
// for the URL, which is the "Everyone" choice.

// editSubmoduleURLMenu is the menu of F2 on a submodule. It starts from the URL that this clone
// uses, or from .gitmodules when the submodule is not initialized.
func (self *SubmodulesController) editSubmoduleURLMenu(submodule *models.SubmoduleConfig) error {
	current, initialized, err := self.currentSubmoduleURL(submodule)
	if err != nil {
		return err
	}
	return self.c.Menu(types.CreateMenuOptions{
		Title: fmt.Sprintf(self.c.Tr.EditURLMenuTitle, submodule.FullName()),
		Items: []*types.MenuItem{
			{
				Label:     self.c.Tr.EditURLChange,
				CommandID: "submodule.edit-url.change-url",
				Verb:      "change-url",
				OnPress:   func() error { return self.promptSubmoduleURL(submodule, current, initialized) },
				Keys:      menuKey('u'),
			},
			self.submoduleOtherProtocolItem(submodule, current, initialized),
		},
	})
}

// currentSubmoduleURL returns the URL this clone uses, and whether the submodule is initialized.
func (self *SubmodulesController) currentSubmoduleURL(submodule *models.SubmoduleConfig) (string, bool, error) {
	cloneURL, initialized, err := self.c.Git().Submodule.CloneURL(submodule)
	if err != nil {
		return "", false, err
	}
	if !initialized {
		return submodule.Url, false, nil
	}
	return cloneURL, true, nil
}

func (self *SubmodulesController) submoduleOtherProtocolItem(submodule *models.SubmoduleConfig, current string, initialized bool) *types.MenuItem {
	tr := self.c.Tr
	converted, protocol, refusal := git_commands.OtherProtocolURL(current)
	if refusal != git_commands.URLRefusalNone {
		return &types.MenuItem{
			Label:          tr.EditRemoteUseSSHOrHTTPS,
			CommandID:      "submodule.edit-url.other-protocol",
			Verb:           "use-other-protocol",
			DisabledReason: &types.DisabledReason{Text: urlRefusalText(tr, refusal, protocol)},
			Keys:           menuKey('s'),
		}
	}
	label := fmt.Sprintf(tr.EditRemoteUseHTTPS, converted)
	if protocol == git_commands.URLProtocolSSH {
		label = fmt.Sprintf(tr.EditRemoteUseSSH, converted)
	}
	return &types.MenuItem{
		Label:     label,
		CommandID: "submodule.edit-url.other-protocol",
		Verb:      "use-other-protocol",
		OnPress:   func() error { return self.chooseSubmoduleURLScope(submodule, converted, initialized) },
		Keys:      menuKey('s'),
	}
}

func (self *SubmodulesController) promptSubmoduleURL(submodule *models.SubmoduleConfig, current string, initialized bool) error {
	self.c.Prompt(types.PromptOpts{
		Title:          fmt.Sprintf(self.c.Tr.EditSubmoduleURLPrompt, submodule.FullName()),
		InitialContent: current,
		HandleConfirm: func(newURL string) error {
			newURL = strings.TrimSpace(newURL)
			if newURL == "" {
				return errors.New(self.c.Tr.EditRemoteEmptyURL)
			}
			if newURL == current {
				return nil
			}
			return self.chooseSubmoduleURLScope(submodule, newURL, initialized)
		},
	})
	return nil
}

// chooseSubmoduleURLScope asks whether the new URL is for this clone only, or for everyone in .gitmodules.
func (self *SubmodulesController) chooseSubmoduleURLScope(submodule *models.SubmoduleConfig, newURL string, initialized bool) error {
	tr := self.c.Tr
	var thisCloneReason *types.DisabledReason
	switch {
	case !initialized:
		thisCloneReason = &types.DisabledReason{Text: tr.EditSubmoduleNotInitialized}
	case git_commands.IsRelativeURL(newURL):
		thisCloneReason = &types.DisabledReason{Text: tr.EditSubmoduleRelativeURL}
	}
	return self.c.Menu(types.CreateMenuOptions{
		Title:  fmt.Sprintf(tr.EditSubmoduleForWhomTitle, submodule.FullName()),
		Prompt: fmt.Sprintf(tr.EditSubmoduleForWhomPrompt, newURL),
		Items: []*types.MenuItem{
			{
				Label:          tr.EditSubmoduleOnlyThisClone,
				CommandID:      "submodule.edit-url.this-clone",
				Verb:           "change-url-this-clone",
				Tooltip:        tr.EditSubmoduleOnlyThisCloneTip,
				DisabledReason: thisCloneReason,
				OnPress:        func() error { return self.changeSubmoduleURLForThisClone(submodule, newURL) },
				Keys:           menuKey('c'),
			},
			{
				Label:     tr.EditSubmoduleEveryone,
				CommandID: "submodule.edit-url.everyone",
				Verb:      "change-url-everyone",
				Tooltip:   tr.EditSubmoduleEveryoneTip,
				OnPress:   func() error { return self.changeSubmoduleURLEveryone(submodule, newURL) },
				Keys:      menuKey('e'),
			},
		},
	})
}

// changeSubmoduleURLEveryone changes .gitmodules, which is what F2 did before this menu.
func (self *SubmodulesController) changeSubmoduleURLEveryone(submodule *models.SubmoduleConfig, newURL string) error {
	return self.c.WithWaitingStatus(self.c.Tr.UpdatingSubmoduleUrlStatus, func(gocui.Task) error {
		self.c.LogAction(self.c.Tr.Actions.UpdateSubmoduleUrl)
		err := self.c.Git().Submodule.UpdateUrl(submodule, newURL)
		if err != nil {
			return err
		}

		self.c.RefreshFromWorker(types.RefreshOptions{Scope: []types.RefreshableView{types.SUBMODULES}})
		return nil
	})
}

// changeSubmoduleURLForThisClone changes the URL that this clone uses, and the URL of the
// submodule's remote when it is checked out. If the second part fails, the first one stays done,
// and the error says so.
func (self *SubmodulesController) changeSubmoduleURLForThisClone(submodule *models.SubmoduleConfig, newURL string) error {
	return self.c.WithWaitingStatus(self.c.Tr.UpdatingSubmoduleUrlStatus, func(gocui.Task) error {
		self.c.LogAction(fmt.Sprintf(self.c.Tr.EditSubmoduleLogThisClone, submodule.FullName()))
		err := self.setSubmoduleURLForThisClone(submodule, newURL)
		self.c.RefreshFromWorker(types.RefreshOptions{Scope: []types.RefreshableView{types.SUBMODULES}})
		return err
	})
}

func (self *SubmodulesController) setSubmoduleURLForThisClone(submodule *models.SubmoduleConfig, newURL string) error {
	commands := self.c.Git().Submodule
	if err := commands.SetCloneURL(submodule, newURL); err != nil {
		return err
	}
	if !commands.CheckedOut(submodule) {
		return nil
	}
	remote, ok, err := commands.SyncRemote(submodule)
	if err == nil && ok {
		err = commands.SetSubmoduleRemoteURL(submodule, remote, newURL)
	}
	if err != nil {
		return fmt.Errorf(self.c.Tr.EditSubmoduleCloneURLPartFail, submodule.FullName(), err.Error())
	}
	return nil
}

// submoduleCloneURLLine is the line of the submodule's page that shows the URL this clone uses,
// when it differs from .gitmodules. For a relative URL in .gitmodules it is always shown, since
// Git resolved that one when the submodule was initialized.
func (self *SubmodulesController) submoduleCloneURLLine(submodule *models.SubmoduleConfig) string {
	cloneURL, initialized, err := self.c.Git().Submodule.CloneURL(submodule)
	if err != nil {
		self.c.Log.Error(err)
		return ""
	}
	if !initialized || cloneURL == submodule.Url {
		return ""
	}
	return fmt.Sprintf(self.c.Tr.EditSubmoduleCloneURLLine, style.FgCyan.Sprint(cloneURL)) + "\n"
}

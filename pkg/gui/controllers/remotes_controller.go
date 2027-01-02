package controllers

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

type RemotesController struct {
	baseController
	*ListControllerTrait[*models.Remote]
	c *ControllerCommon

	setRemoteBranches func([]*models.RemoteBranch)
}

var _ types.IController = &RemotesController{}

func NewRemotesController(
	c *ControllerCommon,
	setRemoteBranches func([]*models.RemoteBranch),
) *RemotesController {
	return &RemotesController{
		baseController: baseController{},
		ListControllerTrait: NewListControllerTrait(
			c,
			c.Contexts().Remotes,
			c.Contexts().Remotes.GetSelected,
			c.Contexts().Remotes.GetSelectedItems,
		),
		c:                 c,
		setRemoteBranches: setRemoteBranches,
	}
}

func (self *RemotesController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	bindings := []*types.Binding{
		{
			CommandID:         "remote.view-branches",
			Verb:              "view-branches",
			Keys:              opts.GetKeys(opts.Config.Universal.GoInto),
			Handler:           self.withItem(self.enter),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.ViewBranches,
			DisplayOnScreen:   true,
		},
		{
			CommandID:       "remote.create",
			Verb:            "create",
			Keys:            opts.GetKeys(opts.Config.Universal.New),
			Handler:         self.add,
			Description:     self.c.Tr.NewRemote,
			DisplayOnScreen: true,
		},
		{
			CommandID:         "remote.delete",
			Verb:              "delete",
			Keys:              opts.GetKeys(opts.Config.Universal.Remove),
			Handler:           self.withItem(self.remove),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.Remove,
			Tooltip:           self.c.Tr.RemoveRemoteTooltip,
			DisplayOnScreen:   true,
		},
		{
			CommandID:         "remote.edit-url",
			Verb:              "edit",
			Keys:              opts.GetKeys(opts.Config.Universal.Edit),
			Handler:           self.withItem(self.edit),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.Edit,
			Tooltip:           self.c.Tr.EditRemoteTooltip,
			DisplayOnScreen:   true,
		},
		{
			CommandID:         "remote.fetch",
			Verb:              "fetch",
			Keys:              opts.GetKeys(opts.Config.Branches.FetchRemote),
			Handler:           self.withItem(self.fetch),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.Fetch,
			Tooltip:           self.c.Tr.FetchRemoteTooltip,
			DisplayOnScreen:   true,
		},
		{
			// Fork: g p prunes the branches that the remote no longer has (fork_remote_prune.go).
			CommandID:         "remote.prune",
			Verb:              "prune",
			Handler:           self.withItem(self.prune),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.ForkPruneRemote,
			Tooltip:           self.c.Tr.ForkPruneTooltip,
		},
		{
			CommandID:         "remote.add-fork",
			Verb:              "create-fork-remote",
			Keys:              opts.GetKeys(opts.Config.Branches.AddForkRemote),
			Handler:           self.addFork,
			GetDisabledReason: self.hasOriginRemote(),
			Description:       self.c.Tr.AddForkRemote,
			Tooltip:           self.c.Tr.AddForkRemoteTooltip,
			DisplayOnScreen:   true,
		},
	}

	return bindings
}

func (self *RemotesController) context() *context.RemotesContext {
	return self.c.Contexts().Remotes
}

func (self *RemotesController) GetOnRenderToMain() func() {
	return func() {
		var task types.UpdateTask
		remote := self.context().GetSelected()
		if remote == nil {
			task = types.NewRenderStringTask("No remotes")
		} else {
			content := fmt.Sprintf("%s\nUrls:\n%s", style.FgGreen.Sprint(remote.Name), strings.Join(remote.Urls, "\n"))
			if len(remote.PushUrls) > 0 {
				content += fmt.Sprintf("\nPush Urls:\n%s", strings.Join(remote.PushUrls, "\n"))
			}
			task = types.NewRenderStringTask(content)
		}

		self.c.RenderToMainViews(types.RefreshMainOpts{
			Pair: self.c.MainViewPairs().Normal,
			Main: &types.ViewUpdateOpts{
				Title: "Remote",
				Task:  task,
			},
		})
	}
}

func (self *RemotesController) GetOnDoubleClick() func() error {
	return self.withItemGraceful(self.enter)
}

func (self *RemotesController) enter(remote *models.Remote) error {
	// naive implementation: get the branches from the remote and render them to the list, change the context
	self.setRemoteBranches(remote.Branches)

	newSelectedLine := 0
	if len(remote.Branches) == 0 {
		newSelectedLine = -1
	}
	remoteBranchesContext := self.c.Contexts().RemoteBranches
	remoteBranchesContext.SetSelection(newSelectedLine)
	// Fork: another remote's branches drop the set of Remote branches; see SetRemote.
	remoteBranchesContext.SetRemote(remote.Name)
	remoteBranchesContext.SetParentContext(self.Context())
	remoteBranchesContext.SetWindowName(self.Context().GetWindowName())
	remoteBranchesContext.GetView().TitlePrefix = self.Context().GetView().TitlePrefix

	self.c.PostRefreshUpdate(remoteBranchesContext)

	self.c.Context().Push(remoteBranchesContext, types.OnFocusOpts{})
	return nil
}

// Adds a new remote, refreshes and selects it, then fetches and checks out the specified branch if provided.
func (self *RemotesController) addAndCheckoutRemote(remoteName string, remoteUrl string, branchToCheckout string) error {
	err := self.c.Git().Remote.AddRemote(remoteName, remoteUrl)
	if err != nil {
		return err
	}

	// Refresh the remotes so that we can select the new one. The remotes model
	// update is bounced onto the UI thread, so the selection (which reads
	// Model.Remotes) has to run in Then; reading it inline here would see the
	// previous model.
	self.c.Refresh(types.RefreshOptions{
		Scope: []types.RefreshableView{types.REMOTES},
		Then: func() error {
			// Select the remote
			for idx, remote := range self.c.Model().Remotes {
				if remote.Name == remoteName {
					self.c.Contexts().Remotes.SetSelection(idx)
					break
				}
			}

			// Fetch the remote
			return self.fetchAndCheckout(self.c.Contexts().Remotes.GetSelected(), branchToCheckout)
		},
	})
	return nil
}

// Ensures the fork remote exists (matching the given URL).
// If it exists and matches, it’s selected and fetched; otherwise, it’s created and then fetched and checked out.
// If it does exist but with a different URL, an error is returned.
func (self *RemotesController) ensureForkRemoteAndCheckout(remoteName string, remoteUrl string, branchToCheckout string) error {
	for idx, remote := range self.c.Model().Remotes {
		if remote.Name == remoteName {
			hasTheSameUrl := slices.Contains(remote.Urls, remoteUrl)
			if !hasTheSameUrl {
				urls := lo.Map(remote.Urls, func(url string, _ int) string { return safeRemoteURL(url) })
				return errors.New(utils.ResolvePlaceholderString(
					self.c.Tr.ForkRemoteUrlDiffers,
					map[string]string{
						"remoteName": remoteName,
						"url":        strings.Join(urls, ", "),
					},
				))
			}
			self.c.Contexts().Remotes.SetSelection(idx)
			return self.fetchAndCheckout(remote, branchToCheckout)
		}
	}
	return self.addAndCheckoutRemote(remoteName, remoteUrl, branchToCheckout)
}

// safeRemoteURL is a remote URL for a message, without the quotes that
// safeBranchSyncURL adds. The user part of the URL, which can hold a password,
// is shown as [redacted], and the query and fragment are left out.
func safeRemoteURL(url string) string {
	return strings.Trim(safeBranchSyncURL(url), `"`)
}

func (self *RemotesController) add() error {
	self.c.Prompt(types.PromptOpts{
		Title: self.c.Tr.NewRemoteName,
		HandleConfirm: func(remoteName string) error {
			self.c.Prompt(types.PromptOpts{
				Title: self.c.Tr.NewRemoteUrl,
				HandleConfirm: func(remoteUrl string) error {
					self.c.LogAction(self.c.Tr.Actions.AddRemote)
					return self.addAndCheckoutRemote(remoteName, remoteUrl, "")
				},
			})

			return nil
		},
	})

	return nil
}

// Regex to match and capture parts of a Git remote URL. Supports the following formats:
// 1. SCP-like SSH: git@host:owner[/subgroups]/repo(.git)
// 2. SSH URL style: ssh://user@host[:port]/owner[/subgroups]/repo(.git)
// 3. HTTPS: https://host/owner[/subgroups]/repo(.git)
// 4. Only for integration tests: ../repo_name
var (
	urlRegex                = regexp.MustCompile(`^(git@[^:]+:|ssh://[^/]+/|https?://[^/]+/)([^/]+(?:/[^/]+)*)/([^/]+?)(\.git)?$`)
	integrationTestUrlRegex = regexp.MustCompile(`^\.\./.+$`)
)

// Rewrites a Git remote URL to use the given fork username,
// keeping the repo name and host intact. Supports SCP-like SSH, SSH URL style, and HTTPS.
func replaceForkUsername(originUrl, forkUsername string, isIntegrationTest bool) (string, error) {
	if urlRegex.MatchString(originUrl) {
		return urlRegex.ReplaceAllString(originUrl, "${1}"+forkUsername+"/$3$4"), nil
	} else if isIntegrationTest && integrationTestUrlRegex.MatchString(originUrl) {
		return "../" + forkUsername, nil
	}

	return "", fmt.Errorf("unsupported or invalid remote URL: %s", originUrl)
}

func (self *RemotesController) getOrigin() *models.Remote {
	for _, remote := range self.c.Model().Remotes {
		if remote.Name == "origin" {
			return remote
		}
	}
	return nil
}

func (self *RemotesController) hasOriginRemote() func() *types.DisabledReason {
	return func() *types.DisabledReason {
		if self.getOrigin() == nil {
			return &types.DisabledReason{Text: self.c.Tr.NoOriginRemote}
		}

		return nil
	}
}

func (self *RemotesController) addFork() error {
	origin := self.getOrigin()

	self.c.Prompt(types.PromptOpts{
		Title: self.c.Tr.AddForkRemoteUsername,
		HandleConfirm: func(forkUsername string) error {
			branchToCheckout := ""

			parts := strings.SplitN(forkUsername, ":", 2)
			if len(parts) == 2 {
				forkUsername = parts[0]
				branchToCheckout = parts[1]
			}
			originUrl := origin.Urls[0]
			remoteUrl, err := replaceForkUsername(originUrl, forkUsername, self.c.RunningIntegrationTest())
			if err != nil {
				return errors.New(utils.ResolvePlaceholderString(self.c.Tr.ForkUrlUnsupported,
					map[string]string{"url": safeRemoteURL(originUrl)}))
			}

			self.c.LogAction(self.c.Tr.Actions.AddForkRemote)
			return self.ensureForkRemoteAndCheckout(forkUsername, remoteUrl, branchToCheckout)
		},
	})

	return nil
}

func (self *RemotesController) remove(remote *models.Remote) error {
	// Git removes the tracking configuration of the local branches that track the remote.
	trackingBranches := lo.CountBy(self.c.Model().Branches, func(branch *models.Branch) bool {
		return branch.UpstreamRemote == remote.Name
	})
	prompt := self.c.Tr.RemoveRemotePrompt
	switch trackingBranches {
	case 0:
	case 1:
		prompt += " " + self.c.Tr.RemoveRemoteOneBranch
	default:
		prompt += " " + fmt.Sprintf(self.c.Tr.RemoveRemoteManyBranches, trackingBranches)
	}
	self.c.Confirm(types.ConfirmOpts{
		Title: utils.ResolvePlaceholderString(self.c.Tr.RemoveRemoteTitle,
			map[string]string{"remoteName": remote.Name}),
		Prompt: prompt,
		HandleConfirm: func() error {
			self.c.LogAction(self.c.Tr.Actions.RemoveRemote)
			if err := self.c.Git().Remote.RemoveRemote(remote.Name); err != nil {
				return err
			}

			self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.BRANCHES, types.REMOTES}})
			return nil
		},
	})

	return nil
}

// Fork: F2 opens the menu of fork_edit_remote.go, which replaces upstream's prompts for the name
// and then the URL.
func (self *RemotesController) edit(remote *models.Remote) error {
	return self.editRemoteMenu(remote)
}

// Fork: prune (g p), see fork_remote_prune.go.
func (self *RemotesController) prune(remote *models.Remote) error {
	return forkPruneRemote(self.c, remote.Name)
}

func (self *RemotesController) fetch(remote *models.Remote) error {
	return self.fetchAndCheckout(remote, "")
}

// Fork: every fetch from Remotes, including the ones that check out a branch
// afterwards, first shows the remote's refspecs that write into local branches
// (fork_fetch.go).
func (self *RemotesController) fetchAndCheckout(remote *models.Remote, branchName string) error {
	return forkReviewFetchRefspecs(self.c, []string{remote.Name}, func() error {
		return self.fetchAndCheckoutReviewed(remote, branchName)
	})
}

func (self *RemotesController) fetchAndCheckoutReviewed(remote *models.Remote, branchName string) error {
	return self.c.WithInlineStatus(remote, types.ItemOperationFetching, context.REMOTES_CONTEXT_KEY, func(task gocui.Task) error {
		// Fork: retry only discovery on a rejected generic OAuth credential.
		err := forkFetchOne(self.c, task, remote.Name)
		if err != nil {
			return err
		}
		refreshOptions := types.RefreshOptions{
			Scope: []types.RefreshableView{types.BRANCHES, types.REMOTES},
		}
		if branchName != "" {
			err = self.c.Git().Branch.New(branchName, remote.Name+"/"+branchName)
			if err == nil {
				// Branch.New checks the new branch out, so HEAD moves: refresh the
				// reflog (and, via scope expansion, the commits) as well, and select
				// the newly checked-out branch and its head commit.
				refreshOptions.Scope = append(refreshOptions.Scope, types.REFLOG)
				refreshOptions.BranchSelection = types.SelectCheckedOutBranch
				refreshOptions.CommitSelection = types.SelectHeadCommit
				refreshOptions.SelectTopReflogCommit = true
				// Fork: upstream focuses the branches panel here; the fork stays where the action started.
			}
		}
		self.c.RefreshFromWorker(refreshOptions)
		return err
	})
}

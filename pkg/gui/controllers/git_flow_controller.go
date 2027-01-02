package controllers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

type GitFlowController struct {
	baseController
	*ListControllerTrait[*models.Branch]
	c *ControllerCommon
}

var _ types.IController = &GitFlowController{}

func NewGitFlowController(
	c *ControllerCommon,
) *GitFlowController {
	return &GitFlowController{
		baseController: baseController{},
		ListControllerTrait: NewListControllerTrait(
			c,
			c.Contexts().Branches,
			c.Contexts().Branches.GetSelected,
			c.Contexts().Branches.GetSelectedItems,
		),
		c: c,
	}
}

func (self *GitFlowController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	bindings := []*types.Binding{
		{
			CommandID:   "branch.git-flow-menu",
			Verb:        "git-flow-options",
			Keys:        opts.GetKeys(opts.Config.Branches.ViewGitFlowOptions),
			Handler:     self.withItem(self.handleCreateGitFlowMenu),
			Description: self.c.Tr.GitFlowOptions,
			OpensMenu:   true,
		},
	}

	return bindings
}

// Fork: the refusal says how to set git-flow up (GitFlowNotSetUp), where upstream says to enable it.
func (self *GitFlowController) handleCreateGitFlowMenu(branch *models.Branch) error {
	if !self.c.Git().Flow.GitFlowEnabled() {
		return errors.New(self.c.Tr.GitFlowNotSetUp)
	}

	startHandler := func(branchType string) func() error {
		return func() error {
			title := utils.ResolvePlaceholderString(self.c.Tr.NewGitFlowBranchPrompt, map[string]string{"branchType": branchType})

			self.c.Prompt(types.PromptOpts{
				Title: title,
				HandleConfirm: func(name string) error {
					self.c.LogAction(self.c.Tr.Actions.GitFlowStart)
					return self.c.RunSubprocessAndRefresh(
						self.c.Git().Flow.StartCmdObj(branchType, name).ReturnWithoutPrompt(nil),
					)
				},
			})

			return nil
		}
	}

	return self.c.Menu(types.CreateMenuOptions{
		Title: "git flow",
		Items: []*types.MenuItem{
			{
				// not localising here because it's one to one with the actual git flow commands
				// Fork: the branch name is marked and its quotes dropped (fork_prompt_marks.go).
				Label:     fmt.Sprintf("finish branch %s", promptmark.Branch(branch.Name)),
				CommandID: "branch.git-flow-finish",
				Verb:      "finish-git-flow",
				OnPress: func() error {
					return self.gitFlowFinishBranch(branch.Name)
				},
				DisabledReason: self.require(self.singleItemSelected())(),
			},
			{
				Label:     "start feature",
				CommandID: "branch.git-flow-start-feature",
				Verb:      "start-git-flow",
				OnPress:   startHandler("feature"),
				Keys:      menuKey('f'),
			},
			{
				Label:     "start hotfix",
				CommandID: "branch.git-flow-start-hotfix",
				Verb:      "start-git-flow",
				OnPress:   startHandler("hotfix"),
				Keys:      menuKey('h'),
			},
			{
				Label:     "start bugfix",
				CommandID: "branch.git-flow-start-bugfix",
				Verb:      "start-git-flow",
				OnPress:   startHandler("bugfix"),
				Keys:      menuKey('b'),
			},
			{
				Label:     "start release",
				CommandID: "branch.git-flow-start-release",
				Verb:      "start-git-flow",
				OnPress:   startHandler("release"),
				Keys:      menuKey('r'),
			},
		},
	})
}

func (self *GitFlowController) gitFlowFinishBranch(branchName string) error {
	cmdObj, err := self.c.Git().Flow.FinishCmdObj(branchName)
	if err != nil {
		return err
	}

	self.c.LogAction(self.c.Tr.Actions.GitFlowFinish)
	return self.c.RunSubprocessAndRefresh(cmdObj.ReturnWithoutPrompt(nil))
}

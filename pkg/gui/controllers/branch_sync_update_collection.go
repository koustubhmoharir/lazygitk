package controllers

import (
	"fmt"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// A wider review collects approvals without moving branch tips. Fetch retains
// its separate approval; only integration/ref updates wait for batch approval.
type branchSyncUpdateCollector struct {
	context       string
	acceptForward func(git_commands.BranchFastForwardPlan) error
	acceptCurrent func(git_commands.CurrentPullIntegrationPlan) error
}

func (flow *branchSyncUpdateFlow) collectionContext() string {
	if flow.collector == nil {
		return ""
	}
	return flow.collector.context
}

func (flow *branchSyncUpdateFlow) collectFastForward(plan git_commands.BranchFastForwardPlan) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	if flow.collector.acceptForward == nil {
		return utils.BugError("the fast-forward review collector is not configured (branch %q)", flow.target.source.name)
	}
	accept := flow.collector.acceptForward
	return flow.target.c.WithWaitingStatus(fmt.Sprintf(flow.target.c.Tr.BranchSyncCheckingBranch, flow.target.source.name), func(gocui.Task) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		if err := flow.target.git.Sync.CheckBranchFastForward(plan); err != nil {
			return helpers.BranchReservedRefusal(flow.target.c.HelperCommon, "fast-forward", err)
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.target.checkRepository(); err != nil {
				return err
			}
			return accept(plan)
		})
		return nil
	})
}

func (flow *branchSyncUpdateFlow) collectIntegration(plan git_commands.CurrentPullIntegrationPlan) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	if flow.collector.acceptCurrent == nil {
		return utils.BugError("the current integration review collector is not configured (branch %q)", flow.target.source.name)
	}
	accept := flow.collector.acceptCurrent
	return flow.target.c.WithWaitingStatus(fmt.Sprintf(flow.target.c.Tr.BranchSyncCheckingBranch, flow.target.source.name), func(gocui.Task) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		if _, err := flow.target.git.Sync.CurrentPullIntegrationCommand(plan); err != nil {
			return err
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.target.checkRepository(); err != nil {
				return err
			}
			return accept(plan)
		})
		return nil
	})
}

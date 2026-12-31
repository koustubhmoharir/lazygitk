package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Keep the retry inside the original worker and operation guard. Only the
// transport is repeated, never subsequent checkout, integration or callbacks.
// localBranches is the reason a fetch that can write local branches is not
// repeated; it is empty for every other operation.
func (target *branchSyncTarget) retryOAuth(task gocui.Task, remote string, push bool, failure error, localBranches string, retry func(gocui.Task) error) error {
	if failure == nil || target.checkRepository() != nil {
		return failure
	}
	ok, reason := target.git.Sync.CanRetryGenericOAuth(remote, push, failure)
	if ok && localBranches != "" {
		ok, reason = false, localBranches
	}
	if !ok {
		// An empty reason means the failure was not Git's auth message.
		if reason != "" {
			target.c.LogAction(utils.ResolvePlaceholderString(target.c.Tr.ForkAuthRetrySkipped, map[string]string{"reason": reason}))
		}
		return failure
	}
	if err := target.checkRepository(); err != nil {
		return err
	}
	message := target.c.Tr.ForkAuthRetry
	target.c.LogAction(message)
	return target.c.Helpers().AppStatus.WithWaitingStatusImpl(message, retry, task)
}

func (flow *branchSyncUpdateFlow) retryFetch(task gocui.Task, plan git_commands.BranchFetchPlan, failure error) error {
	if flow.collector != nil {
		return failure
	}
	return flow.target.retryOAuth(task, plan.Options().Remote, false, failure, "", func(task gocui.Task) error {
		cmd, err := flow.target.git.Sync.BranchFetchCommand(plan, task)
		if err != nil {
			return err
		}
		return cmd.Run()
	})
}

func forkFetchOne(c *ControllerCommon, task gocui.Task, remote string) error {
	target := newBranchSyncTarget(c, branchSyncSource{})
	sync := target.git.Sync
	failure := sync.FetchRemote(task, remote)
	if failure == nil || target.checkRepository() != nil {
		return failure
	}
	// An ordinary fetch relies on configured refspecs. Never repeat one
	// that can write directly into local branches without another review.
	localBranches := ""
	risks, err := sync.FetchRefspecRisks([]string{remote})
	if err != nil || len(risks) > 0 {
		localBranches = utils.ResolvePlaceholderString(c.Tr.ForkAuthRetryLocalBranches, map[string]string{"remote": remote})
	}
	return target.retryOAuth(task, remote, false, failure, localBranches, func(task gocui.Task) error {
		return sync.FetchRemote(task, remote)
	})
}

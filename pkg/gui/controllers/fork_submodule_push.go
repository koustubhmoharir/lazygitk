package controllers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// submodulePushMenu replaces the push of a branch that needs submodule commits
// no remote has. It deliberately offers no way to push only the parent.
func (flow *branchSyncPushFlow) submodulePushMenu(opts git_commands.BranchPushOptions, sourceOID string, submodules []git_commands.SubmodulePush) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	tr := flow.target.c.Tr
	lines := make([]string, len(submodules))
	var blocked *types.DisabledReason
	for i, submodule := range submodules {
		line, reason := flow.describeSubmodulePush(submodule)
		lines[i] = line
		if blocked == nil && reason != "" {
			blocked = &types.DisabledReason{Text: reason}
		}
	}

	items := []*types.MenuItem{{
		CommandID: "branch.push-selected.submodules-push", Verb: "push",
		Label:          fmt.Sprintf(tr.SubmodulePushThenBranch, flow.target.source.name),
		DisabledReason: blocked,
		OnPress:        func() error { return flow.pushSubmodules(opts, sourceOID, submodules) },
	}}
	for i, submodule := range submodules {
		config, found := lo.Find(flow.target.c.Model().Submodules, func(config *models.SubmoduleConfig) bool {
			return config.FullPath() == submodule.Path
		})
		if !found {
			continue
		}
		items = append(items, &types.MenuItem{
			CommandID: fmt.Sprintf("branch.push-selected.submodules-enter-%d", i), Verb: "enter",
			Label: fmt.Sprintf(tr.SubmodulePushEnter, submodule.Path),
			OnPress: func() error {
				if err := flow.target.checkRepository(); err != nil {
					return err
				}
				return flow.target.c.Helpers().Repos.EnterSubmodule(config)
			},
		})
	}
	items = append(items, &types.MenuItem{
		CommandID: "branch.push-selected.submodules-fetch", Verb: "fetch",
		Label:   tr.SubmodulePushFetch,
		OnPress: func() error { return flow.fetchSubmodules(opts, sourceOID, submodules) },
	})

	// As for the other reviews: a stacked review keeps cancelling the whole
	// collection, an ordinary one steps back to the push menu.
	closeMenu := flow.target.checkRepository
	if flow.acceptPlan == nil {
		closeMenu = flow.backToMenu
	}
	return flow.target.c.Menu(types.CreateMenuOptions{
		Title:  tr.SubmodulePushTitle,
		Prompt: flow.reviewContext + fmt.Sprintf(tr.SubmodulePushPrompt, flow.target.source.name) + "\n\n" + strings.Join(lines, "\n"),
		Items:  items,
		// A crossed-out push is not the default.
		InitialIndex: lo.Ternary(blocked == nil, 0, 1),
		OnCancel:     closeMenu,
	})
}

// describeSubmodulePush returns the submodule's line in the menu's prompt, and
// why it cannot be pushed, or "".
func (flow *branchSyncPushFlow) describeSubmodulePush(submodule git_commands.SubmodulePush) (string, string) {
	tr := flow.target.c.Tr
	commits := tr.SubmodulePushOneCommit
	if submodule.Commits != 1 {
		commits = fmt.Sprintf(tr.SubmodulePushCommits, submodule.Commits)
	}
	destination := submodule.Remote + "/" + strings.TrimPrefix(submodule.RemoteRef, "refs/heads/")
	switch submodule.Blocked {
	case git_commands.SubmodulePushNoBranch:
		return fmt.Sprintf(tr.SubmodulePushLineNoBranch, submodule.Path, commits),
			fmt.Sprintf(tr.SubmodulePushNoBranchReason, submodule.Path)
	case git_commands.SubmodulePushNoDestination:
		return fmt.Sprintf(tr.SubmodulePushLineNoDestination, submodule.Path, commits, submodule.Branch),
			fmt.Sprintf(tr.SubmodulePushNoDestinationReason, submodule.Path, submodule.Branch)
	case git_commands.SubmodulePushDiverged:
		return fmt.Sprintf(tr.SubmodulePushLineDiverged, submodule.Path, commits, submodule.Branch, destination),
			fmt.Sprintf(tr.SubmodulePushDivergedReason, submodule.Path, submodule.Branch, destination)
	case git_commands.SubmodulePushReady:
	}
	return fmt.Sprintf(tr.SubmodulePushLine, submodule.Path, commits, submodule.Branch, destination), ""
}

// pushSubmodules pushes one submodule after another and stops at the first
// failure, leaving the parent unpushed.
func (flow *branchSyncPushFlow) pushSubmodules(opts git_commands.BranchPushOptions, sourceOID string, submodules []git_commands.SubmodulePush) error {
	return flow.thenCheckAgain(types.ItemOperationPushing, flow.target.c.Tr.SubmodulePushStatus, opts, sourceOID, submodules,
		func(submodule git_commands.SubmodulePush, task gocui.Task) error {
			cmd, err := flow.target.git.Sync.SubmodulePushCommand(submodule, task)
			if err != nil {
				return err
			}
			return cmd.Run()
		})
}

func (flow *branchSyncPushFlow) fetchSubmodules(opts git_commands.BranchPushOptions, sourceOID string, submodules []git_commands.SubmodulePush) error {
	return flow.thenCheckAgain(types.ItemOperationFetching, flow.target.c.Tr.SubmodulePushFetchStatus, opts, sourceOID, submodules,
		func(submodule git_commands.SubmodulePush, task gocui.Task) error {
			return flow.target.git.Sync.SubmoduleFetchCommand(submodule.Path, task).Run()
		})
}

// thenCheckAgain runs a command in each submodule and then prepares the same
// push again, which inspects the submodules afresh.
func (flow *branchSyncPushFlow) thenCheckAgain(
	operation types.ItemOperation, status string,
	opts git_commands.BranchPushOptions, sourceOID string, submodules []git_commands.SubmodulePush,
	run func(git_commands.SubmodulePush, gocui.Task) error,
) error {
	return flow.target.withOperationThen(operation, fmt.Sprintf(status, flow.target.source.name), false, func(task gocui.Task) error {
		for _, submodule := range submodules {
			if err := flow.target.checkRepository(); err != nil {
				return err
			}
			if err := run(submodule, task); err != nil {
				return fmt.Errorf("%s: %w", submodule.Path, err)
			}
		}
		return nil
	}, func() {
		flow.target.c.OnUIThread(func() error { return flow.prepareOptions(opts, sourceOID) })
	})
}

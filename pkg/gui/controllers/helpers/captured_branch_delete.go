package helpers

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

type RemoteBranchDeleteSource struct {
	Ref, Remote string
}

type capturedBranchDeleteMode uint8

const (
	capturedDeleteLocal capturedBranchDeleteMode = iota
	capturedDeleteRemote
	capturedDeleteBoth
)

type capturedBranchDeleteFlow struct {
	repository    *capturedActionRepository
	context       git_commands.BranchActionDeleteContext
	initialLocal  git_commands.BranchActionLocalDeletePlan
	choices       []git_commands.BranchActionRemoteDeleteChoices
	choiceErrors  []error
	remoteHints   []string
	local         bool
	started       bool
	remoteTargets []git_commands.BranchActionRemoteDeleteSelection
}

type capturedBranchDeleteReview struct {
	flow       *capturedBranchDeleteFlow
	mode       capturedBranchDeleteMode
	localPlan  git_commands.BranchActionLocalDeletePlan
	remotePlan git_commands.BranchActionRemoteDeletePlan
}

func DeleteSelectedLocalBranches(c *HelperCommon, refs []string) error {
	return startCapturedBranchDelete(c, slices.Clone(refs), nil, true)
}

func DeleteSelectedRemoteBranches(c *HelperCommon, sources []RemoteBranchDeleteSource) error {
	return startCapturedBranchDelete(c, nil, slices.Clone(sources), false)
}

func startCapturedBranchDelete(c *HelperCommon, localRefs []string, sources []RemoteBranchDeleteSource, local bool) error {
	flow := &capturedBranchDeleteFlow{repository: captureActionRepository(c), local: local}
	refs := localRefs
	if !local {
		refs = make([]string, len(sources))
		flow.remoteHints = make([]string, len(sources))
		for i, source := range sources {
			refs[i], flow.remoteHints[i] = source.Ref, source.Remote
		}
	}
	if len(refs) == 0 {
		return fmt.Errorf("select at least one branch")
	}
	return c.WithWaitingStatus(checkingStatus(c, refs), func(gocui.Task) error {
		if err := flow.repository.checkRepository(); err != nil {
			return err
		}
		targets := make([]git_commands.BranchActionTarget, 0, len(refs))
		for _, ref := range refs {
			oid, err := flow.repository.git.Branch.ResolveBranchActionCommit(ref)
			if err != nil {
				return err
			}
			target, err := flow.repository.git.Branch.PrepareBranchActionTarget(ref, oid)
			if err != nil {
				return err
			}
			targets = append(targets, target)
		}
		var err error
		flow.context, err = flow.repository.git.Branch.PrepareBranchActionDeleteContext(targets)
		if err != nil {
			return err
		}
		flow.choices = make([]git_commands.BranchActionRemoteDeleteChoices, len(targets))
		flow.choiceErrors = make([]error, len(targets))
		if local {
			flow.remoteHints = make([]string, len(targets))
			flow.initialLocal, err = flow.repository.git.Branch.PrepareBranchActionLocalDelete(targets, nil)
			if err != nil {
				return err
			}
			for i, target := range targets {
				flow.choices[i], flow.choiceErrors[i] = flow.repository.git.Sync.InspectBranchActionLocalDeleteUpstreams(target)
				flow.remoteHints[i] = flow.choices[i].Remote()
			}
		} else {
			for i, target := range targets {
				flow.choices[i], flow.choiceErrors[i] = flow.repository.git.Sync.InspectBranchActionRemoteDeleteChoices(target, flow.remoteHints[i])
			}
		}
		if err := flow.checkNative(); err != nil {
			return err
		}
		c.OnUIThread(flow.menu)
		return nil
	})
}

// checkingStatus is the waiting status while the selected branches are inspected.
func checkingStatus(c *HelperCommon, refs []string) string {
	if len(refs) == 1 {
		return fmt.Sprintf(c.Tr.BranchActionDeleteChecking, ShortBranchName(refs[0]))
	}
	return fmt.Sprintf(c.Tr.BranchActionDeleteCheckingMany, len(refs))
}

func (flow *capturedBranchDeleteFlow) check() error {
	if err := flow.repository.checkRepository(); err != nil {
		return err
	}
	if flow.started {
		return git_commands.ErrBranchActionChanged
	}
	return nil
}

func (flow *capturedBranchDeleteFlow) checkNative() error {
	if err := flow.check(); err != nil {
		return err
	}
	return flow.repository.git.Branch.CheckBranchActionDeleteContext(flow.context)
}

// menu is shown for local branches. Server branches have no menu: they go
// straight to the remote choice.
func (flow *capturedBranchDeleteFlow) menu() error {
	if err := flow.check(); err != nil {
		return err
	}
	if !flow.local {
		return flow.choose(capturedDeleteRemote)
	}
	c := flow.repository.c
	many := len(flow.context.Targets()) > 1
	localDisabled := flow.localReservationReason()
	remoteDisabled := flow.remoteReason()
	items := []*types.MenuItem{
		{CommandID: "branch.delete-local", Verb: "delete", Label: lo.Ternary(many, c.Tr.DeleteLocalBranches, c.Tr.DeleteLocalBranch), Keys: menuKey('c'), DisabledReason: localDisabled, OnPress: func() error { return flow.choose(capturedDeleteLocal) }},
		{CommandID: "remote-branch.delete", Verb: "delete", Label: flow.remoteLabel(), Keys: menuKey('r'), DisabledReason: remoteDisabled, OnPress: func() error { return flow.choose(capturedDeleteRemote) }},
		{CommandID: "branch.delete-local-and-remote", Verb: "delete", Label: lo.Ternary(many, c.Tr.DeleteLocalAndRemoteBranches, c.Tr.DeleteLocalAndRemoteBranch), Keys: menuKey('b'), DisabledReason: combineDisabled(localDisabled, remoteDisabled), OnPress: func() error { return flow.choose(capturedDeleteBoth) }},
	}
	return c.Menu(types.CreateMenuOptions{Title: flow.menuTitle(), Prompt: flow.menuPrompt(), Items: items, OnCancel: flow.check})
}

func (flow *capturedBranchDeleteFlow) choose(mode capturedBranchDeleteMode) error {
	if err := flow.check(); err != nil {
		return err
	}
	if mode != capturedDeleteRemote {
		if text := flow.localReservation(flow.initialLocal.Sources()); text != "" {
			return errors.New(text)
		}
	}
	if mode == capturedDeleteLocal {
		return flow.prepareLocal(mode)
	}
	if len(flow.context.Remotes()) == 0 {
		return errors.New(flow.noRemoteText())
	}
	return flow.chooseRemote(mode, 0)
}

func (flow *capturedBranchDeleteFlow) prepareLocal(mode capturedBranchDeleteMode) error {
	c := flow.repository.c
	return c.WithWaitingStatus(checkingStatus(c, flow.refs()), func(gocui.Task) error {
		if err := flow.checkNative(); err != nil {
			return err
		}
		plan, err := flow.repository.git.Branch.PrepareBranchActionLocalDelete(flow.context.Targets(), nil)
		if err != nil {
			return err
		}
		if text := flow.localReservation(plan.Sources()); text != "" {
			return errors.New(text)
		}
		review := &capturedBranchDeleteReview{flow: flow, mode: mode, localPlan: plan}
		c.OnUIThread(func() error {
			if err := review.check(); err != nil {
				return err
			}
			if plan.Unreachable() == 0 {
				return review.execute()
			}
			c.Confirm(types.ConfirmOpts{Title: flow.deleteTitle(mode), Prompt: flow.localPrompt(plan), HandleClose: flow.check, HandleConfirm: func() error {
				if err := review.check(); err != nil {
					return err
				}
				review.localPlan = review.localPlan.WithForceApproved()
				return review.execute()
			}})
			return nil
		})
		return nil
	})
}

// refs are the refs that were selected, for the waiting status.
func (flow *capturedBranchDeleteFlow) refs() []string {
	return lo.Map(flow.context.Targets(), func(target git_commands.BranchActionTarget, _ int) string {
		return target.SourceRef()
	})
}

func (review *capturedBranchDeleteReview) check() error {
	return review.flow.check()
}

// chooseRemote picks the remote branch of each selected branch in turn. A
// branch that tracks several branches is asked about.
func (flow *capturedBranchDeleteFlow) chooseRemote(mode capturedBranchDeleteMode, index int) error {
	if err := flow.check(); err != nil {
		return err
	}
	if index >= len(flow.context.Targets()) {
		return flow.prepareRemote(mode)
	}
	if index == 0 {
		flow.remoteTargets = make([]git_commands.BranchActionRemoteDeleteSelection, len(flow.context.Targets()))
	}
	target := flow.context.Targets()[index]
	if flow.untracked(index) {
		return fmt.Errorf(flow.repository.c.Tr.BranchActionDeleteNoTracking, ShortBranchName(target.SourceRef()))
	}
	if err := flow.choiceErrors[index]; err != nil {
		return errors.New(flow.inspectionProblem(index, err))
	}
	choices := flow.choices[index]
	refs := choices.Refs()
	if len(refs) == 1 && strings.HasPrefix(refs[0], "refs/heads/") {
		flow.remoteTargets[index] = git_commands.BranchActionRemoteDeleteSelection{Target: target, Remote: choices.Remote(), RemoteRef: refs[0]}
		return flow.chooseRemote(mode, index+1)
	}
	c := flow.repository.c
	items := make([]*types.MenuItem, 0, len(refs)+1)
	items = append(items, &types.MenuItem{CommandID: "branch.delete.cancel-remote-ref", Verb: "cancel", Label: c.Tr.Cancel, OnPress: flow.check})
	for _, ref := range refs {
		branch := strings.HasPrefix(ref, "refs/heads/")
		var disabled *types.DisabledReason
		if !branch {
			disabled = &types.DisabledReason{Text: c.Tr.BranchActionDeleteNotBranch}
		}
		items = append(items, &types.MenuItem{CommandID: "branch.delete.choose-remote-ref", Verb: "choose", Label: ref, DisabledReason: disabled, OpensMenu: true, OnPress: func() error {
			if err := flow.check(); err != nil {
				return err
			}
			flow.remoteTargets[index] = git_commands.BranchActionRemoteDeleteSelection{Target: target, Remote: choices.Remote(), RemoteRef: ref}
			return flow.chooseRemote(mode, index+1)
		}})
	}
	return c.Menu(types.CreateMenuOptions{Title: fmt.Sprintf(c.Tr.BranchActionDeleteChooseRemoteRef, ShortBranchName(target.SourceRef())), Items: items, HideCancel: true, OnCancel: flow.check})
}

func (flow *capturedBranchDeleteFlow) prepareRemote(mode capturedBranchDeleteMode) error {
	c := flow.repository.c
	return c.WithWaitingStatus(checkingStatus(c, flow.refs()), func(gocui.Task) error {
		if err := flow.checkNative(); err != nil {
			return err
		}
		for i, choices := range flow.choices {
			if flow.choiceErrors[i] == nil && choices.Remote() != "." {
				if err := flow.repository.git.Sync.CheckBranchActionRemoteDeleteChoices(choices); err != nil {
					return err
				}
			}
		}
		remotePlan, err := flow.repository.git.Sync.PrepareBranchActionRemoteDelete(flow.remoteTargets)
		if err != nil {
			return err
		}
		var localPlan git_commands.BranchActionLocalDeletePlan
		if mode == capturedDeleteBoth {
			localPlan, err = flow.repository.git.Branch.PrepareBranchActionLocalDelete(flow.context.Targets(), remotePlan.TrackingRefs())
			if err != nil {
				return err
			}
			if text := flow.localReservation(localPlan.Sources()); text != "" {
				return errors.New(text)
			}
			// The number shown covers the local and the remote branches together.
			if remotePlan, err = remotePlan.WithLocalDeletion(localPlan); err != nil {
				return err
			}
		}
		review := &capturedBranchDeleteReview{flow: flow, mode: mode, localPlan: localPlan, remotePlan: remotePlan}
		c.OnUIThread(func() error {
			if err := review.check(); err != nil {
				return err
			}
			c.Confirm(types.ConfirmOpts{Title: flow.deleteTitle(mode), Prompt: flow.remotePrompt(mode, remotePlan), HandleClose: flow.check, HandleConfirm: func() error {
				if err := review.check(); err != nil {
					return err
				}
				review.remotePlan = review.remotePlan.WithDeletionApproved()
				// The local step needs approval for its own commits. They are part of
				// the combined count the user just approved.
				if review.localPlan.Unreachable() > 0 {
					review.localPlan = review.localPlan.WithForceApproved()
				}
				return review.execute()
			}})
			return nil
		})
		return nil
	})
}

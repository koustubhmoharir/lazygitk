package controllers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// branchUpstreamFlow changes the tracking branch of one captured branch in one
// captured repository. The typed name or the chosen remote branch is resolved
// on the worker against Git's refs, and the change runs at once: it is not
// asked for again. Stopping tracking runs at once too.
type branchUpstreamFlow struct {
	target *branchSyncTarget
}

// Capture repository identity when the upstream-options menu is created, not
// when one of its later callbacks is invoked.
func newBranchUpstreamFlow(c *ControllerCommon, name string) *branchUpstreamFlow {
	target := newBranchSyncTarget(c, branchSyncSource{name: name, selected: true})
	target.action = branchSyncActionTrack
	return &branchUpstreamFlow{target: target}
}

// set asks which branch to track. The input starts from the present tracking
// branch and is suggested from the remote and local branches.
func (flow *branchUpstreamFlow) set() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	return flow.target.inspect(func(info git_commands.BranchSyncInfo) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		initial := ""
		if info.UpstreamTrackingRef != "" {
			initial = helpers.ShortBranchName(info.UpstreamTrackingRef)
		}
		flow.target.c.Prompt(types.PromptOpts{
			Title:               fmt.Sprintf(flow.target.c.Tr.BranchUpstreamRefPrompt, info.Name),
			InitialContent:      initial,
			PreserveWhitespace:  true,
			AllowEmptyInput:     true,
			AllowEditSuggestion: true,
			FindSuggestionsFunc: helpers.NewSuggestionsHelper(flow.target.c.HelperCommon).GetTrackingBranchSuggestionsFunc(info.Name),
			HandleClose:         flow.target.checkRepository,
			HandleConfirm: func(input string) error {
				if err := flow.target.checkRepository(); err != nil {
					return err
				}
				input = strings.TrimSpace(input)
				if input == "" {
					return errors.New(flow.target.c.Tr.BranchTrackingEmpty)
				}
				return flow.run(info.Name, info.OID, func(sync *git_commands.SyncCommands) (git_commands.BranchUpstreamOptions, error) {
					ref, err := sync.ResolveTrackingTarget(info.Name, input)
					return git_commands.BranchUpstreamOptions{TrackingRef: ref}, err
				})
			},
		})
		return nil
	})
}

// unset stops tracking, for a configured tracking branch that exists here or not.
func (flow *branchUpstreamFlow) unset() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	return flow.target.inspect(func(info git_commands.BranchSyncInfo) error {
		return flow.run(info.Name, info.OID, func(*git_commands.SyncCommands) (git_commands.BranchUpstreamOptions, error) {
			return git_commands.BranchUpstreamOptions{Unset: true}, nil
		})
	})
}

// run resolves the change, prepares it against the captured commit and runs it,
// all on the worker. Git's refs are checked again when the change is prepared.
func (flow *branchUpstreamFlow) run(name, sourceOID string, resolve func(*git_commands.SyncCommands) (git_commands.BranchUpstreamOptions, error)) error {
	target := flow.target
	if err := target.checkRepository(); err != nil {
		return err
	}
	return target.c.WithWaitingStatus(fmt.Sprintf(target.c.Tr.BranchUpstreamStatus, name), func(gocui.Task) (runErr error) {
		// Once Git has run, the change may have been made, so a switch to another repository
		// is no reason to say that it was not.
		ran := false
		defer func() {
			if target.c.Git() == target.git && target.c.State().GetRepoGeneration() == target.generation {
				target.c.RefreshFromWorker(types.RefreshOptions{Scope: []types.RefreshableView{types.BRANCHES, types.COMMITS}})
			} else if !ran {
				runErr = errors.Join(runErr, target.checkRepository())
			}
		}()
		if err := target.checkRepository(); err != nil {
			return err
		}
		opts, err := resolve(target.git.Sync)
		if err != nil {
			return trackingMessageError(target.c, name, err)
		}
		if err := target.checkRepository(); err != nil {
			return err
		}
		plan, err := target.git.Sync.PrepareBranchUpstream(name, sourceOID, opts)
		if err != nil {
			return trackingMessageError(target.c, name, err)
		}
		if err := target.checkRepository(); err != nil {
			return err
		}
		cmd, err := target.git.Sync.BranchUpstreamCommand(plan)
		if err != nil {
			return trackingMessageError(target.c, name, err)
		}
		if err := target.checkRepository(); err != nil {
			return err
		}
		ran = true
		if err := cmd.Run(); err != nil {
			return err
		}
		message := fmt.Sprintf(target.c.Tr.BranchTrackingNowNone, name)
		if !plan.Unset() {
			message = fmt.Sprintf(target.c.Tr.BranchTrackingNowTracks, name, helpers.ShortBranchName(plan.TrackingRef()))
		}
		target.c.OnUIThread(func() error {
			target.c.Toast(message)
			return nil
		})
		return nil
	})
}

// trackingWithoutCopy describes a configured tracking branch that no ref of this repository
// stands for, such as one of a remote given by its URL, without naming the branch that tracks
// it. It is "" for any other branch. It runs Git, so it is called on a worker.
func trackingWithoutCopy(target *branchSyncTarget, info git_commands.BranchSyncInfo) (string, error) {
	if info.UpstreamTrackingRef != "" {
		return "", nil
	}
	remote, ref, err := target.git.Sync.ConfiguredTracking(info.Name)
	if err != nil || remote == "" {
		return "", err
	}
	if strings.ContainsAny(remote, ":/\\") {
		remote = safeBranchSyncURL(remote)
	}
	return fmt.Sprintf(target.c.Tr.BranchTrackingNoCopy, helpers.ShortBranchName(ref), remote), nil
}

// trackingMessageError turns the errors about a tracking change into their
// wording. Other errors, such as Git's own, are returned as they are.
func trackingMessageError(c *ControllerCommon, name string, err error) error {
	if errors.Is(err, git_commands.ErrBranchUpstreamAmbiguous) {
		return fmt.Errorf(c.Tr.BranchTrackingAmbiguous, name)
	}
	var trackingErr *git_commands.TrackingTargetError
	if !errors.As(err, &trackingErr) {
		return err
	}
	shown := trackingErr.Name
	if shown == "" {
		shown = helpers.ShortBranchName(trackingErr.Ref)
	}
	switch trackingErr.Kind {
	case git_commands.TrackingTargetNotFound:
		return fmt.Errorf(c.Tr.BranchTrackingNotFound, shown)
	case git_commands.TrackingTargetBoth:
		return fmt.Errorf(c.Tr.BranchTrackingBoth, shown)
	case git_commands.TrackingTargetItself:
		return errors.New(c.Tr.BranchTrackingItself)
	case git_commands.TrackingTargetSymbolic:
		return fmt.Errorf(c.Tr.BranchTrackingSymbolic, shown)
	case git_commands.TrackingTargetNotCommit:
		return fmt.Errorf(c.Tr.BranchTrackingNotCommit, shown)
	case git_commands.TrackingTargetNoTracking:
		return fmt.Errorf(c.Tr.BranchTrackingNoneReason, name)
	}
	return err
}

// trackingCheckedOut returns the checked-out branch that a remote branch would be
// tracked by, or why there is none.
func trackingCheckedOut(c *ControllerCommon) (*models.Branch, *types.DisabledReason) {
	// The checked-out branch is the first branch in the model, as in RefsHelper.GetCheckedOutRef.
	var current *models.Branch
	if branches := c.Model().Branches; len(branches) > 0 {
		current = branches[0]
	}
	if current == nil || current.DetachedHead {
		return nil, &types.DisabledReason{Text: c.Tr.BranchTrackingDetached}
	}
	return current, nil
}

// trackRemoteBranch makes the checked-out branch track the selected remote branch.
// It asks once, unless the branch already tracks it. The question names the
// tracking branch that is replaced, if there is one.
func trackRemoteBranch(c *ControllerCommon, selected *models.RemoteBranch) error {
	current, reason := trackingCheckedOut(c)
	if reason != nil {
		return errors.New(reason.Text)
	}
	flow := newBranchUpstreamFlow(c, current.Name)
	target := flow.target
	remoteRef := selected.FullRefName()
	return target.inspect(func(info git_commands.BranchSyncInfo) error {
		if err := target.checkRepository(); err != nil {
			return err
		}
		if info.UpstreamTrackingRef == remoteRef {
			c.Toast(fmt.Sprintf(c.Tr.BranchTrackingAlready, info.Name, helpers.ShortBranchName(remoteRef)))
			return nil
		}
		question := fmt.Sprintf(c.Tr.BranchTrackingRemoteQuestion, info.Name, promptmark.RefAs(remoteRef, selected.RefName()))
		if info.UpstreamTrackingRef != "" {
			question += "\n\n" + fmt.Sprintf(c.Tr.BranchTrackingRemoteOther, promptmark.RefAs(info.UpstreamTrackingRef, helpers.ShortBranchName(info.UpstreamTrackingRef)))
		}
		c.Confirm(types.ConfirmOpts{
			Title:  c.Tr.SetUpstreamTitle,
			Prompt: question,
			HandleConfirm: func() error {
				c.LogAction(c.Tr.Actions.SetBranchUpstream)
				return flow.run(info.Name, info.OID, func(*git_commands.SyncCommands) (git_commands.BranchUpstreamOptions, error) {
					return git_commands.BranchUpstreamOptions{TrackingRef: remoteRef}, nil
				})
			},
			HandleClose: target.checkRepository,
		})
		return nil
	})
}

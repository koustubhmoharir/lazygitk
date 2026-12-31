package controllers

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

type branchSyncPushFlow struct {
	target *branchSyncTarget
	info   git_commands.BranchSyncInfo
	opts   git_commands.BranchPushOptions
	plan   *git_commands.BranchPushPlan
	// Stack review collects validated plans before any network push. Nil keeps
	// the ordinary one-branch execution path.
	acceptPlan    func(git_commands.BranchPushPlan) error
	reviewContext string
}

func (self *SyncController) pushBranchSource(source branchSyncSource) error {
	target := newBranchSyncTarget(self.c, source)
	target.action = branchSyncActionPush
	return target.inspect(func(info git_commands.BranchSyncInfo) error {
		flow := newBranchSyncPushFlow(target, info)
		// Fork scope: pushing is one branch only. Wider-stack push preparation
		// remains deferred and must not be offered by the ordinary push menu.
		return flow.menu()
	})
}

func newBranchSyncPushFlow(target *branchSyncTarget, info git_commands.BranchSyncInfo) *branchSyncPushFlow {
	flow := &branchSyncPushFlow{target: target, info: info}
	flow.opts = git_commands.BranchPushOptions{Remote: info.PushRemote, DestinationRef: info.PushRef, RequireCurrent: !target.source.selected}
	if looksLikeBranchSyncRemoteURL(flow.opts.Remote) {
		flow.opts.Remote = ""
	} else if flow.opts.Remote == "" && info.SoleRemote != "" {
		// Fork (roadmap 20): with no push remote and a single configured remote,
		// start with that remote so Push this branch needs no prompt. The menu
		// summary names it, and Choose remote still lists the remotes.
		flow.opts.Remote = info.SoleRemote
	}
	if !strings.HasPrefix(flow.opts.DestinationRef, "refs/heads/") || flow.opts.DestinationRef == "refs/heads/" {
		flow.opts.DestinationRef = "refs/heads/" + info.Name
	}
	// Fork: a branch with no tracking configuration starts with Set upstream on,
	// so the push records its destination as the upstream. A branch whose
	// tracking config exists, even for a remote that is no longer configured,
	// starts off, so existing tracking is never replaced by default. A
	// configured push remote (branch.<name>.pushRemote or remote.pushDefault)
	// means a triangular workflow: pull from one place, push to another. Setting
	// upstream on push would make the branch track its push destination, so it
	// starts off and stays a visible toggle. The raw PushRemote counts here, not
	// flow.opts.Remote, which SoleRemote may have filled in.
	flow.opts.SetUpstream = !info.HasTrackingConfig && info.PushRemote == ""
	return flow
}

func looksLikeBranchSyncRemoteURL(remote string) bool {
	return strings.Contains(remote, ":")
}

func (flow *branchSyncPushFlow) menu() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	return flow.target.c.WithWaitingStatus(flow.menuStatus(), func(gocui.Task) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		// A failed query leaves the plain push enabled: pressing it prepares
		// the push, which reports the same error, and the menu stays reachable
		// so the remote or destination can still be changed.
		trackingRef, diverged, err := flow.target.git.Sync.BranchPushDestinationDiverged(flow.info.OID, flow.opts.Remote, flow.opts.DestinationRef)
		diverged = diverged && err == nil
		flow.target.c.OnUIThread(func() error {
			if err := flow.target.checkRepository(); err != nil {
				return err
			}
			var divergedReason *types.DisabledReason
			if diverged {
				divergedReason = &types.DisabledReason{Text: flow.divergedText(strings.TrimPrefix(trackingRef, "refs/remotes/"))}
			}
			return flow.showMenu(divergedReason)
		})
		return nil
	})
}

// tracksDestination reports whether the branch tracks the branch that it is pushed to. Only then does
// updating it bring in the commits that a push is missing.
func (flow *branchSyncPushFlow) tracksDestination(opts git_commands.BranchPushOptions) bool {
	return flow.info.UpstreamRemote == opts.Remote && flow.info.UpstreamRef == opts.DestinationRef
}

// divergedText says why a plain push to a remote branch with other commits is not offered.
func (flow *branchSyncPushFlow) divergedText(remoteBranch string) string {
	tr, name := flow.target.c.Tr, flow.info.Name
	if flow.tracksDestination(flow.opts) {
		return fmt.Sprintf(tr.BranchSyncPushDiverged, remoteBranch, name, name)
	}
	return fmt.Sprintf(tr.BranchSyncPushDivergedUntracked, remoteBranch, name)
}

// menuStatus says what the menu is doing while it checks the destination. Without
// a remote there is no comparison, so it says what the menu reads.
func (flow *branchSyncPushFlow) menuStatus() string {
	tr := flow.target.c.Tr
	if flow.opts.Remote == "" {
		return fmt.Sprintf(tr.BranchSyncReadingTracking, flow.info.Name)
	}
	return fmt.Sprintf(tr.BranchSyncComparingDestination, flow.info.Name, flow.opts.Remote, destinationName(flow.opts.DestinationRef))
}

// destinationName is the destination branch without its refs/heads/ prefix.
func destinationName(ref string) string {
	return strings.TrimPrefix(ref, "refs/heads/")
}

// showMenu builds the push menu. A non-nil divergedReason disables the plain
// push, because the destination has commits that only force-with-lease may
// replace. Force stays enabled so the reviewed lease path remains available.
func (flow *branchSyncPushFlow) showMenu(divergedReason *types.DisabledReason) error {
	tr := flow.target.c.Tr
	executeLabel := tr.BranchSyncPushThisBranch
	if flow.acceptPlan != nil {
		executeLabel = tr.BranchSyncStackPreparePush
	}
	items := []*types.MenuItem{
		{CommandID: "branch.push-selected.execute", Verb: "push", Label: executeLabel, DisabledReason: divergedReason, OnPress: func() error {
			if flow.opts.Remote == "" {
				return flow.promptRemote(false)
			}
			return flow.prepare(false)
		}},
		{CommandID: "branch.push-selected.remote", Verb: "configure-push", Label: tr.BranchSyncChooseRemote, OpensMenu: true, OnPress: func() error { return flow.promptRemote(false) }},
		{CommandID: "branch.push-selected.destination", Verb: "configure-push", Label: tr.BranchSyncChooseDestination, OpensMenu: true, OnPress: flow.promptDestination},
		{CommandID: "branch.push-selected.set-upstream", Verb: "configure-push", Label: tr.BranchSyncSetUpstream, Widget: types.MakeMenuCheckBox(flow.opts.SetUpstream), OnPress: func() error { flow.opts.SetUpstream = !flow.opts.SetUpstream; return flow.menu() }},
		{CommandID: "branch.push-selected.force-with-lease", Verb: "push", Label: tr.BranchSyncForceLease, OpensMenu: true, OnPress: flow.beginForce},
	}
	return flow.target.c.Menu(types.CreateMenuOptions{Title: tr.BranchSyncPushMenu, Prompt: flow.reviewContext + flow.menuSummary(), Items: items, OnCancel: flow.target.checkRepository})
}

func (flow *branchSyncPushFlow) menuSummary() string {
	remote, destination := flow.opts.Remote, flow.opts.DestinationRef
	if remote == "" {
		remote = flow.target.c.Tr.BranchSyncChooseRemote
	}
	return fmt.Sprintf(flow.target.c.Tr.BranchSyncPushSummary, flow.info.Name, utils.ShortHash(flow.info.OID), remote, destinationName(destination))
}

// Fork: Escape on a prompt or review opened from the push menu steps back to
// that menu instead of cancelling the whole flow. Prompts write options only on
// confirm, so the reopened menu shows the unchanged options. The menu's own
// Escape still cancels.
func (flow *branchSyncPushFlow) backToMenu() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	return flow.menu()
}

func (flow *branchSyncPushFlow) promptRemote(forceContinuation bool) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	return forkRemotePicker(flow.target.c, flow.target.c.Tr.BranchSyncChooseRemote, flow.opts.Remote, false, flow.backToMenu, func(remote string) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		flow.opts.Remote = remote
		flow.opts.LeaseRef = ""
		if forceContinuation {
			return flow.prepare(true)
		}
		// Choosing a remote changes the destination shown for review. Only Push submits it.
		return flow.menu()
	})
}

func (flow *branchSyncPushFlow) promptDestination() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	initial := strings.TrimPrefix(flow.opts.DestinationRef, "refs/heads/")
	flow.target.c.Prompt(types.PromptOpts{Title: flow.target.c.Tr.BranchSyncDestinationPrompt, InitialContent: initial, PreserveWhitespace: true, AllowEditSuggestion: true, HandleClose: flow.backToMenu, HandleConfirm: func(value string) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		if strings.HasPrefix(value, "refs/heads/") {
			flow.opts.DestinationRef = value
		} else {
			flow.opts.DestinationRef = "refs/heads/" + value
		}
		flow.opts.LeaseRef = ""
		return flow.prepare(false)
	}})
	return nil
}

func (flow *branchSyncPushFlow) prepare(force bool) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	opts := flow.opts
	opts.ForceWithLease = force
	if !force {
		opts.LeaseRef = ""
	}
	return flow.prepareOptions(opts, flow.info.OID)
}

func (flow *branchSyncPushFlow) prepareOptions(opts git_commands.BranchPushOptions, sourceOID string) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	return flow.target.c.WithWaitingStatus(fmt.Sprintf(flow.target.c.Tr.BranchSyncPreparingPush, flow.target.source.name), func(gocui.Task) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		// Fork: every push route prepares here, so none of them gets past
		// submodule commits that are on no remote (fork_submodule_push.go).
		submodules, err := flow.target.git.Sync.InspectSubmodulePush(sourceOID, opts.Remote)
		if err != nil {
			return err
		}
		if len(submodules) > 0 {
			flow.target.c.OnUIThread(func() error { return flow.submodulePushMenu(opts, sourceOID, submodules) })
			return nil
		}
		plan, err := flow.target.git.Sync.PrepareBranchPush(flow.target.source.name, sourceOID, opts)
		if errors.Is(err, git_commands.ErrBranchPushUpstreamAmbiguous) {
			flow.target.c.OnUIThread(func() error { return flow.reviewAmbiguousUpstream(opts, sourceOID) })
			return nil
		}
		if errors.Is(err, git_commands.ErrBranchPushDiverged) {
			// The menu shows the reason on Push this branch, so reopen it
			// rather than reporting an error for a state it already explains.
			flow.target.c.OnUIThread(func() error { return flow.menu() })
			return nil
		}
		if errors.Is(err, git_commands.ErrBranchSyncChanged) {
			flow.target.c.OnUIThread(func() error {
				return flow.target.inspect(func(fresh git_commands.BranchSyncInfo) error {
					flow.info = fresh
					flow.opts.LeaseRef = ""
					return flow.menu()
				})
			})
			return nil
		}
		if errors.Is(err, git_commands.ErrBranchPushLeaseChoice) {
			flow.target.c.OnUIThread(func() error { return flow.promptLease(opts, sourceOID) })
			return nil
		}
		if err != nil {
			return err
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.target.checkRepository(); err != nil {
				return err
			}
			flow.plan = &plan
			return flow.review()
		})
		return nil
	})
}

// Refusing a tracking write is not permission to push. The alternative drops
// only SetUpstream and prepares another plan for a new, explicit review.
func (flow *branchSyncPushFlow) reviewAmbiguousUpstream(opts git_commands.BranchPushOptions, sourceOID string) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	return flow.target.c.Menu(types.CreateMenuOptions{
		Title: flow.target.c.Tr.BranchSyncUpstreamAmbiguousTitle,
		Prompt: fmt.Sprintf(flow.target.c.Tr.BranchSyncUpstreamAmbiguousPrompt,
			flow.target.source.name, opts.Remote, destinationName(opts.DestinationRef)),
		HideCancel: true,
		OnCancel:   flow.target.checkRepository,
		Items: []*types.MenuItem{
			{CommandID: "branch.push-selected.without-upstream", Verb: "configure-push", Label: flow.target.c.Tr.BranchSyncPushWithoutTracking, OpensMenu: true, OnPress: func() error {
				if err := flow.target.checkRepository(); err != nil {
					return err
				}
				opts.SetUpstream = false
				flow.opts.SetUpstream = false
				return flow.prepareOptions(opts, sourceOID)
			}},
			{CommandID: "branch.push-selected.upstream-cancel", Verb: "cancel", Label: flow.target.c.Tr.Cancel, OnPress: flow.target.checkRepository},
		},
	})
}

func (flow *branchSyncPushFlow) review() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	plan := *flow.plan
	opts := plan.Options()
	title := flow.target.c.Tr.BranchSyncReviewTitle
	prompt := flow.planReviewPrompt(plan)
	if opts.ForceWithLease {
		title = flow.target.c.Tr.BranchSyncLeaseConfirmTitle
		return flow.target.c.Menu(types.CreateMenuOptions{Title: title, Prompt: prompt, HideCancel: true, Items: []*types.MenuItem{
			{CommandID: "branch.push-selected.force-confirm", Verb: "push", Label: flow.target.c.Tr.BranchSyncForceConfirm, OnPress: func() error {
				if err := flow.target.checkRepository(); err != nil {
					return err
				}
				return flow.execute(plan)
			}},
			{CommandID: "branch.push-selected.force-cancel", Verb: "cancel", Label: flow.target.c.Tr.Cancel, OnPress: func() error {
				if err := flow.target.checkRepository(); err != nil {
					return err
				}
				flow.opts.LeaseRef = ""
				return nil
			}},
		}})
	}
	// Fork (roadmap 11): for an ordinary push the push menu's summary is the
	// review, so the "Push this branch" choice pushes without a second
	// confirmation. A confirmation remains when the stacked-push collection
	// flow needs it, or when setting upstream would replace different tracking.
	if flow.acceptPlan == nil && !branchPushReplacesTracking(plan) {
		return flow.execute(plan)
	}
	// Fork: a stacked review keeps cancelling the whole collection on Escape;
	// an ordinary review steps back to the push menu.
	closeReview := flow.target.checkRepository
	if flow.acceptPlan == nil {
		closeReview = flow.backToMenu
	}
	flow.target.c.Confirm(types.ConfirmOpts{Title: title, Prompt: prompt, HandleConfirm: func() error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		return flow.execute(plan)
	}, HandleClose: closeReview})
	return nil
}

// branchPushReplacesTracking reports whether setting upstream would replace
// existing tracking that is not exactly the new remote and destination.
func branchPushReplacesTracking(plan git_commands.BranchPushPlan) bool {
	opts := plan.Options()
	if !opts.SetUpstream {
		return false
	}
	previousMerges := plan.PreviousMergeRefs()
	if plan.PreviousRemote() == "" && len(previousMerges) == 0 {
		return false
	}
	sameMerge := len(previousMerges) == 1 && previousMerges[0] == opts.DestinationRef
	return plan.PreviousRemote() != opts.Remote || !sameMerge
}

func (flow *branchSyncPushFlow) beginForce() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	if flow.opts.Remote == "" {
		return flow.promptRemote(true)
	}
	return flow.prepare(true)
}

func (flow *branchSyncPushFlow) promptLease(opts git_commands.BranchPushOptions, sourceOID string) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	flow.target.c.Prompt(types.PromptOpts{Title: fmt.Sprintf(flow.target.c.Tr.BranchSyncLeasePrompt, opts.Remote, destinationName(opts.DestinationRef)), InitialContent: opts.LeaseRef, PreserveWhitespace: true, AllowEditSuggestion: true, HandleClose: flow.backToMenu, HandleConfirm: func(ref string) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		opts.LeaseRef = ref
		return flow.prepareOptions(opts, sourceOID)
	}})
	return nil
}

func (flow *branchSyncPushFlow) execute(plan git_commands.BranchPushPlan) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	run := func(task gocui.Task) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		cmd, err := flow.target.git.Sync.BranchPushCommand(plan, task)
		if errors.Is(err, git_commands.ErrBranchPushUpstreamAmbiguous) {
			opts := plan.Options()
			if opts.ForceWithLease {
				// Preserve the reference the user actually reviewed, including an
				// automatically resolved lease; the new review reads its fresh tip.
				opts.LeaseRef = plan.LeaseRef()
			}
			flow.target.c.OnUIThread(func() error { return flow.reviewAmbiguousUpstream(opts, plan.SourceOID()) })
			return nil
		}
		if errors.Is(err, git_commands.ErrBranchSyncChanged) {
			if flow.acceptPlan != nil {
				// A wider review is tied to its captured member tips. Do not
				// silently substitute another snapshot partway through it.
				return err
			}
			flow.target.c.OnUIThread(func() error {
				return flow.target.inspect(func(info git_commands.BranchSyncInfo) error {
					flow.info = info
					flow.opts.LeaseRef = ""
					return flow.menu()
				})
			})
			return nil
		}
		if errors.Is(err, git_commands.ErrBranchPushMultipleURLs) {
			urls := plan.ConfiguredPushURLs()
			redacted := make([]string, len(urls))
			for i, raw := range urls {
				redacted[i] = safeBranchSyncURL(raw)
			}
			flow.target.c.OnUIThread(func() error {
				if err := flow.target.checkRepository(); err != nil {
					return err
				}
				// The approval is selected by default, with Cancel beside it; the
				// destination rows only display the redacted URLs.
				approveLabel := flow.target.c.Tr.BranchSyncApproveMultipleURLs
				if plan.Options().ForceWithLease {
					approveLabel = flow.target.c.Tr.BranchSyncForceApproveMultipleURLs
				}
				items := []*types.MenuItem{
					{CommandID: "branch.push-selected.multiple-urls-approve", Verb: "push", Label: approveLabel, OnPress: func() error {
						if err := flow.target.checkRepository(); err != nil {
							return err
						}
						return flow.execute(plan.WithMultipleURLsApproved())
					}},
					{CommandID: "branch.push-selected.multiple-urls-cancel", Verb: "cancel", Label: flow.target.c.Tr.Cancel, OnPress: flow.target.checkRepository},
				}
				for i, display := range redacted {
					items = append(items, &types.MenuItem{CommandID: fmt.Sprintf("branch.push-selected.destination-%d", i), Verb: "push-destination", Label: display, OnPress: func() error { return nil }})
				}
				return flow.target.c.Menu(types.CreateMenuOptions{Title: flow.target.c.Tr.BranchSyncMultipleURLsTitle, Prompt: flow.multipleURLsPrompt(plan), HideCancel: true, Items: items})
			})
			return nil
		}
		if err != nil {
			return err
		}
		if flow.acceptPlan != nil {
			flow.target.c.OnUIThread(func() error {
				if err := flow.target.checkRepository(); err != nil {
					return err
				}
				return flow.acceptPlan(plan)
			})
			return nil
		}
		err = flow.target.retryOAuth(task, plan.Options().Remote, true, cmd.Run(), "", func(task gocui.Task) error {
			// Revalidate the original plan, including the exact reviewed lease.
			retry, err := flow.target.git.Sync.BranchPushCommand(plan, task)
			if err != nil {
				return err
			}
			return retry.Run()
		})
		return flow.explainRejectedPush(plan, err)
	}
	if flow.acceptPlan != nil {
		// Collection is read-only. Do not hold a one-branch push flag across
		// the callback into final batch approval; execution claims all flags.
		return flow.target.c.WithWaitingStatus(fmt.Sprintf(flow.target.c.Tr.BranchSyncStackReviewStatus, plan.Name()), run)
	}
	return flow.target.withOperation(types.ItemOperationPushing, fmt.Sprintf(flow.target.c.Tr.BranchSyncPushStatus, flow.target.source.name), run)
}

func (flow *branchSyncPushFlow) multipleURLsPrompt(plan git_commands.BranchPushPlan) string {
	return flow.planReviewPrompt(plan) + "\n\n" + fmt.Sprintf(flow.target.c.Tr.BranchSyncMultipleURLsPrompt, plan.Name())
}

// planReviewPrompt is the question about one push, followed by its consequences,
// one paragraph each. A forced push replaces the remote branch, so its
// paragraphs say what may be lost.
func (flow *branchSyncPushFlow) planReviewPrompt(plan git_commands.BranchPushPlan) string {
	tr := flow.target.c.Tr
	options := plan.Options()
	remote, destination := options.Remote, destinationName(options.DestinationRef)
	var paragraphs []string
	if options.ForceWithLease {
		paragraphs = append(paragraphs, fmt.Sprintf(tr.BranchSyncForcePushPrompt, plan.Name(), remote, destination))
	} else {
		paragraphs = append(paragraphs, fmt.Sprintf(tr.BranchSyncPushPrompt, plan.Name(), remote, destination))
	}
	tracksNothing := len(plan.PreviousMergeRefs()) == 0 && (plan.PreviousRemote() == "" || plan.PreviousRemote() == ".")
	if branchPushReplacesTracking(plan) && !tracksNothing {
		paragraphs = append(paragraphs, fmt.Sprintf(tr.BranchSyncTracksInstead, plan.Name(), remote, destination, flow.previousTracking(plan)))
	} else if options.SetUpstream && tracksNothing {
		paragraphs = append(paragraphs, fmt.Sprintf(tr.BranchSyncTracksRemoteBranch, plan.Name(), remote, destination))
	}
	if options.ForceWithLease {
		paragraphs = append(paragraphs, flow.leaseReplacementText(plan))
		if plan.LeaseFromUnmatchedTracking() {
			text := tr.BranchSyncLeaseUnmatchedTrackingNoLoss
			if plan.LeaseOnlyCommits() > 0 {
				text = tr.BranchSyncLeaseUnmatchedTracking
			}
			paragraphs = append(paragraphs, fmt.Sprintf(text, remote))
		}
	}
	return flow.reviewContext + strings.Join(paragraphs, "\n\n")
}

// leaseReplacementText says what a forced push replaces, and that Git still
// refuses it when the remote branch has moved from the lease. The commit count
// is left out when it is zero.
func (flow *branchSyncPushFlow) leaseReplacementText(plan git_commands.BranchPushPlan) string {
	tr := flow.target.c.Tr
	hash := utils.ShortHash(plan.LeaseOID())
	switch count := plan.LeaseOnlyCommits(); count {
	case 0:
		return fmt.Sprintf(tr.BranchSyncLeaseReplaces, hash)
	case 1:
		return fmt.Sprintf(tr.BranchSyncLeaseReplacesLoss, tr.BranchSyncLeaseLossOne, hash)
	default:
		return fmt.Sprintf(tr.BranchSyncLeaseReplacesLoss, fmt.Sprintf(tr.BranchSyncLeaseLossMany, count), hash)
	}
}

// previousTracking names the tracking settings that the push would replace, in
// the form of the remote branches they track. A local tracking branch has no
// remote, so only its branch name is given.
func (flow *branchSyncPushFlow) previousTracking(plan git_commands.BranchPushPlan) string {
	remote := plan.PreviousRemote()
	merges := plan.PreviousMergeRefs()
	if strings.ContainsRune(remote, ':') {
		remote = safeBranchSyncURL(remote)
	}
	if len(merges) == 0 {
		return promptmark.Remote(remote)
	}
	names := make([]string, 0, len(merges))
	for _, merge := range merges {
		branch := strings.TrimPrefix(merge, "refs/heads/")
		if remote == "" || remote == "." {
			names = append(names, promptmark.Branch(branch))
		} else {
			names = append(names, promptmark.Remote(remote)+"/"+promptmark.RemoteBranch(branch))
		}
	}
	return strings.Join(names, ", ")
}

func safeBranchSyncURL(raw string) string {
	quoted := fmt.Sprintf("%q", strings.ToValidUTF8(raw, "�"))
	u, err := url.Parse(raw)
	if err == nil && ((u.Scheme == "" && !strings.ContainsAny(raw, "@:")) || (len(u.Scheme) == 1 && len(raw) > 2 && raw[1:3] == ":\\")) {
		return quoted
	}
	if err != nil || u.Scheme == "" || u.Host == "" {
		return `"[unrecognized remote URL]"`
	}
	if u.User != nil {
		u.User = url.User("[redacted]")
	}
	u.RawQuery, u.Fragment, u.RawFragment = "", "", ""
	return fmt.Sprintf("%q", u.String())
}

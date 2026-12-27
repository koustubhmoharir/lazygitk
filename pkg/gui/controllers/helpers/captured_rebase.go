package helpers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

type capturedRebaseFlow struct {
	repository   *capturedActionRepository
	source       git_commands.BranchActionTarget
	base         git_commands.BranchActionTarget
	baseDisabled *types.DisabledReason
	markedBase   string
	// tracking holds the captured remote tracking candidates, in menu order.
	// It is filled only when the source is the checked-out branch.
	tracking []capturedTrackingRebase
}

type capturedTrackingRebase struct {
	candidate git_commands.TrackingRebaseCandidate
	source    git_commands.BranchActionTarget
}

type capturedRebaseChoice struct {
	id, label   string
	insertBreak bool
	source      git_commands.BranchActionTarget
	disabled    *types.DisabledReason
	key         rune
	tooltip     string
}

// RebaseCurrentOntoCapturedRef retains a literal source and marked base across
// mode, confirmation, ignored-file review and terminal execution.
func RebaseCurrentOntoCapturedRef(c *HelperCommon, ref string) error {
	return RebaseCurrentOntoCapturedRefAt(c, ref, "")
}

// RebaseCurrentOntoCapturedRefAt pins a commit-tip entry to its selected HEAD.
func RebaseCurrentOntoCapturedRefAt(c *HelperCommon, ref, expectedHeadOID string) error {
	flow := &capturedRebaseFlow{
		repository: captureActionRepository(c), markedBase: c.Modes().MarkedBaseCommit.GetHash(),
	}
	mainBranches := c.Model().MainBranches
	return c.WithWaitingStatus(c.Tr.BranchSyncInspecting, func(gocui.Task) error {
		if err := flow.repository.checkRepository(); err != nil {
			return err
		}
		var err error
		flow.source, err = flow.captureSource(ref)
		if err != nil {
			return err
		}
		if expectedHeadOID != "" && (flow.source.HeadOID() != expectedHeadOID || flow.source.SourceRef() != flow.source.HeadRef()) {
			return git_commands.ErrBranchActionChanged
		}
		if flow.source.HeadRef() == "" {
			return errors.New("cannot rebase with a detached HEAD")
		}
		if flow.source.HeadOID() == "" {
			return errors.New("cannot rebase an unborn branch")
		}
		flow.baseDisabled = &types.DisabledReason{Text: c.Tr.CouldNotDetermineBaseBranch}
		if mainBranches != nil {
			current := &models.Branch{Name: strings.TrimPrefix(flow.source.HeadRef(), "refs/heads/"), CommitHash: flow.source.HeadOID(), Head: true}
			baseRef, err := flow.repository.git.Loaders.BranchLoader.GetBaseBranch(current, mainBranches)
			if err != nil {
				return err
			}
			if baseRef != "" {
				flow.base, err = flow.captureSource(baseRef)
				if err != nil {
					flow.baseDisabled = &types.DisabledReason{Text: err.Error()}
				} else if flow.base.HeadRef() != flow.source.HeadRef() || flow.base.HeadOID() != flow.source.HeadOID() {
					return git_commands.ErrBranchActionChanged
				} else {
					flow.baseDisabled = nil
				}
			}
		}
		if flow.source.SourceRef() == flow.source.HeadRef() {
			candidates, err := flow.repository.git.Sync.TrackingRebaseCandidates(strings.TrimPrefix(flow.source.HeadRef(), "refs/heads/"))
			if err != nil {
				return err
			}
			for _, candidate := range candidates {
				source, err := flow.captureSource(candidate.Ref)
				if err != nil {
					return err
				}
				if source.HeadRef() != flow.source.HeadRef() || source.HeadOID() != flow.source.HeadOID() {
					return git_commands.ErrBranchActionChanged
				}
				flow.tracking = append(flow.tracking, capturedTrackingRebase{candidate: candidate, source: source})
			}
		}
		c.OnUIThread(flow.menu)
		return nil
	})
}

func (flow *capturedRebaseFlow) captureSource(ref string) (git_commands.BranchActionTarget, error) {
	oid, err := flow.repository.git.Branch.ResolveBranchActionCommit(ref)
	if err != nil {
		return git_commands.BranchActionTarget{}, err
	}
	return flow.repository.git.Branch.PrepareBranchActionTarget(ref, oid)
}

func (flow *capturedRebaseFlow) checkReview() error {
	if err := flow.repository.checkRepository(); err != nil {
		return err
	}
	if flow.repository.c.Modes().MarkedBaseCommit.GetHash() != flow.markedBase {
		return git_commands.ErrBranchActionChanged
	}
	return nil
}

func (flow *capturedRebaseFlow) title() string {
	template := flow.repository.c.Tr.RebasingTitle
	if flow.markedBase != "" {
		template = flow.repository.c.Tr.RebasingFromBaseCommitTitle
	}
	return utils.ResolvePlaceholderString(template, map[string]string{"checkedOutBranch": strings.TrimPrefix(flow.source.HeadRef(), "refs/heads/")})
}

func (flow *capturedRebaseFlow) prompt(source git_commands.BranchActionTarget, mode string) string {
	base := flow.markedBase
	if base == "" {
		base = flow.repository.c.Tr.BranchActionRebaseDefaultRange
	}
	// Fork: the source may be a branch, remote branch, tag or object ID, so its
	// role follows the kind of ref. The marked base is a commit.
	if flow.markedBase != "" {
		base = promptmark.Hash(base)
	}
	sourceRef := source.SourceRef()
	return fmt.Sprintf(flow.repository.c.Tr.BranchActionRebaseReviewPrompt,
		strings.TrimPrefix(source.HeadRef(), "refs/heads/"), source.HeadOID(),
		promptmark.RefAs(sourceRef, fmt.Sprintf("%q", ShortBranchName(sourceRef))), promptmark.RefAs(sourceRef, sourceRef),
		source.SourceOID(), mode, base)
}

func (flow *capturedRebaseFlow) menu() error {
	if err := flow.checkReview(); err != nil {
		return err
	}
	c := flow.repository.c
	var selfDisabled *types.DisabledReason
	if flow.source.SourceRef() == flow.source.HeadRef() {
		selfDisabled = &types.DisabledReason{Text: c.Tr.CantRebaseOntoSelf}
	}
	// Fork: the refs in these labels are marked with their role (promptmark.RefAs).
	label := promptmark.RefAs(flow.source.SourceRef(), ShortBranchName(flow.source.SourceRef()))
	baseLabel := c.Tr.CouldNotDetermineBaseBranch
	if flow.baseDisabled == nil {
		baseLabel = promptmark.RefAs(flow.base.SourceRef(), ShortBranchName(flow.base.SourceRef()))
	}
	choices := []capturedRebaseChoice{
		{
			id: "branch.rebase-current-onto-selected.simple", label: utils.ResolvePlaceholderString(c.Tr.SimpleRebase, map[string]string{"ref": label}),
			source: flow.source, disabled: selfDisabled, key: 'b',
		},
		{
			id: "branch.rebase-current-onto-selected.interactive", label: utils.ResolvePlaceholderString(c.Tr.InteractiveRebase, map[string]string{"ref": label}),
			source: flow.source, disabled: selfDisabled, key: 'i', insertBreak: true, tooltip: c.Tr.InteractiveRebaseTooltip,
		},
		{
			id: "branch.rebase-current-onto-base", label: utils.ResolvePlaceholderString(c.Tr.RebaseOntoBaseBranch, map[string]string{"baseBranch": baseLabel}),
			source: flow.base, disabled: flow.baseDisabled, key: 'm', tooltip: c.Tr.RebaseOntoBaseBranchTooltip,
		},
	}
	items := make([]*types.MenuItem, 0, len(choices)+1)
	items = append(items, flow.trackingMenuItem())
	for _, choice := range choices {
		verb := "rebase"
		if choice.insertBreak {
			verb = "interactive-rebase"
		}
		items = append(items, &types.MenuItem{
			CommandID: choice.id, Verb: verb, Label: choice.label, Keys: menuKey(choice.key),
			DisabledReason: choice.disabled, Tooltip: choice.tooltip, OpensMenu: true,
			OnPress: func() error { return flow.prepare(choice) },
		})
	}
	return c.Menu(types.CreateMenuOptions{Title: flow.title(), Prompt: flow.prompt(flow.source, c.Tr.RebaseBranch), Items: items, OnCancel: flow.repository.checkRepository})
}

// trackingMenuItem is the `s` entry. Fork: it rebases the checked-out branch
// onto its remote tracking branch. Candidates exist only when the source is the
// checked-out branch, so other selections get a reason instead.
func (flow *capturedRebaseFlow) trackingMenuItem() *types.MenuItem {
	c := flow.repository.c
	checkedOut := strings.TrimPrefix(flow.source.HeadRef(), "refs/heads/")
	var disabled *types.DisabledReason
	switch {
	case flow.source.SourceRef() != flow.source.HeadRef() && strings.HasPrefix(flow.source.SourceRef(), "refs/heads/"):
		disabled = &types.DisabledReason{Text: utils.ResolvePlaceholderString(c.Tr.RebaseOntoTrackingCheckoutFirst, map[string]string{"branch": ShortBranchName(flow.source.SourceRef())})}
	case flow.source.SourceRef() != flow.source.HeadRef():
		disabled = &types.DisabledReason{Text: utils.ResolvePlaceholderString(c.Tr.RebaseOntoTrackingSelectCheckedOut, map[string]string{"branch": checkedOut})}
	case len(flow.tracking) == 0:
		disabled = &types.DisabledReason{Text: utils.ResolvePlaceholderString(c.Tr.RebaseOntoTrackingNoCandidates, map[string]string{"branch": checkedOut})}
	}
	item := &types.MenuItem{
		CommandID: "branch.rebase-current-onto-tracking", Verb: "rebase", Keys: menuKey('s'),
		DisabledReason: disabled, Tooltip: c.Tr.RebaseOntoTrackingBranchTooltip, OpensMenu: true,
	}
	if len(flow.tracking) == 1 {
		// A single candidate is named and rebases directly, as the simple rebase does.
		tracked := flow.tracking[0]
		label := utils.ResolvePlaceholderString(c.Tr.RebaseOntoTrackingBranch, map[string]string{"ref": promptmark.RefAs(tracked.candidate.Ref, ShortBranchName(tracked.candidate.Ref))})
		item.Label = label
		choice := capturedRebaseChoice{id: item.CommandID, label: label, source: tracked.source}
		item.OnPress = func() error { return flow.prepare(choice) }
		return item
	}
	item.Label = c.Tr.RebaseOntoTrackingBranches
	item.OnPress = flow.chooseTracking
	return item
}

// chooseTracking opens the candidates when several exist. The configured
// upstream comes first, as captured.
func (flow *capturedRebaseFlow) chooseTracking() error {
	if err := flow.checkReview(); err != nil {
		return err
	}
	c := flow.repository.c
	items := make([]*types.MenuItem, 0, len(flow.tracking))
	for _, tracked := range flow.tracking {
		label := promptmark.RefAs(tracked.candidate.Ref, ShortBranchName(tracked.candidate.Ref))
		if tracked.candidate.Upstream {
			label = utils.ResolvePlaceholderString(c.Tr.RebaseOntoTrackingUpstreamChoice, map[string]string{"ref": label})
		}
		choice := capturedRebaseChoice{id: "branch.rebase-current-onto-tracking.choose", label: label, source: tracked.source}
		items = append(items, &types.MenuItem{
			CommandID: choice.id, Verb: "rebase", Label: label, OpensMenu: true,
			OnPress: func() error { return flow.prepare(choice) },
		})
	}
	return c.Menu(types.CreateMenuOptions{
		Title: utils.ResolvePlaceholderString(c.Tr.RebaseOntoTrackingChooserTitle, map[string]string{"branch": strings.TrimPrefix(flow.source.HeadRef(), "refs/heads/")}),
		Items: items, OnCancel: flow.repository.checkRepository,
	})
}

func (flow *capturedRebaseFlow) prepare(choice capturedRebaseChoice) error {
	if err := flow.checkReview(); err != nil {
		return err
	}
	if choice.disabled != nil {
		return errors.New(choice.disabled.Text)
	}
	c := flow.repository.c
	return c.WithWaitingStatus(c.Tr.BranchSyncInspecting, func(gocui.Task) error {
		if err := flow.repository.checkRepository(); err != nil {
			return err
		}
		plan, err := flow.repository.git.Rebase.PrepareBranchActionRebase(choice.source, flow.markedBase, choice.insertBreak)
		if err != nil {
			return err
		}
		c.OnUIThread(func() error {
			if err := flow.checkReview(); err != nil {
				return err
			}
			// The mode menu already names the source, the mode and the base, so a rebase
			// runs from it; only ignored-file risks ask again.
			return (&capturedRebaseReview{flow: flow, plan: plan, choice: choice}).reviewIgnored()
		})
		return nil
	})
}

type capturedRebaseReview struct {
	flow    *capturedRebaseFlow
	plan    git_commands.BranchActionRebasePlan
	choice  capturedRebaseChoice
	started bool
	// follow is captured just before the reviewed command runs.
	follow *SubmoduleFollow
}

func (review *capturedRebaseReview) check() error {
	if err := review.flow.checkReview(); err != nil {
		return err
	}
	if review.started {
		return git_commands.ErrBranchActionChanged
	}
	return nil
}

func (review *capturedRebaseReview) reviewIgnored() error {
	if err := review.check(); err != nil {
		return err
	}
	if len(review.plan.IgnoredFiles()) == 0 {
		return review.execute(review.plan)
	}
	c := review.flow.repository.c
	// The approval leads so the reviewed action is selected; Cancel follows it.
	items := []*types.MenuItem{
		{
			CommandID: review.choice.id + ".approve-ignored-overwrite", Verb: "rebase", Label: c.Tr.SelectedRebaseApproveIgnored, Keys: menuKey('p'),
			OnPress: func() error { return review.execute(review.plan.WithIgnoredFilesApproved()) },
		},
		{CommandID: review.choice.id + ".cancel-risk", Verb: "cancel", Label: c.Tr.Cancel, OnPress: review.flow.repository.checkRepository},
	}
	for _, path := range review.plan.IgnoredFiles() {
		quoted := fmt.Sprintf("%q", path)
		items = append(items, &types.MenuItem{
			CommandID: review.choice.id + ".inspect-ignored-path", Verb: "inspect", Label: quoted, Tooltip: quoted,
			OpensMenu: true, OnPress: review.reviewIgnored,
		})
	}
	return c.Menu(types.CreateMenuOptions{
		Title: c.Tr.SelectedRebaseIgnoredTitle, Prompt: c.Tr.SelectedRebaseIgnoredPrompt,
		HideCancel: true, Items: items, OnCancel: review.flow.repository.checkRepository,
	})
}

func capturedRebaseRefreshOptions(success bool) types.RefreshOptions {
	selection := types.KeepCommitSelectionByHash
	if success {
		selection = types.SelectHeadCommit
	}
	return types.RefreshOptions{
		Scope:          []types.RefreshableView{types.BRANCHES, types.COMMITS, types.SUB_COMMITS, types.FILES, types.REFLOG, types.WORKTREES, types.BISECT_INFO},
		BatchUIUpdates: true, BranchSelection: types.KeepBranchSelectionByName, CommitSelection: selection,
	}
}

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
	// counts describes the menu's rebase: the commits of the checked-out branch
	// that it replays, and whether the source already contains them.
	counts git_commands.RebasedCommits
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
	return c.WithWaitingStatus(fmt.Sprintf(c.Tr.BranchActionCheckingStatus, ShortBranchName(ref)), func(gocui.Task) error {
		if err := flow.checkRepository(); err != nil {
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
			return errors.New("Can't rebase: no branch is checked out.")
		}
		if flow.source.HeadOID() == "" {
			return fmt.Errorf("Can't rebase: %s has no commits yet.", strings.TrimPrefix(flow.source.HeadRef(), "refs/heads/"))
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
		if err := flow.countCommits(); err != nil {
			return err
		}
		c.OnUIThread(flow.menu)
		return nil
	})
}

// countCommits counts the commits that the menu's rebase replays. A marked base
// bounds them instead of the source.
func (flow *capturedRebaseFlow) countCommits() error {
	var err error
	if flow.markedBase != "" {
		flow.counts, err = flow.repository.git.Branch.CountRebasedCommits(flow.markedBase)
	} else {
		flow.counts, err = flow.repository.git.Branch.CountRebasedCommitsOnto(flow.source.SourceOID())
	}
	return err
}

func (flow *capturedRebaseFlow) captureSource(ref string) (git_commands.BranchActionTarget, error) {
	oid, err := flow.repository.git.Branch.ResolveBranchActionCommit(ref)
	if err != nil {
		return git_commands.BranchActionTarget{}, err
	}
	return flow.repository.git.Branch.PrepareBranchActionTarget(ref, oid)
}

// checkRepository names a changed repository as the rebase start does.
func (flow *capturedRebaseFlow) checkRepository() error {
	return flow.repository.checkRebaseRepository()
}

func (flow *capturedRebaseFlow) checkReview() error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	if flow.repository.c.Modes().MarkedBaseCommit.GetHash() != flow.markedBase {
		return git_commands.ErrBranchActionChanged
	}
	return nil
}

func (flow *capturedRebaseFlow) title() string {
	return flow.repository.c.Tr.RebaseBranch
}

// menuPrompt asks the question and says what the rebase replays. Rebasing a
// branch onto itself names only the branch, as the question asks for a target.
func (flow *capturedRebaseFlow) menuPrompt() string {
	c := flow.repository.c
	source, head := flow.source, strings.TrimPrefix(flow.source.HeadRef(), "refs/heads/")
	if source.SourceRef() == source.HeadRef() {
		return fmt.Sprintf(c.Tr.BranchActionRebaseSelfQuestion, promptmark.Branch(head))
	}
	target := promptmark.RefAs(source.SourceRef(), ShortBranchName(source.SourceRef()))
	question := fmt.Sprintf(c.Tr.BranchActionRebaseQuestion, promptmark.Branch(head), target)
	if flow.markedBase != "" {
		return question + "\n\n" + rebaseMarkedBaseLine(c.Tr, flow.markedBase, flow.counts)
	}
	// Rebasing onto a commit that the branch already contains changes nothing, so
	// the menu says only that.
	if flow.counts.Contained {
		return question + "\n\n" + fmt.Sprintf(c.Tr.BranchActionRebaseContained, promptmark.Branch(head), target)
	}
	return question + "\n\n" + RebaseCountLine(c.Tr, promptmark.Branch(head), target, flow.counts)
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
	return c.Menu(types.CreateMenuOptions{Title: flow.title(), Prompt: flow.menuPrompt(), Items: items, OnCancel: flow.checkRepository})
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
		Items: items, OnCancel: flow.checkRepository,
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
	return c.WithWaitingStatus(fmt.Sprintf(c.Tr.BranchActionCheckingStatus, ShortBranchName(choice.source.SourceRef())), func(gocui.Task) error {
		if err := flow.checkRepository(); err != nil {
			return err
		}
		plan, err := flow.repository.git.Rebase.PrepareBranchActionRebase(choice.source, flow.markedBase, choice.insertBreak)
		if err != nil {
			return RebaseRefusal(c, err)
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
		{CommandID: review.choice.id + ".cancel-risk", Verb: "cancel", Label: c.Tr.Cancel, OnPress: review.flow.checkRepository},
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
		HideCancel: true, Items: items, OnCancel: review.flow.checkRepository,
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

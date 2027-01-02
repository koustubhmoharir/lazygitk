package helpers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: a reset of the current HEAD asks about what it does (fork_reset_prompt.go).
// A hard reset also reviews the untracked and ignored files it would overwrite or
// remove (ShowIgnoredRiskMenu), and asks about the submodules first.

type branchActionResetFlow struct {
	target   *capturedActionRepository
	snapshot git_commands.BranchActionTarget
	// label names the source: a branch or a tag, or the commit's hash.
	label string
	// labels are the commit labels of the target and of HEAD, read on the worker.
	labels resetCommitLabels
	// facts are the facts that the menu or the last question was asked with.
	facts   git_commands.ResetFacts
	started bool
	// submodules is what was asked about them.
	submodules submoduleResetAnswer
}

type resetCommitLabels struct{ target, head string }

type submoduleResetAnswer struct {
	// said is all that was said about them, "" when they were not asked about.
	said string
	// stash says that their changes are to be stashed.
	stash bool
}

func (target *capturedActionRepository) checkResetRepository() error {
	return target.checkRepositoryAs(target.c.Tr.ResetRepositoryChanged)
}

// resetMessageError is a refusal with its text for the user. It keeps its cause, so
// that callers can still test for it.
type resetMessageError struct {
	message string
	cause   error
}

func (err *resetMessageError) Error() string { return err.message }
func (err *resetMessageError) Unwrap() error { return err.cause }

// ResetCurrentToCapturedSource opens the reset menu of the current branch to a captured source.
func ResetCurrentToCapturedSource(c *HelperCommon, label, ref string) error {
	return resetCurrentToCapturedSource(c, label, ref, "")
}

// ResetCurrentToCapturedSourceMode resets the current branch to a captured
// source using mode, after the question that the mode asks.
func ResetCurrentToCapturedSourceMode(c *HelperCommon, label, ref, mode string) error {
	switch mode {
	case "hard", "mixed", "soft":
	default:
		return utils.BugError("unknown reset mode %q", mode)
	}
	return resetCurrentToCapturedSource(c, label, ref, mode)
}

// ResetCurrentToHeadHard is the hard reset of the Files pane: it resets to HEAD itself.
func ResetCurrentToHeadHard(c *HelperCommon) error {
	return resetCurrentToCapturedSource(c, "HEAD", "HEAD", "hard")
}

// resetCurrentToCapturedSource opens the reset of the current branch to a captured source. mode
// is "" for the reset menu. ref is "HEAD" for HEAD itself.
func resetCurrentToCapturedSource(c *HelperCommon, label, ref, mode string) error {
	target := captureActionRepository(c)
	var upstreamBranch string
	if ref == "@{upstream}" {
		upstreamBranch = c.Model().CheckedOutBranch
		if upstreamBranch == "" {
			return errors.New(c.Tr.ResetNoCurrentBranch)
		}
	}
	return c.WithWaitingStatus(resetCheckingStatus(c.Tr, label), func(gocui.Task) error {
		if err := target.checkResetRepository(); err != nil {
			return err
		}
		snapshot, err := prepareResetSource(target, ref, upstreamBranch)
		if err != nil {
			return resetRefusal(c, err)
		}
		flow, err := newBranchActionResetFlow(target, snapshot, label)
		if err != nil {
			return resetRefusal(c, err)
		}
		c.OnUIThread(func() error {
			switch mode {
			case "":
				return flow.menu()
			case "hard":
				return flow.reviewHard("")
			default:
				return flow.offer(mode, flow.facts, "", false)
			}
		})
		return nil
	})
}

// prepareResetSource captures the source of a reset on the worker. For the
// checked-out branch's upstream, the captured HEAD must still be the branch the
// upstream was read for.
func prepareResetSource(target *capturedActionRepository, ref, upstreamBranch string) (git_commands.BranchActionTarget, error) {
	if ref == "HEAD" {
		return target.git.Branch.PrepareBranchActionHead()
	}
	sourceRef := ref
	var upstreamHeadRef, upstreamHeadOID string
	if sourceRef == "@{upstream}" {
		info, err := target.git.Sync.InspectBranchSync(upstreamBranch)
		if err != nil {
			return git_commands.BranchActionTarget{}, err
		}
		if info.HeadRef != info.FullRef {
			return git_commands.BranchActionTarget{}, git_commands.ErrBranchActionChanged
		}
		upstreamHeadRef, upstreamHeadOID = info.HeadRef, info.HeadOID
		sourceRef = info.UpstreamTrackingRef
		if sourceRef == "" {
			return git_commands.BranchActionTarget{}, fmt.Errorf(target.c.Tr.ResetNoUpstream, upstreamBranch)
		}
	}
	oid, err := target.git.Branch.ResolveBranchActionCommit(sourceRef)
	if err != nil {
		return git_commands.BranchActionTarget{}, err
	}
	snapshot, err := target.git.Branch.PrepareBranchActionTarget(sourceRef, oid)
	if err != nil {
		return git_commands.BranchActionTarget{}, err
	}
	if upstreamBranch != "" && (snapshot.HeadRef() != upstreamHeadRef || snapshot.HeadOID() != upstreamHeadOID) {
		return git_commands.BranchActionTarget{}, git_commands.ErrBranchActionChanged
	}
	return snapshot, nil
}

// newBranchActionResetFlow reads the commit labels and the facts on the worker.
func newBranchActionResetFlow(target *capturedActionRepository, snapshot git_commands.BranchActionTarget, label string) (*branchActionResetFlow, error) {
	flow := &branchActionResetFlow{target: target, snapshot: snapshot, label: label}
	var err error
	if flow.labels.target, err = flow.commitLabel(snapshot.SourceOID()); err != nil {
		return nil, err
	}
	if snapshot.HeadOID() != "" {
		if flow.labels.head, err = flow.commitLabel(snapshot.HeadOID()); err != nil {
			return nil, err
		}
	}
	if flow.facts, err = target.git.Branch.ResetFactsFor(snapshot); err != nil {
		return nil, err
	}
	return flow, nil
}

func (flow *branchActionResetFlow) commitLabel(oid string) (string, error) {
	subject, err := flow.target.git.Commit.GetCommitSubject(oid)
	if err != nil {
		return "", err
	}
	return presentation.CommitLabel(oid, subject), nil
}

// offer asks what a reset in mode does with facts, and runs it when nothing needs
// asking: a soft or mixed reset chosen in the menu, to a commit other than HEAD's.
// note is shown first when the facts changed since they were asked about. A reset to
// HEAD's own commit asks only when something would be reset, and otherwise says so.
func (flow *branchActionResetFlow) offer(mode string, facts git_commands.ResetFacts, note string, direct bool) error {
	c := flow.target.c
	if err := flow.target.checkResetRepository(); err != nil {
		return err
	}
	if flow.started {
		return git_commands.ErrBranchActionChanged
	}
	if mode == "soft" && facts.SoftRefused != "" {
		// Git would refuse the reset, so there is nothing to ask.
		return errors.New(resetRefusedText(c.Tr, facts.SoftRefused))
	}
	w := flow.wording(mode, facts, false)
	if w.Same {
		if _, anything := resetSameQuestion(c.Tr, w); !anything {
			c.Toast(c.Tr.ResetNothingToReset)
			return nil
		}
	} else if direct && note == "" {
		return flow.execute(mode, "", facts)
	}
	prompt := resetPrompt(c.Tr, w)
	if note != "" {
		prompt = JoinParagraphs(note, prompt)
	}
	c.Confirm(types.ConfirmOpts{
		Title: flow.modeTitle(mode), Prompt: prompt,
		HandleConfirm: func() error { return flow.execute(mode, "", facts) },
		HandleClose:   flow.target.checkResetRepository,
	})
	return nil
}

// reviewHard finds the untracked and ignored files that a hard reset would
// overwrite or remove, the submodules with changes, and the facts, all on a worker.
// Then it asks. note is shown first when the facts or the files changed.
func (flow *branchActionResetFlow) reviewHard(note string) error {
	if err := flow.target.checkResetRepository(); err != nil {
		return err
	}
	if flow.started {
		return git_commands.ErrBranchActionChanged
	}
	return flow.target.c.WithWaitingStatus(resetCheckingStatus(flow.target.c.Tr, flow.label), func(gocui.Task) error {
		if err := flow.target.checkResetRepository(); err != nil {
			return err
		}
		submodules, err := flow.target.git.Submodule.InspectSubmoduleReset(flow.snapshot.SourceOID())
		if err != nil {
			return resetRefusal(flow.target.c, err)
		}
		paths, fingerprint, err := flow.target.git.Branch.HardResetIgnoredRisks(flow.snapshot)
		if err != nil {
			return resetRefusal(flow.target.c, err)
		}
		facts, err := flow.target.git.Branch.ResetFactsFor(flow.snapshot)
		if err != nil {
			return resetRefusal(flow.target.c, err)
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.target.checkResetRepository(); err != nil {
				return err
			}
			return flow.presentHard(submodules, paths, fingerprint, facts, note)
		})
		return nil
	})
}

// presentHard asks about submodules with changes first. Then it asks about the
// files at risk, or about the reset itself when no file is at risk.
func (flow *branchActionResetFlow) presentHard(submodules git_commands.SubmoduleResetPlan, paths []string, fingerprint string, facts git_commands.ResetFacts, note string) error {
	c := flow.target.c
	flow.facts = facts
	flow.submodules = submoduleResetAnswer{said: SubmoduleResetSaid(c.Tr, submodules)}
	if flow.submodules.said != "" {
		w := flow.wording("hard", facts, false)
		return OfferSubmoduleReset(c, SubmoduleResetOffer{
			Title: c.Tr.Actions.HardReset, Prompt: JoinParagraphs(note, resetPrompt(c.Tr, w)), Plan: submodules,
			Choose: func(stash bool) error {
				flow.submodules.stash = stash
				if len(paths) == 0 {
					return flow.execute("hard", "", facts)
				}
				return flow.showHardRiskReview(paths, fingerprint, facts, note)
			},
			OnCancel: flow.target.checkResetRepository,
		})
	}
	if len(paths) == 0 {
		return flow.offer("hard", facts, note, false)
	}
	return flow.showHardRiskReview(paths, fingerprint, facts, note)
}

func (flow *branchActionResetFlow) showHardRiskReview(paths []string, fingerprint string, facts git_commands.ResetFacts, note string) error {
	c := flow.target.c
	w := flow.wording("hard", facts, true)
	return ShowIgnoredRiskMenu(c, IgnoredRiskReview{
		CommandPrefix: "reset",
		Title:         c.Tr.ResetIgnoredTitle,
		Prompt:        JoinParagraphs(note, resetPrompt(c.Tr, w)),
		ApproveLabel:  c.Tr.ResetApproveIgnored,
		Paths:         paths,
		Approve:       func() error { return flow.execute("hard", fingerprint, facts) },
		Reopen:        func() error { return flow.showHardRiskReview(paths, fingerprint, facts, note) },
	})
}

// wording is what the question of a reset in mode says, with the facts it was asked with.
func (flow *branchActionResetFlow) wording(mode string, facts git_commands.ResetFacts, overwrite bool) resetWording {
	w := resetWording{
		Mode:           mode,
		Target:         flow.labels.target,
		Head:           flow.labels.head,
		Unborn:         flow.snapshot.HeadOID() == "",
		Same:           flow.snapshot.HeadOID() != "" && flow.snapshot.HeadOID() == flow.snapshot.SourceOID(),
		Unreachable:    facts.Unreachable,
		TrackedChanges: facts.TrackedChanges,
		StagedChanges:  facts.StagedChanges,
		Overwrite:      overwrite,
		Ends:           facts.Ends(mode),
	}
	w.Current = flow.currentName()
	if w.Current == "HEAD" {
		w.Current = ""
	}
	if ref := flow.snapshot.SourceRef(); strings.HasPrefix(ref, "refs/") {
		w.SourceName, w.SourceRef = flow.label, ref
	}
	return w
}

// currentName is the short name of the current branch, or "HEAD" when detached.
func (flow *branchActionResetFlow) currentName() string {
	if ref := flow.snapshot.HeadRef(); ref != "" {
		return strings.TrimPrefix(ref, "refs/heads/")
	}
	return "HEAD"
}

func (flow *branchActionResetFlow) modeTitle(mode string) string {
	switch mode {
	case "soft":
		return flow.target.c.Tr.Actions.SoftReset
	case "mixed":
		return flow.target.c.Tr.Actions.MixedReset
	}
	return flow.target.c.Tr.Actions.HardReset
}

func (flow *branchActionResetFlow) menu() error {
	if err := flow.target.checkResetRepository(); err != nil {
		return err
	}
	c := flow.target.c
	w := flow.wording("", flow.facts, false)
	w.Ends = flow.facts.Operation
	softRefusal := resetRefusedText(c.Tr, flow.facts.SoftRefused)
	var softDisabled *types.DisabledReason
	if softRefusal != "" {
		softDisabled = &types.DisabledReason{Text: softRefusal}
	}
	rows := []struct {
		mode, label, tooltip string
		disabled             *types.DisabledReason
	}{
		{"mixed", c.Tr.Actions.MixedReset, c.Tr.ResetMixedTooltip, nil},
		{"soft", c.Tr.Actions.SoftReset, c.Tr.ResetSoftTooltip, softDisabled},
		{"hard", c.Tr.Actions.HardReset, c.Tr.ResetHardTooltip, nil},
	}
	items := make([]*types.MenuItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, &types.MenuItem{
			CommandID: "branch.reset." + row.mode, Verb: "reset-" + row.mode,
			Label: row.label, Tooltip: row.tooltip, Keys: menuKey(rune(row.mode[0])),
			OpensMenu: row.mode == "hard", DisabledReason: row.disabled,
			OnPress: func() error {
				if row.mode == "hard" {
					return flow.reviewHard("")
				}
				return flow.offer(row.mode, flow.facts, "", true)
			},
		})
	}
	return c.Menu(types.CreateMenuOptions{
		Title:  fmt.Sprintf(c.Tr.ResetMenuTitle, w.currentOrHead()),
		Prompt: resetMenuPrompt(c.Tr, w),
		Items:  items, OnCancel: flow.target.checkResetRepository,
	})
}

func (w resetWording) currentOrHead() string {
	if w.Current == "" {
		return "HEAD"
	}
	return w.Current
}

// execute runs the reset once. For a hard reset, approved is the fingerprint of the
// risks that the user reviewed; asked are the facts the user was asked about. When
// they no longer hold, or the risks changed, nothing runs and the question is asked again.
func (flow *branchActionResetFlow) execute(mode, approved string, asked git_commands.ResetFacts) error {
	c := flow.target.c
	if err := flow.target.checkResetRepository(); err != nil {
		return err
	}
	if flow.started {
		return git_commands.ErrBranchActionChanged
	}
	flow.started = true // A partial native result must never replay this approval.
	c.LogAction(flow.modeTitle(mode))
	return c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: fmt.Sprintf(c.Tr.ResetRunningStatus, flow.currentName())}, func(task gocui.Task) error {
		if err := flow.target.checkResetRepository(); err != nil {
			return err
		}
		// Only a hard reset moves the working tree, so only it takes the submodules along.
		var submodules git_commands.SubmoduleResetPlan
		if mode == "hard" {
			var err error
			submodules, err = ReinspectSubmoduleReset(c, flow.target.git, flow.snapshot.SourceOID(), flow.submodules.said)
			if err != nil {
				return resetRefusal(c, err)
			}
		}
		report := func() {}
		cmd, err := flow.target.git.Branch.BranchActionResetCommand(
			flow.snapshot, mode, approved, submodules.HasSubmodules, &asked)
		if err == nil {
			err = flow.target.checkResetRepository()
		}
		if err == nil {
			if mode == "hard" {
				report, err = ResetWithSubmodules(c, flow.target.git, flow.target.generation, task,
					submodules, flow.submodules.stash, cmd.Run)
			} else {
				err = cmd.Run()
			}
		}
		if repositoryErr := flow.target.checkResetRepository(); repositoryErr != nil {
			return errors.Join(err, repositoryErr)
		}
		var changedErr *git_commands.ResetFactsChangedError
		if errors.As(err, &changedErr) {
			// Nothing ran. The state changed after the question, so the question is asked again.
			fresh := changedErr.Fresh
			c.OnUIThread(func() error { return flow.reopened().reask(mode, fresh) })
			return nil
		}
		var riskErr *git_commands.ResetIgnoredRiskError
		if errors.As(err, &riskErr) {
			// Nothing ran. The risks changed after review, so the fresh review follows.
			c.OnUIThread(func() error { return flow.reopened().reviewHard(c.Tr.ResetFilesChangedNote) })
			return nil
		}
		result := resetRefusal(c, err)
		scope := []types.RefreshableView{types.FILES, types.BRANCHES, types.REFLOG, types.COMMITS}
		if submodules.HasSubmodules {
			scope = append(scope, types.SUBMODULES)
		}
		c.OnUIThread(func() error {
			if err := flow.target.checkResetRepository(); err != nil {
				return err
			}
			flow.target.c.Contexts().LocalCommits.SetLimitCommits(true)
			selection := types.KeepCommitSelectionByHash
			if result == nil && flow.snapshot.HeadOID() != flow.snapshot.SourceOID() {
				selection = types.SelectHeadCommit
			}
			flow.target.c.Refresh(types.RefreshOptions{
				Scope:           scope,
				CommitSelection: selection, SelectTopReflogCommit: result == nil,
			})
			return nil
		})
		report()
		return result
	})
}

// reask asks again about a reset whose facts changed, with the fresh facts and a note.
func (flow *branchActionResetFlow) reask(mode string, fresh git_commands.ResetFacts) error {
	if mode == "hard" {
		return flow.reviewHard(flow.target.c.Tr.ResetStateChangedNote)
	}
	return flow.offer(mode, fresh, flow.target.c.Tr.ResetStateChangedNote, false)
}

// reopened returns a flow that may execute once more. A refused approval never
// ran the reset, so its successor asks again under a new approval.
func (flow *branchActionResetFlow) reopened() *branchActionResetFlow {
	next := *flow
	next.started = false
	return &next
}

// resetCheckingStatus says what is being inspected: the commit's short hash, or the source's name.
func resetCheckingStatus(tr *i18n.TranslationSet, label string) string {
	if git_commands.IsFullObjectID(label) {
		label = utils.ShortHash(label)
	}
	return fmt.Sprintf(tr.BranchActionCheckingStatus, label)
}

// resetRefusal words the refusal of a reset: a change of the source or HEAD, a
// reservation by another worktree or an operation, and Git's refusal of a soft
// reset. Other errors pass unchanged.
func resetRefusal(c *HelperCommon, err error) error {
	var refused *git_commands.ResetRefusedError
	if errors.As(err, &refused) {
		return errors.New(resetRefusedText(c.Tr, refused.Reason))
	}
	var reserved git_commands.BranchReservedError
	if errors.As(err, &reserved) {
		return BranchReservedRefusal(c, "reset", err)
	}
	if errors.Is(err, git_commands.ErrResetNoCommit) {
		return errors.New(c.Tr.ResetNoCommit)
	}
	if errors.Is(err, git_commands.ErrBranchActionChanged) {
		return &resetMessageError{message: c.Tr.ResetBranchChangedError, cause: err}
	}
	return InTheWayError(c.Tr, c.Tr.SubmoduleInTheWayReset, nil, err)
}

// resetRefusedText is the text for Git's refusal of a soft reset, "" for none.
func resetRefusedText(tr *i18n.TranslationSet, reason string) string {
	switch reason {
	case "merge":
		return tr.ResetRefusedMerge
	case "conflicts":
		return tr.ResetRefusedConflicts
	}
	return ""
}

// ResetSoftRefusalText is why Git refuses a soft reset while a merge is in progress or
// files have conflicts, or "" when it does not refuse one.
func ResetSoftRefusalText(tr *i18n.TranslationSet, merging, hasUnmerged bool) string {
	switch {
	case merging:
		return resetRefusedText(tr, "merge")
	case hasUnmerged:
		return resetRefusedText(tr, "conflicts")
	}
	return ""
}

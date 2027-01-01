package controllers

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

func forkCherryPickBinding(c *ControllerCommon) *types.Binding {
	return &types.Binding{
		CommandID: "commit.cherry-pick", Verb: "cherry-pick", Description: c.Tr.CherryPick, OpensMenu: true,
		Handler:           func() error { return beginForkCherryPick(c) },
		GetDisabledReason: func() *types.DisabledReason { return forkCherryPickDisabledReason(c) },
	}
}

// forkCherryPickSource returns the commit list that c p picks from, and the hashes its
// selection covers, including members the list does not show. ok is false when the focus
// is not a commit list.
func forkCherryPickSource(c *ControllerCommon) (source ContainsCommits, hashes []string, ok bool) {
	current := c.Context().CurrentStatic()
	source, ok = current.(ContainsCommits)
	if !ok && current.GetKind() == types.MAIN_CONTEXT {
		source, ok = c.Context().CurrentSide().(ContainsCommits)
	}
	if !ok {
		return nil, nil, false
	}
	return source, forkSelectionHashes(source), true
}

// forkCherryCommitIDs returns the hashes when all of them are full object IDs, and nil
// otherwise.
func forkCherryCommitIDs(hashes []string) []string {
	for _, hash := range hashes {
		if !isFullSelectedCommitOID(hash) {
			return nil
		}
	}
	return slices.Clone(hashes)
}

func forkCherryPickDisabledReason(c *ControllerCommon) *types.DisabledReason {
	_, hashes, ok := forkCherryPickSource(c)
	if !ok || len(hashes) == 0 {
		return &types.DisabledReason{Text: c.Tr.NoCommitsSelected, Inapplicable: true}
	}
	if len(forkCherryCommitIDs(hashes)) == 0 {
		return &types.DisabledReason{Text: c.Tr.CannotCherryPickNonCommit, Inapplicable: true}
	}
	return nil
}

type forkCherryPickFlow struct {
	c               *ControllerCommon
	git             *commands.GitCommand
	generation      int
	source          ContainsCommits // the list whose selection is picked
	oids            []string        // the selection when c p began, sorted by hash
	ignoredApproved bool
	started         bool
	// noCommit stages the changes instead of committing them (fork_no_commit.go).
	noCommit bool
}

func beginForkCherryPick(c *ControllerCommon) error {
	return beginForkCherryPickMode(c, false)
}

// beginForkCherryPickMode starts the flow of c p, or of c n when noCommit is set.
func beginForkCherryPickMode(c *ControllerCommon, noCommit bool) error {
	source, hashes, ok := forkCherryPickSource(c)
	oids := forkCherryCommitIDs(hashes)
	if !ok || len(oids) == 0 {
		return nil
	}
	slices.Sort(oids)
	flow := &forkCherryPickFlow{c: c, git: c.Git(), generation: c.State().GetRepoGeneration(), source: source, oids: oids, noCommit: noCommit}
	return flow.prepare(false)
}

func (flow *forkCherryPickFlow) checkRepository() error {
	if flow.c.Git() != flow.git || flow.c.State().GetRepoGeneration() != flow.generation {
		return errors.New(flow.c.Tr.CherryPickRepositoryChanged)
	}
	return nil
}

// checkRepositoryAfterRun is checkRepository once the pick has run, when it may have
// happened in the repository that was left.
func (flow *forkCherryPickFlow) checkRepositoryAfterRun() error {
	if flow.c.Git() != flow.git || flow.c.State().GetRepoGeneration() != flow.generation {
		return errors.New(flow.c.Tr.CherryPickRepositoryChangedAfter)
	}
	return nil
}

func (flow *forkCherryPickFlow) prepare(changed bool) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	flow.ignoredApproved = false
	return flow.c.WithWaitingStatus(flow.c.Tr.CherryPickChecking, func(gocui.Task) error {
		if err := flow.checkRepository(); err != nil {
			return err
		}
		plan, err := flow.git.Rebase.PrepareCherryPickPlan(flow.oids)
		if err != nil {
			return err
		}
		if flow.noCommit {
			plan = plan.WithoutCommit()
		}
		flow.c.OnUIThread(func() error { return flow.review(plan, changed) })
		return nil
	})
}

func (flow *forkCherryPickFlow) review(plan git_commands.CherryPickPlan, changed bool) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	minimum := 0
	for _, commit := range plan.Commits() {
		if len(commit.Parents) > 1 && (minimum == 0 || len(commit.Parents) < minimum) {
			minimum = len(commit.Parents)
		}
	}
	if minimum > 0 && plan.Mainline() == 0 {
		return flow.chooseMainline(plan, changed, minimum)
	}
	if risks := plan.IgnoredFiles(); len(risks) > 0 && !flow.ignoredApproved {
		flow.c.Confirm(types.ConfirmOpts{
			Title: flow.c.Tr.SelectedRebaseIgnoredTitle, Prompt: flow.c.Tr.ContinueIgnoredPrompt + "\n\n- " + strings.Join(markedPaths(risks), "\n- "),
			HandleClose: flow.checkRepository,
			HandleConfirm: func() error {
				flow.ignoredApproved = true
				return flow.review(plan.WithIgnoredFilesApproved(), changed)
			},
		})
		return nil
	}
	// Fork: the picked commits the source list does not show, now, are named in the review. A
	// filter or the commit limit can hide them, and the pick takes them all the same.
	shown := make(map[string]bool, len(flow.source.GetCommits()))
	for _, commit := range flow.source.GetCommits() {
		shown[commit.Hash()] = true
	}
	// A commit the source list does not show is hidden by the filter when the filter is on, and
	// otherwise is not loaded in the list.
	filtered := flow.source.GetKey() == context.LOCAL_COMMITS_CONTEXT_KEY && flow.c.Modes().Filtering.Active()
	notShown := 0
	lines := make([]string, 0, len(plan.Commits()))
	for i, commit := range plan.Commits() {
		line := reviewedCommitLine(i, len(plan.Commits()), commit.OID, commit.Subject)
		if len(commit.Parents) > 1 {
			line += fmt.Sprintf(flow.c.Tr.CherryPickMergeParentDetail, plan.Mainline(), promptmark.Hash(utils.ShortHash(commit.Parents[plan.Mainline()-1])))
		}
		if !shown[commit.OID] {
			if filtered {
				line += flow.c.Tr.CherryPickHiddenSuffix
			} else {
				line += flow.c.Tr.CherryPickNotLoadedSuffix
			}
			notShown++
		}
		lines = append(lines, line)
	}
	paragraphs := []string{}
	if changed {
		paragraphs = append(paragraphs, flow.c.Tr.ReviewChangedNote)
	}
	paragraphs = append(paragraphs, flow.question(plan), strings.Join(lines, "\n"))
	if notShown > 0 {
		paragraphs = append(paragraphs, flow.notShownNotice(notShown, filtered))
	}
	title := flow.c.Tr.CherryPick
	if flow.noCommit {
		title = flow.c.Tr.CherryPickNoCommitTitle
		paragraphs = append(paragraphs, flow.c.Tr.CherryPickWillBeStaged)
	}
	flow.c.Confirm(types.ConfirmOpts{Title: title, Prompt: strings.Join(paragraphs, "\n\n"), HandleClose: flow.checkRepository, HandleConfirm: func() error { return flow.apply(plan) }})
	return nil
}

// chooseMainline asks which parent number every merge of the plan is compared with. With one
// merge, the choices name its parents; with several, they are the same number for each.
func (flow *forkCherryPickFlow) chooseMainline(plan git_commands.CherryPickPlan, changed bool, minimum int) error {
	var merges []git_commands.CherryPickCommit
	for _, commit := range plan.Commits() {
		if len(commit.Parents) > 1 {
			merges = append(merges, commit)
		}
	}
	prompt := flow.c.Tr.CherryPickMainlinePrompt
	if len(merges) > 1 {
		prompt += " " + flow.c.Tr.CherryPickMainlineSameParent
	}
	items := make([]*types.MenuItem, 0, minimum)
	for parent := 1; parent <= minimum; parent++ {
		label := fmt.Sprintf(flow.c.Tr.CherryPickMainlineChoice, parent)
		if len(merges) == 1 {
			parentOID := merges[0].Parents[parent-1]
			label = fmt.Sprintf(flow.c.Tr.CherryPickMainlineParentOne, parent, utils.ShortHash(parentOID), presentation.CommitSubject(plan.ParentSubject(parentOID)))
		}
		items = append(items, &types.MenuItem{
			CommandID: "commit.cherry-pick.choose-mainline", Verb: "choose-mainline", Label: label, OpensMenu: true,
			OnPress: func() error {
				chosen, err := plan.WithMainline(parent)
				if err != nil {
					return err
				}
				return flow.review(chosen, changed)
			},
		})
	}
	return flow.c.Menu(types.CreateMenuOptions{Title: flow.c.Tr.CherryPickMainlineTitle, Prompt: prompt, Items: items, OnCancel: flow.checkRepository})
}

// question asks whether to cherry-pick the commits, or to apply their changes without committing,
// onto the current branch, or onto the detached HEAD.
func (flow *forkCherryPickFlow) question(plan git_commands.CherryPickPlan) string {
	destination := promptmark.Branch(helpers.ShortBranchName(plan.HeadRef()))
	if plan.HeadRef() == "" {
		destination = fmt.Sprintf(flow.c.Tr.CherryPickDetachedAt, utils.ShortHash(plan.HeadOID()))
	}
	count := len(plan.Commits())
	switch {
	case flow.noCommit && count == 1:
		return fmt.Sprintf(flow.c.Tr.CherryPickNoCommitOneQuestion, destination)
	case flow.noCommit:
		return fmt.Sprintf(flow.c.Tr.CherryPickNoCommitManyQuestion, count, destination)
	case count == 1:
		return fmt.Sprintf(flow.c.Tr.CherryPickOneQuestion, destination)
	default:
		return fmt.Sprintf(flow.c.Tr.CherryPickManyQuestion, count, destination)
	}
}

// notShownNotice says how many of the commits in the review the source list does not show.
func (flow *forkCherryPickFlow) notShownNotice(count int, filtered bool) string {
	switch {
	case filtered && count == 1:
		return fmt.Sprintf(flow.c.Tr.CherryPickHiddenOne, count)
	case filtered:
		return fmt.Sprintf(flow.c.Tr.CherryPickHiddenMany, count)
	case count == 1:
		return fmt.Sprintf(flow.c.Tr.CherryPickNotLoadedOne, count)
	default:
		return fmt.Sprintf(flow.c.Tr.CherryPickNotLoadedMany, count)
	}
}

// reviewedCommitLine is a commit in the list of a review: its short hash and its subject, after
// its number when the list has several.
func reviewedCommitLine(index int, count int, oid string, subject string) string {
	line := promptmark.Hash(utils.ShortHash(oid)) + " " + presentation.CommitSubject(subject)
	if count > 1 {
		line = fmt.Sprintf("%d. %s", index+1, line)
	}
	return line
}

// markedPaths marks each ignored path in a prompt list.
func markedPaths(paths []string) []string {
	marked := make([]string, len(paths))
	for i, path := range paths {
		marked[i] = promptmark.Path(path)
	}
	return marked
}

func (flow *forkCherryPickFlow) apply(plan git_commands.CherryPickPlan) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	if flow.started {
		return git_commands.ErrBranchActionChanged
	}
	flow.started = true
	return flow.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: flow.c.Tr.CherryPickingStatus, HideWorkingTreeState: true}, func(gocui.Task) error {
		if err := flow.checkRepository(); err != nil {
			return err
		}
		cmd, err := flow.git.Rebase.CherryPickCommand(plan)
		if errors.Is(err, git_commands.ErrBranchActionChanged) || errors.Is(err, git_commands.ErrRebaseIgnoredApprovalRequired) {
			next := *flow
			next.started = false
			flow.c.OnUIThread(func() error { return next.prepare(true) })
			return nil
		}
		if err != nil {
			return err
		}
		if flow.noCommit {
			return flow.runWithoutCommit(cmd, plan)
		}
		flow.c.LogAction(flow.c.Tr.Actions.CherryPick)
		result := cmd.Run()
		if err := flow.checkRepositoryAfterRun(); err != nil {
			return errors.Join(result, err)
		}
		// Preserve upstream continuation/conflict handling, including picking
		// while an interactive rebase is paused. Only source capture/review
		// and the removal of implicit stashing differ from upstream paste.
		handled := flow.c.Helpers().MergeAndRebase.CheckMergeOrRebaseWithRefreshOptions(result, types.RefreshOptions{BatchUIUpdates: true})
		if handled != nil {
			return handled
		}
		// Decided by the state the operation was left in, not by the raw pick result:
		// before Git 2.45 an empty pick stops Git, and the helper skips it, which can
		// finish the whole operation without an error.
		if flow.c.Git().Status.WorkingTreeState().None() {
			flow.c.OnUIThread(flow.clearPickedSelection)
		} else {
			// A pick that stops on conflicts keeps the selection until the operation it
			// left is continued or skipped to its end; an abort keeps it (see settleOperationFinished).
			flow.c.OnUIThread(flow.waitForOperationFinished)
		}
		return nil
	})
}

// waitForOperationFinished registers clearPickedSelection to run when the operation
// left by the pick ends. It runs on the UI thread, which may be later than the worker
// that saw the operation in progress; if the operation has ended since, nothing is
// registered and the selection stays.
func (flow *forkCherryPickFlow) waitForOperationFinished() error {
	if flow.c.Git().Status.WorkingTreeState().None() {
		return nil
	}
	flow.c.Helpers().MergeAndRebase.SetOnOperationFinished(flow.clearPickedSelection, flow.notifyEndedOutsideLazygitk)
	return nil
}

// notifyEndedOutsideLazygitk tells the user that the operation a pick left ended
// outside lazygitk. The selection stays, as the picked commits were not finished here.
func (flow *forkCherryPickFlow) notifyEndedOutsideLazygitk() {
	flow.c.Toast(flow.c.Tr.CherryPickEndedOutsideLazygitk)
}

// clearPickedSelection clears the selection that c p picked, after the pick succeeded.
// A selection that is no longer the one picked is left alone.
func (flow *forkCherryPickFlow) clearPickedSelection() error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	clearCommitSelectionIfUnchanged(flow.c, flow.source, flow.oids)
	return nil
}

// clearCommitSelectionIfUnchanged clears the selection of source when it is still the commits
// oids, in any order. A selection that is no longer them is left alone.
func clearCommitSelectionIfUnchanged(c *ControllerCommon, source ContainsCommits, oids []string) {
	current := forkCherryCommitIDs(forkSelectionHashes(source))
	slices.Sort(current)
	want := slices.Clone(oids)
	slices.Sort(want)
	if !slices.Equal(current, want) {
		return
	}
	if commits, ok := source.(*context.LocalCommitsContext); ok {
		commits.ClearMultiSelection()
	} else {
		source.GetList().CancelRangeSelect()
	}
	c.PostRefreshUpdate(source)
}

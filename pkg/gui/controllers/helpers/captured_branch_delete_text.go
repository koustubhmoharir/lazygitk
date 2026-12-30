package helpers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// The menu, the reasons that disable its choices, and the confirmations of the
// captured branch deletion. They read the flow, and change nothing.

func (flow *capturedBranchDeleteFlow) menuTitle() string {
	tr := flow.repository.c.Tr
	targets := flow.context.Targets()
	if len(targets) == 1 {
		return fmt.Sprintf(tr.BranchActionDeleteTitle, ShortBranchName(targets[0].SourceRef()))
	}
	return fmt.Sprintf(tr.BranchActionDeleteTitleMany, len(targets))
}

// menuPrompt names the branches when there are several; one is in the title.
func (flow *capturedBranchDeleteFlow) menuPrompt() string {
	if len(flow.context.Targets()) == 1 {
		return ""
	}
	return strings.Join(flow.branchNames(), "\n")
}

func (flow *capturedBranchDeleteFlow) branchNames() []string {
	return lo.Map(flow.context.Targets(), func(target git_commands.BranchActionTarget, _ int) string {
		return promptmark.Branch(ShortBranchName(target.SourceRef()))
	})
}

// remoteLabel names the remote branch when there is exactly one that it tracks.
func (flow *capturedBranchDeleteFlow) remoteLabel() string {
	c := flow.repository.c
	if len(flow.context.Targets()) > 1 {
		return c.Tr.DeleteRemoteBranches
	}
	if flow.choiceErrors[0] == nil && flow.choices[0].Remote() != "." {
		if refs := flow.choices[0].Refs(); len(refs) == 1 && strings.HasPrefix(refs[0], "refs/heads/") {
			return fmt.Sprintf(c.Tr.BranchActionDeleteRemoteLabel, flow.choices[0].Remote()+"/"+ShortBranchName(refs[0]))
		}
	}
	return c.Tr.DeleteRemoteBranch
}

func (flow *capturedBranchDeleteFlow) localReservationReason() *types.DisabledReason {
	if text := flow.localReservation(flow.initialLocal.Sources()); text != "" {
		return &types.DisabledReason{Text: text}
	}
	return nil
}

// localReservation says why a selected branch can't be deleted here, or is "".
func (flow *capturedBranchDeleteFlow) localReservation(sources []git_commands.BranchActionLocalDeleteSource) string {
	for _, source := range sources {
		if text := branchReservationText(flow.repository.c, "delete", source.Info.Name, source.Info.Reservation); text != "" {
			return text
		}
	}
	return ""
}

func combineDisabled(a, b *types.DisabledReason) *types.DisabledReason {
	if a != nil {
		return a
	}
	return b
}

// remoteReason says why the selected branches can't be deleted on a remote, or is nil.
func (flow *capturedBranchDeleteFlow) remoteReason() *types.DisabledReason {
	if text := flow.remoteProblem(); text != "" {
		return &types.DisabledReason{Text: text}
	}
	return nil
}

// remoteProblem is the first reason, in the order the user would fix them, why
// the remote branches can't be chosen. It is "" when they can.
func (flow *capturedBranchDeleteFlow) remoteProblem() string {
	c := flow.repository.c
	targets := flow.context.Targets()
	if len(flow.context.Remotes()) == 0 {
		return flow.noRemoteText()
	}
	untracked := 0
	for i := range targets {
		if flow.untracked(i) {
			untracked++
		}
	}
	switch {
	case untracked == 1 && len(targets) == 1:
		return fmt.Sprintf(c.Tr.BranchActionDeleteNoTracking, ShortBranchName(targets[0].SourceRef()))
	case untracked == 1:
		return fmt.Sprintf(c.Tr.BranchActionDeleteSomeNoTrackingOne, untracked, len(targets))
	case untracked > 1:
		return fmt.Sprintf(c.Tr.BranchActionDeleteSomeNoTrackingMany, untracked, len(targets))
	}
	for i, err := range flow.choiceErrors {
		if err != nil {
			return flow.inspectionProblem(i, err)
		}
	}
	return ""
}

func (flow *capturedBranchDeleteFlow) noRemoteText() string {
	c := flow.repository.c
	if key := c.CommandKeyLabel("remote.create", ""); key != "" {
		return fmt.Sprintf(c.Tr.BranchActionDeleteNoRemoteWithKey, key)
	}
	return c.Tr.BranchActionDeleteNoRemote
}

// untracked is true when a local branch tracks no remote branch: it has no
// tracking branch, or it tracks a local one.
func (flow *capturedBranchDeleteFlow) untracked(index int) bool {
	err := flow.choiceErrors[index]
	return errors.Is(err, git_commands.ErrBranchDeleteNoUpstream) || err == nil && flow.choices[index].Remote() == "."
}

// inspectionProblem says in the user's words why the remote branch of a
// selected branch can't be deleted.
func (flow *capturedBranchDeleteFlow) inspectionProblem(index int, err error) string {
	c := flow.repository.c
	var missing git_commands.BranchDeleteTrackingMissingError
	var unmapped git_commands.BranchDeleteUnmappedError
	switch {
	case errors.As(err, &missing):
		return fmt.Sprintf(c.Tr.BranchActionDeleteTrackingMissing, missing.Name, ShortBranchName(flow.context.Targets()[index].SourceRef()))
	case errors.As(err, &unmapped):
		return fmt.Sprintf(c.Tr.BranchActionDeleteUnmapped, unmapped.Name, unmapped.Remote)
	default:
		return err.Error()
	}
}

func (flow *capturedBranchDeleteFlow) deleteTitle(mode capturedBranchDeleteMode) string {
	c := flow.repository.c
	many := len(flow.context.Targets()) > 1
	switch mode {
	case capturedDeleteBoth:
		return lo.Ternary(many, c.Tr.DeleteLocalAndRemoteBranches, c.Tr.DeleteLocalAndRemoteBranch)
	case capturedDeleteRemote:
		return lo.Ternary(many, c.Tr.DeleteRemoteBranches, c.Tr.DeleteRemoteBranch)
	default:
		return lo.Ternary(many, c.Tr.DeleteLocalBranches, c.Tr.DeleteLocalBranch)
	}
}

// localPrompt asks about local branches whose commits would become unreachable.
func (flow *capturedBranchDeleteFlow) localPrompt(plan git_commands.BranchActionLocalDeletePlan) string {
	tr := flow.repository.c.Tr
	targets := flow.context.Targets()
	question := fmt.Sprintf(tr.BranchActionDeleteLocalQuestion, ShortBranchName(targets[0].SourceRef()))
	if len(targets) > 1 {
		question = fmt.Sprintf(tr.BranchActionDeleteLocalQuestionMany, len(targets)) + "\n\n" + strings.Join(flow.branchNames(), "\n")
	}
	return question + "\n\n" + unreachableText(tr, plan.Unreachable())
}

// remotePrompt asks about deleting the server branches, and about the local
// branches too in Both mode. The paragraphs are the question, the count of
// commits that would become unreachable (only when there are some), and the
// lease that each deletion is rejected by. The count is the plan's own, which
// covers the local branches in Both mode.
func (flow *capturedBranchDeleteFlow) remotePrompt(mode capturedBranchDeleteMode, plan git_commands.BranchActionRemoteDeletePlan) string {
	tr := flow.repository.c.Tr
	selections := plan.Selections()
	leases := plan.Leases()
	leaseOID := func(selection git_commands.BranchActionRemoteDeleteSelection) string {
		for _, lease := range leases {
			if lease.Remote == selection.Remote && lease.RemoteRef == selection.RemoteRef {
				return utils.ShortHash(lease.OID)
			}
		}
		return ""
	}
	var question string
	var lease string
	if len(selections) == 1 {
		selection := selections[0]
		remoteBranch := ShortBranchName(selection.RemoteRef)
		if mode == capturedDeleteBoth {
			question = fmt.Sprintf(tr.BranchActionDeleteBothQuestion, ShortBranchName(selection.Target.SourceRef()), remoteBranch, selection.Remote)
		} else {
			question = fmt.Sprintf(tr.BranchActionDeleteRemoteQuestion, remoteBranch, selection.Remote)
		}
		lease = fmt.Sprintf(tr.BranchActionDeleteLeaseOne, remoteBranch, selection.Remote, leaseOID(selection))
	} else {
		lines := lo.Map(selections, func(selection git_commands.BranchActionRemoteDeleteSelection, _ int) string {
			remoteBranch := ShortBranchName(selection.RemoteRef)
			if mode == capturedDeleteBoth {
				return fmt.Sprintf(tr.BranchActionDeleteBothLine, promptmark.Branch(ShortBranchName(selection.Target.SourceRef())), promptmark.RemoteBranch(remoteBranch), promptmark.Remote(selection.Remote), leaseOID(selection))
			}
			return fmt.Sprintf(tr.BranchActionDeleteRemoteLine, promptmark.RemoteBranch(remoteBranch), promptmark.Remote(selection.Remote), leaseOID(selection))
		})
		question = fmt.Sprintf(tr.BranchActionDeleteRemoteQuestionMany, len(selections))
		if mode == capturedDeleteBoth {
			question = fmt.Sprintf(tr.BranchActionDeleteBothQuestionMany, len(selections))
		}
		question += "\n\n" + strings.Join(lines, "\n")
		lease = tr.BranchActionDeleteLeaseMany
	}
	paragraphs := []string{question}
	if plan.Unreachable() > 0 {
		paragraphs = append(paragraphs, unreachableText(tr, plan.Unreachable()))
	}
	return strings.Join(append(paragraphs, lease), "\n\n")
}

// unreachableText counts the commits that a deletion leaves reachable from no
// branch. It is used only when there are some.
func unreachableText(tr *i18n.TranslationSet, count int) string {
	if count == 1 {
		return fmt.Sprintf(tr.BranchActionDeleteUnreachableOne, count)
	}
	return fmt.Sprintf(tr.BranchActionDeleteUnreachableMany, count)
}

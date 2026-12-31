package git_commands

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// SelectedCommitRebasePlan captures the target and the checked-out branch
// identity. Its fields are private so only preparation can authorize it.
type SelectedCommitRebasePlan struct {
	targetOID, headRef, headOID string
	ignoredPaths                []string
	ignoredFingerprint          string
	ignoredApproved             bool
	preserveMerges              bool
	rebased                     RebasedCommits
	mergeCommits                int
	prepared                    bool
}

func (plan SelectedCommitRebasePlan) TargetOID() string    { return plan.targetOID }
func (plan SelectedCommitRebasePlan) HeadRef() string      { return plan.headRef }
func (plan SelectedCommitRebasePlan) HeadOID() string      { return plan.headOID }
func (plan SelectedCommitRebasePlan) PreserveMerges() bool { return plan.preserveMerges }

// Rebased counts the commits that the rebase replays, and the published ones.
func (plan SelectedCommitRebasePlan) Rebased() RebasedCommits { return plan.rebased }

// Contained says that HEAD already contains the target commit.
func (plan SelectedCommitRebasePlan) Contained() bool { return plan.rebased.Contained }

// MergeCommits is the number of merge commits among the replayed commits.
func (plan SelectedCommitRebasePlan) MergeCommits() int { return plan.mergeCommits }

// IgnoredFiles returns a copy of ignored files which may collide with this rebase.
func (plan SelectedCommitRebasePlan) IgnoredFiles() []string {
	return slices.Clone(plan.ignoredPaths)
}

// WithIgnoredFilesApproved returns a copy recording explicit approval for the
// ignored-file risks found during preparation.
func (plan SelectedCommitRebasePlan) WithIgnoredFilesApproved() SelectedCommitRebasePlan {
	plan.ignoredApproved = true
	return plan
}

var (
	ErrSelectedCommitRebaseChanged   = errors.New("the rebase source changed; review it again before proceeding")
	ErrRebaseIgnoredApprovalRequired = errors.New("ignored files may be overwritten by this rebase; review and explicitly approve them first")
)

// PrepareSelectedCommitRebase captures an exact commit and current branch
// snapshot without changing repository state.
func (self *RebaseCommands) PrepareSelectedCommitRebase(targetOID string, preserveMerges bool) (SelectedCommitRebasePlan, error) {
	return self.prepareSelectedCommitRebase(targetOID, preserveMerges, true)
}

// prepareSelectedCommitRebase is PrepareSelectedCommitRebase. Without withIgnored it
// does not list the ignored-file risks, for a caller that lists its own risk range.
func (self *RebaseCommands) prepareSelectedCommitRebase(targetOID string, preserveMerges, withIgnored bool) (SelectedCommitRebasePlan, error) {
	branches := NewBranchCommands(self.GitCommon)
	if err := branches.validateLiteralCommitOID(targetOID); err != nil {
		return SelectedCommitRebasePlan{}, err
	}
	bare, err := branches.namedCheckoutContextIsBare()
	if err != nil {
		return SelectedCommitRebasePlan{}, err
	}
	if bare {
		return SelectedCommitRebasePlan{}, errors.New("Can't rebase: no branch is checked out.")
	}
	if err := self.rejectWorktreeOperation("start a rebase"); err != nil {
		return SelectedCommitRebasePlan{}, err
	}
	if err := self.requireCleanRebaseStart(); err != nil {
		return SelectedCommitRebasePlan{}, err
	}
	ref, oid, err := branches.namedCheckoutHead()
	if err != nil {
		return SelectedCommitRebasePlan{}, err
	}
	if ref == "" {
		return SelectedCommitRebasePlan{}, errors.New("Can't rebase: no branch is checked out.")
	}
	if oid == "" {
		return SelectedCommitRebasePlan{}, fmt.Errorf("Can't rebase: %s has no commits yet.", strings.TrimPrefix(ref, "refs/heads/"))
	}
	state, err := branches.readPlacementRef(ref)
	if err != nil {
		return SelectedCommitRebasePlan{}, err
	}
	if state.symbolic != "" {
		name, to := strings.TrimPrefix(ref, "refs/heads/"), strings.TrimPrefix(state.symbolic, "refs/heads/")
		return SelectedCommitRebasePlan{}, fmt.Errorf("Can't rebase: %s is a symbolic ref to %s. Use %s instead.", name, to, to)
	}
	if !state.exists || state.oid != oid {
		return SelectedCommitRebasePlan{}, ErrSelectedCommitRebaseChanged
	}
	if err := branches.validateLiteralCommitOID(oid); err != nil {
		return SelectedCommitRebasePlan{}, utils.BugError("current HEAD is not an existing commit: %v", err)
	}
	occupation, err := branches.branchOccupancy(ref, true)
	if err != nil {
		return SelectedCommitRebasePlan{}, err
	}
	if occupation != nil {
		return SelectedCommitRebasePlan{}, BranchReservedError{Name: strings.TrimPrefix(ref, "refs/heads/"), Reservation: occupation.reservation()}
	}
	targetOID = strings.ToLower(targetOID)
	var ignoredPaths []string
	var fingerprint string
	if withIgnored {
		ignoredPaths, fingerprint, err = self.selectedCommitRebaseIgnoredPaths(targetOID, oid)
		if err != nil {
			return SelectedCommitRebasePlan{}, err
		}
	}
	countRebased := branches.countSingleLineRebase
	if preserveMerges {
		countRebased = branches.CountRebasedCommitsOnto
	}
	rebased, err := countRebased(targetOID)
	if err != nil {
		return SelectedCommitRebasePlan{}, err
	}
	mergeCommits, err := branches.countRebasedMergeCommits(targetOID)
	if err != nil {
		return SelectedCommitRebasePlan{}, err
	}
	return SelectedCommitRebasePlan{
		targetOID: targetOID, headRef: ref, headOID: oid,
		ignoredPaths: ignoredPaths, ignoredFingerprint: fingerprint, preserveMerges: preserveMerges,
		rebased: rebased, mergeCommits: mergeCommits, prepared: true,
	}, nil
}

// SelectedCommitRebaseCommand revalidates a prepared snapshot and builds the
// explicit, non-interactive Git command. The caller controls when it runs.
func (self *RebaseCommands) SelectedCommitRebaseCommand(plan SelectedCommitRebasePlan) (*oscommands.CmdObj, error) {
	if !plan.prepared {
		return nil, utils.BugError("the selected-commit rebase plan was not prepared by this repository instance")
	}
	fresh, err := self.PrepareSelectedCommitRebase(plan.targetOID, plan.preserveMerges)
	if err != nil {
		return nil, err
	}
	if fresh.targetOID != plan.targetOID || fresh.headRef != plan.headRef || fresh.headOID != plan.headOID ||
		fresh.preserveMerges != plan.preserveMerges || !slices.Equal(fresh.ignoredPaths, plan.ignoredPaths) ||
		fresh.ignoredFingerprint != plan.ignoredFingerprint || fresh.rebased != plan.rebased || fresh.mergeCommits != plan.mergeCommits {
		return nil, ErrSelectedCommitRebaseChanged
	}
	if len(fresh.ignoredPaths) > 0 && !plan.ignoredApproved {
		return nil, ErrRebaseIgnoredApprovalRequired
	}
	args := NewGitCmd("rebase").Config("rebase.updateRefs=false").Arg("--no-autostash", "--no-fork-point", "--no-autosquash")
	if plan.preserveMerges {
		args.Arg("--rebase-merges=no-rebase-cousins")
	} else {
		args.Arg("--no-rebase-merges")
	}
	args.Arg(plan.targetOID + "^{commit}")
	return self.cmd.New(args.ToArgv()).DisableLockRetries().SetWd(self.repoPaths.WorktreePath()), nil
}

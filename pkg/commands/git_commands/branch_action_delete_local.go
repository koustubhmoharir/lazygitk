package git_commands

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// BranchActionLocalDeleteSource is native inspection data for a selected local branch.
type BranchActionLocalDeleteSource struct {
	Target BranchActionTarget
	Info   BranchSyncInfo
}

// BranchActionLocalDeletePlan is an opaque, read-only review snapshot. Its
// unreachable count is the number of commits that the selected branches reach
// and no remaining local or remote-tracking branch reaches.
type BranchActionLocalDeletePlan struct {
	owner           *GitCommon
	targets         []BranchActionTarget
	excludedRefs    []string
	sources         []BranchActionLocalDeleteSource
	unreachable     int
	configSignature string
	forceApproved   bool
	prepared        bool
}

func (plan BranchActionLocalDeletePlan) Sources() []BranchActionLocalDeleteSource {
	return slices.Clone(plan.sources)
}

// Unreachable is the number of commits that deleting the sources would leave
// reachable from no branch.
func (plan BranchActionLocalDeletePlan) Unreachable() int {
	return plan.unreachable
}

func (plan BranchActionLocalDeletePlan) WithForceApproved() BranchActionLocalDeletePlan {
	plan.forceApproved = true
	return plan
}

// PrepareBranchActionLocalDelete inspects the targets. excludedRefs are the
// remote-tracking refs that a companion remote deletion removes, so they do
// not keep commits reachable.
func (self *BranchCommands) PrepareBranchActionLocalDelete(targets []BranchActionTarget, excludedRefs []string) (BranchActionLocalDeletePlan, error) {
	if len(targets) == 0 {
		return BranchActionLocalDeletePlan{}, utils.BugError("local deletion was given no branch")
	}
	plan := BranchActionLocalDeletePlan{owner: self.GitCommon, targets: slices.Clone(targets), excludedRefs: slices.Clone(excludedRefs), prepared: true}
	seen := map[string]bool{}
	for _, target := range targets {
		if target.owner != self.GitCommon || !strings.HasPrefix(target.sourceRef, "refs/heads/") {
			return BranchActionLocalDeletePlan{}, utils.BugError("local deletion requires a captured local branch from this repository")
		}
		if seen[target.sourceRef] {
			return BranchActionLocalDeletePlan{}, utils.BugError("duplicate local branch target %q", target.sourceRef)
		}
		seen[target.sourceRef] = true
		if target.headRef != targets[0].headRef || target.headOID != targets[0].headOID {
			return BranchActionLocalDeletePlan{}, ErrBranchActionChanged
		}
		if err := self.CheckBranchActionTarget(target); err != nil {
			return BranchActionLocalDeletePlan{}, err
		}
		name := strings.TrimPrefix(target.sourceRef, "refs/heads/")
		info, err := (&SyncCommands{GitCommon: self.GitCommon}).InspectBranchSync(name)
		if err != nil {
			return BranchActionLocalDeletePlan{}, err
		}
		if info.FullRef != target.sourceRef || info.OID != target.sourceOID || info.HeadRef != target.headRef || info.HeadOID != target.headOID {
			return BranchActionLocalDeletePlan{}, ErrBranchActionChanged
		}
		occupancy, err := self.branchPlacementOccupancy(target.sourceRef)
		if err != nil {
			return BranchActionLocalDeletePlan{}, err
		}
		info.Reservation = BranchSyncReservation{}
		if occupancy != nil {
			info.Reservation = occupancy.reservation()
		}
		plan.sources = append(plan.sources, BranchActionLocalDeleteSource{Target: target, Info: info})
	}
	config, err := self.deleteConfigSignature()
	if err != nil {
		return BranchActionLocalDeletePlan{}, err
	}
	plan.configSignature = config
	starts, deleted := plan.countInputs()
	plan.unreachable, err = self.countUnreachableCommits(starts, deleted)
	if err != nil {
		return BranchActionLocalDeletePlan{}, err
	}
	for _, target := range targets {
		if err := self.CheckBranchActionTarget(target); err != nil {
			return BranchActionLocalDeletePlan{}, err
		}
	}
	return plan, nil
}

// countInputs are the starting commits and the deleted refs of the local
// count: the selected branches, and the excluded refs of a companion deletion.
func (plan BranchActionLocalDeletePlan) countInputs() (starts []string, deleted []string) {
	for _, source := range plan.sources {
		starts = append(starts, source.Info.OID)
		deleted = append(deleted, source.Info.FullRef)
	}
	return starts, append(deleted, plan.excludedRefs...)
}

// countUnreachableCommits counts the commits reachable from starts and from no
// branch that remains: every local and remote-tracking branch except the
// deleted refs. The starts are commit IDs. Symbolic refs such as origin/HEAD
// are skipped: they only name other refs. Tags, stashes and a detached HEAD
// are not branches. The keep commits are commit IDs that stay reachable whatever
// the deleted refs point to, such as the new tip of a branch that is moved.
func (self *BranchCommands) countUnreachableCommits(starts []string, deletedRefs []string, keep ...string) (int, error) {
	return countUnreachableCommitsInRefs(self.GitCommon, []string{"refs/heads", "refs/remotes"}, starts, deletedRefs, keep...)
}

// countUnreachableCommitsInRefs is countUnreachableCommits over the refs of the
// given namespaces: every ref in them except the deleted ones keeps its commit
// reachable. The refs are fed to rev-list on stdin, so many do not overflow the
// command line. A start or a ref may be a tag object: rev-list peels it to its
// commit, and a tag of a blob or a tree counts as no commit.
func countUnreachableCommitsInRefs(common *GitCommon, namespaces []string, starts []string, deletedRefs []string, keep ...string) (int, error) {
	deleted := map[string]bool{}
	for _, ref := range deletedRefs {
		deleted[ref] = true
	}
	output, _, err := common.cmd.New(NewGitCmd("for-each-ref").Arg("--format=%(refname)%00%(objectname)%00%(symref)").Arg(namespaces...).ToArgv()).
		SetWd(common.repoPaths.WorktreePath()).DontLog().RunWithOutputs()
	if err != nil {
		return 0, err
	}
	var input strings.Builder
	for _, oid := range starts {
		input.WriteString(oid + "\n")
	}
	for _, oid := range keep {
		input.WriteString("^" + oid + "\n")
	}
	for _, record := range strings.Split(trimTerminalLineEnding(output), "\n") {
		if record == "" {
			continue
		}
		fields := strings.Split(record, "\x00")
		if len(fields) != 3 {
			return 0, fmt.Errorf("malformed ref query output")
		}
		if fields[2] != "" || deleted[fields[0]] {
			continue
		}
		input.WriteString("^" + fields[1] + "\n")
	}
	output, _, err = common.cmd.New(NewGitCmd("rev-list").Arg("--count", "--stdin").ToArgv()).
		SetWd(common.repoPaths.WorktreePath()).SetStdin(input.String()).DontLog().RunWithOutputs()
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(trimTerminalLineEnding(output))
}

func (self *BranchCommands) deleteConfigSignature() (string, error) {
	entries, err := (&SyncCommands{GitCommon: self.GitCommon}).branchSyncConfigEntries()
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, entry := range entries {
		writeBranchSyncConfigEntry(h, entry)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// CheckBranchActionLocalDeleteReview validates inspection data without
// authorizing deletion. Occupied sources remain inspectable so the GUI can
// offer remote-only deletion while disabling local deletion.
func (self *BranchCommands) CheckBranchActionLocalDeleteReview(plan BranchActionLocalDeletePlan) error {
	fresh, err := self.refreshBranchActionLocalDeleteReview(plan)
	if err != nil {
		return err
	}
	if !plan.sameReview(fresh) {
		return ErrBranchActionChanged
	}
	return nil
}

// sameReview accepts a smaller unreachable count than the reviewed one, which
// loses less history. A larger one means commits lost their other branches
// after review, so the reviewed approval does not cover them.
func (plan BranchActionLocalDeletePlan) sameReview(fresh BranchActionLocalDeletePlan) bool {
	return fresh.configSignature == plan.configSignature && slices.Equal(fresh.sources, plan.sources) && fresh.unreachable <= plan.unreachable
}

func (self *BranchCommands) refreshBranchActionLocalDeleteReview(plan BranchActionLocalDeletePlan) (BranchActionLocalDeletePlan, error) {
	if plan.owner != self.GitCommon || !plan.prepared {
		return BranchActionLocalDeletePlan{}, utils.BugError("local delete plan was not prepared by this repository instance")
	}
	return self.PrepareBranchActionLocalDelete(plan.targets, plan.excludedRefs)
}

func (self *BranchCommands) BranchActionLocalDeleteCommand(plan BranchActionLocalDeletePlan) (*oscommands.CmdObj, error) {
	// Reprepare from captured inputs to keep upstream metadata and the commit count fresh.
	fresh, err := self.refreshBranchActionLocalDeleteReview(plan)
	if err != nil {
		return nil, err
	}
	for _, source := range fresh.sources {
		if source.Info.Reservation.Kind != "" {
			return nil, fmt.Errorf("branch %q is reserved by %s", source.Info.Name, source.Info.Reservation.Kind)
		}
	}
	if !plan.sameReview(fresh) {
		return nil, ErrBranchActionChanged
	}
	if fresh.unreachable > 0 && !plan.forceApproved {
		return nil, utils.BugError("deleting %d unreachable commits was not approved", fresh.unreachable)
	}
	args := []string{"-D", "--"}
	for _, source := range fresh.sources {
		args = append(args, source.Info.Name)
	}
	return self.cmd.New(NewGitCmd("branch").Arg(args...).ToArgv()).SetWd(self.repoPaths.WorktreePath()).DisableLockRetries(), nil
}

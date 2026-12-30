package git_commands

import (
	"errors"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// ErrBranchRenameExists and ErrBranchRenameConfigured refuse a destination
// that a branch already has, or that Git's configuration already has settings
// for. The flow tells the user what to do; they are not changed here.
var (
	ErrBranchRenameExists     = errors.New("the destination branch already exists")
	ErrBranchRenameConfigured = errors.New("the destination branch already has configuration")
)

// BranchRenamePlan is an immutable approval to rename one literal local branch.
type BranchRenamePlan struct {
	owner                 *GitCommon
	oldName, newName, oid string
	needsUpdate, prepared bool
}

func (plan BranchRenamePlan) OldName() string   { return plan.oldName }
func (plan BranchRenamePlan) NewName() string   { return plan.newName }
func (plan BranchRenamePlan) SourceOID() string { return plan.oid }
func (plan BranchRenamePlan) NeedsUpdate() bool { return plan.needsUpdate }

// PrepareBranchRename captures a literal source and a currently unused target.
func (self *SyncCommands) PrepareBranchRename(oldName, expectedOID, newName string) (BranchRenamePlan, error) {
	if !IsFullObjectID(expectedOID) {
		return BranchRenamePlan{}, utils.BugError("the rename source is not a full object ID")
	}
	branches := NewBranchCommands(self.GitCommon)
	if err := branches.validatePlacementBranchName(newName); err != nil {
		return BranchRenamePlan{}, err
	}
	info, err := self.InspectBranchSync(oldName)
	if err != nil {
		return BranchRenamePlan{}, err
	}
	expectedOID = strings.ToLower(expectedOID)
	if info.OID != expectedOID {
		return BranchRenamePlan{}, ErrBranchSyncChanged
	}
	plan := BranchRenamePlan{owner: self.GitCommon, oldName: oldName, newName: newName, oid: expectedOID, needsUpdate: oldName != newName, prepared: true}
	if !plan.needsUpdate {
		return plan, nil
	}
	if info.Reservation.Kind != "" && info.Reservation.Kind != "checkout" {
		return BranchRenamePlan{}, BranchReservedError{Name: oldName, Reservation: info.Reservation}
	}
	target, err := branches.readPlacementRef("refs/heads/" + newName)
	if err != nil {
		return BranchRenamePlan{}, err
	}
	if target.exists || target.symbolic != "" {
		return BranchRenamePlan{}, ErrBranchRenameExists
	}
	entries, err := self.branchSyncConfigEntries()
	if err != nil {
		return BranchRenamePlan{}, err
	}
	if branchRenameHasDestinationConfig(entries, newName) {
		return BranchRenamePlan{}, ErrBranchRenameConfigured
	}
	return plan, nil
}

func branchRenameHasDestinationConfig(entries []branchSyncConfigEntry, name string) bool {
	prefix := "branch." + name + "."
	for _, entry := range entries {
		remainder, ok := strings.CutPrefix(entry.key, prefix)
		if ok && remainder != "" && !strings.ContainsRune(remainder, '.') {
			return true
		}
	}
	return false
}

// ApplyBranchRename rechecks approval, then invokes native Git exactly once.
func (self *SyncCommands) ApplyBranchRename(plan BranchRenamePlan) error {
	if !plan.prepared {
		return utils.BugError("the branch rename plan was not prepared by this repository instance")
	}
	if plan.owner != self.GitCommon {
		return utils.BugError("the branch rename plan belongs to a different repository instance")
	}
	fresh, err := self.PrepareBranchRename(plan.oldName, plan.oid, plan.newName)
	if err != nil {
		// A destination that appeared after the approval is a change, not a refusal of the new name.
		if errors.Is(err, ErrBranchRenameExists) || errors.Is(err, ErrBranchRenameConfigured) {
			return ErrBranchSyncChanged
		}
		return err
	}
	if fresh != plan {
		return ErrBranchSyncChanged
	}
	if !plan.needsUpdate {
		return nil
	}
	cmd := self.cmd.New(NewGitCmd("branch").Arg("--move", "--", plan.oldName, plan.newName).ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DisableLockRetries()
	return cmd.Run()
}

package git_commands

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// BranchActionResetCommand resets current HEAD, never the selected source ref.
// Hard reset remains a destructive choice requiring explicit UI approval.
// A hard reset also needs approvedFingerprint, the fingerprint of the untracked and
// ignored risks the user reviewed (HardResetIgnoredRisks). The risks are recomputed
// here, and a different list is refused with ResetIgnoredRiskError. With
// hasSubmodules, submodule.recurse must not let a hard reset force them.
// asked, when not nil, holds the ResetFacts that the user was asked about. The
// reset is refused with ResetFactsChangedError when they no longer hold, and with
// ResetRefusedError when Git would refuse it. Nil skips both checks.
// Validation is read-only; the command runs once using the reviewed commit.
func (self *BranchCommands) BranchActionResetCommand(target BranchActionTarget, strength, approvedFingerprint string, hasSubmodules bool, asked *ResetFacts) (*oscommands.CmdObj, error) {
	switch strength {
	case "soft", "mixed", "hard":
	default:
		return nil, utils.BugError("unknown reset mode %q", strength)
	}
	if err := self.CheckBranchActionTarget(target); err != nil {
		return nil, err
	}
	if target.HeadRef() != "" && target.HeadOID() != target.SourceOID() {
		occupation, err := self.branchOtherWorktreeOccupancy(target.HeadRef())
		if err != nil {
			return nil, err
		}
		if occupation != nil {
			return nil, BranchReservedError{Name: strings.TrimPrefix(target.HeadRef(), "refs/heads/"), Reservation: occupation.reservation()}
		}
	}
	if asked != nil {
		fresh, err := self.ResetFactsFor(target)
		if err != nil {
			return nil, err
		}
		if strength == "soft" && fresh.SoftRefused != "" {
			return nil, &ResetRefusedError{Reason: fresh.SoftRefused}
		}
		if asked.ChangedFor(strength, fresh) {
			return nil, &ResetFactsChangedError{Fresh: fresh}
		}
	}
	if strength == "hard" {
		paths, fingerprint, err := self.hardResetRisks(target.SourceOID())
		if err != nil {
			return nil, err
		}
		if fingerprint != approvedFingerprint {
			return nil, &ResetIgnoredRiskError{Paths: paths, Fingerprint: fingerprint}
		}
	}
	args := NewGitCmd("reset").Arg("--"+strength).
		ArgIf(strength == "hard" && hasSubmodules, "--no-recurse-submodules").
		Arg(target.SourceOID()+"^{commit}", "--")
	return self.cmd.New(args.ToArgv()).SetWd(self.repoPaths.WorktreePath()).
		AddEnvVars("GIT_TERMINAL_PROMPT=0").DisableLockRetries(), nil
}

package git_commands

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Fork: what a reset of the current HEAD depends on, read from Git on a worker
// and shown in the reset's question. A reset asked with these facts runs only
// while they still hold, up to the fewer unreachable commits and the other
// changes that the question already names (see ChangedFor).

// ResetFacts is the state that a reset of the current HEAD to a captured target
// depends on.
type ResetFacts struct {
	// Unreachable counts the commits of HEAD that the reset leaves on no branch,
	// keeping the target's own. It is 0 when HEAD does not move.
	Unreachable int
	// TrackedChanges says that something is staged, or that a tracked file other than
	// a submodule has unstaged changes.
	TrackedChanges bool
	// StagedChanges says that the index differs from HEAD, also in a submodule's commit.
	StagedChanges bool
	// Operation is the merge, cherry-pick or revert that a mixed or hard reset
	// ends, or "" when none is ended. A cherry-pick or revert that still has
	// picks to make after the current one is not ended.
	Operation string
	// SoftEnds says that a soft reset ends Operation too. Git refuses a soft
	// reset while a merge is in progress or files have conflicts, so this holds
	// only for a resolved cherry-pick or revert.
	SoftEnds bool
	// SoftRefused is why Git refuses a soft reset: "merge" while a merge is in
	// progress, "conflicts" when files have conflicts, or "" when it does not.
	SoftRefused string
}

// Ends is the operation that a reset in mode ends, or "".
func (facts ResetFacts) Ends(mode string) string {
	switch mode {
	case "mixed", "hard":
		return facts.Operation
	case "soft":
		if facts.SoftEnds {
			return facts.Operation
		}
	}
	return ""
}

// ChangedFor reports whether a reset in mode, asked with facts, must be asked
// again with fresh. Fewer unreachable commits than asked is not a change, and
// neither is the loss of tracked changes; more of either is, and so is an
// operation that started, or ended, after the question.
func (facts ResetFacts) ChangedFor(mode string, fresh ResetFacts) bool {
	if fresh.Unreachable > facts.Unreachable {
		return true
	}
	if mode == "hard" && fresh.TrackedChanges && !facts.TrackedChanges {
		return true
	}
	return fresh.Ends(mode) != facts.Ends(mode)
}

// ResetFactsChangedError reports that a reset was asked with facts that no longer
// hold. Nothing has run. Fresh are the facts now; the caller asks again with them.
type ResetFactsChangedError struct {
	Fresh ResetFacts
}

func (err *ResetFactsChangedError) Error() string {
	return "the facts of this reset changed; review the reset again"
}

// ResetRefusedError reports that Git refuses the reset itself, as for a soft
// reset during a merge or with conflicts. Nothing has run.
type ResetRefusedError struct {
	Reason string
}

func (err *ResetRefusedError) Error() string {
	return "reset refused: " + err.Reason
}

// ResetFactsFor reads the facts of a reset of HEAD to target. It writes nothing.
func (self *BranchCommands) ResetFactsFor(target BranchActionTarget) (ResetFacts, error) {
	if err := self.CheckBranchActionTarget(target); err != nil {
		return ResetFacts{}, err
	}
	var facts ResetFacts
	var err error
	if target.HeadOID() != "" && target.HeadOID() != target.SourceOID() {
		var deleted []string
		if target.HeadRef() != "" {
			deleted = []string{target.HeadRef()}
		}
		count, err := self.countUnreachableCommits([]string{target.HeadOID()}, deleted, target.SourceOID())
		if err != nil {
			return ResetFacts{}, err
		}
		facts.Unreachable = count
	}
	if facts.TrackedChanges, err = self.TrackedChangesPresent(); err != nil {
		return ResetFacts{}, err
	}
	if facts.StagedChanges, err = self.stagedChangesPresent(); err != nil {
		return ResetFacts{}, err
	}
	// A staged submodule commit is a change that a hard reset loses too.
	facts.TrackedChanges = facts.TrackedChanges || facts.StagedChanges
	if err := self.readResetOperation(&facts); err != nil {
		return ResetFacts{}, err
	}
	return facts, nil
}

// stagedChangesPresent reports whether the index differs from HEAD. A staged submodule
// commit counts, whatever diff.ignoreSubmodules says.
func (self *BranchCommands) stagedChangesPresent() (bool, error) {
	output, err := self.cmd.New(NewGitCmd("diff").Arg("--cached", "--name-only", "-z", "--ignore-submodules=none").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutput()
	if err != nil {
		return false, fmt.Errorf("check staged changes: %w", err)
	}
	return output != "", nil
}

// readResetOperation sets the operation and refusal fields of facts from the Git
// directory and from the unmerged paths of the index.
func (self *BranchCommands) readResetOperation(facts *ResetFacts) error {
	gitDir := self.repoPaths.WorktreeGitDirPath()
	merging, err := pathExists(filepath.Join(gitDir, "MERGE_HEAD"))
	if err != nil {
		return err
	}
	cherryPicking, err := pathExists(filepath.Join(gitDir, "CHERRY_PICK_HEAD"))
	if err != nil {
		return err
	}
	reverting, err := pathExists(filepath.Join(gitDir, "REVERT_HEAD"))
	if err != nil {
		return err
	}
	output, err := self.cmd.New(NewGitCmd("ls-files").Arg("--unmerged", "-z").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutput()
	if err != nil {
		return fmt.Errorf("list unmerged paths: %w", err)
	}
	conflicts := output != ""
	switch {
	case merging:
		facts.Operation, facts.SoftRefused = "merge", "merge"
	case cherryPicking || reverting:
		// The current pick is ended by a reset only when no pick follows it.
		remaining, err := sequencerEntries(gitDir)
		if err != nil {
			return err
		}
		if remaining <= 1 {
			facts.Operation = "cherry-pick"
			if reverting {
				facts.Operation = "revert"
			}
		}
	}
	if facts.SoftRefused == "" && conflicts {
		facts.SoftRefused = "conflicts"
	}
	facts.SoftEnds = facts.Operation != "" && facts.Operation != "merge" && facts.SoftRefused == ""
	return nil
}

// sequencerEntries counts the picks that sequencer/todo still lists.
func sequencerEntries(gitDir string) (int, error) {
	content, err := os.ReadFile(filepath.Join(gitDir, "sequencer", "todo"))
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read sequencer todo: %w", err)
	}
	count := 0
	for _, line := range strings.Split(string(content), "\n") {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "#") {
			count++
		}
	}
	return count, nil
}

func pathExists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, fmt.Errorf("inspect %s: %w", filepath.Base(path), err)
}

// ErrResetNoCommit reports that HEAD has no commit to reset to, as on an unborn branch.
var ErrResetNoCommit = errors.New("HEAD has no commit yet")

// PrepareBranchActionHead captures HEAD itself as the source of a reset to HEAD,
// as the hard reset of the Files pane does. The source is the commit, not the
// branch, so that a reset to it names no branch.
func (self *BranchCommands) PrepareBranchActionHead() (BranchActionTarget, error) {
	headRef, headOID, err := self.namedCheckoutHead()
	if err != nil {
		return BranchActionTarget{}, err
	}
	if headOID == "" {
		return BranchActionTarget{}, ErrResetNoCommit
	}
	return BranchActionTarget{owner: self.GitCommon, sourceRef: headOID, sourceOID: headOID, headRef: headRef, headOID: headOID}, nil
}

package git_commands

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
)

// Paths below are relative to the parent's worktree with forward slashes; ""
// is the worktree itself.

// SubmoduleState describes one checked-out submodule.
type SubmoduleState struct {
	Path string
	// Recorded is the commit in the containing repository's index. It is empty
	// when that entry is conflicted.
	Recorded string
	// Head is empty when the submodule has no commit yet.
	Head string
	// Branch is empty when HEAD is detached.
	Branch string
	// Submodules holds the checked-out submodules of this one.
	Submodules []SubmoduleState

	// name is the key of the submodule's configuration, empty when .gitmodules
	// no longer lists it.
	name string
	// kept is set by Keeping.
	kept bool
}

// InSync reports whether the submodule and all checked-out ones below it are at
// their recorded commits.
func (self SubmoduleState) InSync() bool {
	return self.Recorded != "" && self.Head == self.Recorded &&
		!slices.ContainsFunc(self.Submodules, func(child SubmoduleState) bool { return !child.InSync() })
}

// SubmoduleSnapshot is the state of the checked-out submodules before an
// operation.
type SubmoduleSnapshot []SubmoduleState

// Keeping marks the top-level submodules that are, or contain, one of the
// paths, so that FollowSubmodules leaves them exactly as they are.
func (self SubmoduleSnapshot) Keeping(paths []string) SubmoduleSnapshot {
	result := slices.Clone(self)
	for i, state := range result {
		result[i].kept = slices.ContainsFunc(paths, func(p string) bool {
			return p == state.Path || strings.HasPrefix(p, state.Path+"/")
		})
	}
	return result
}

type SubmoduleFollowFailure struct {
	Path string
	Err  error
}

// SubmoduleFollowResult says what happened to the submodules whose recorded
// commit an operation changed.
type SubmoduleFollowResult struct {
	Moved     []string
	LeftAlone []SubmoduleLeftAlone
	Failed    []SubmoduleFollowFailure
}

// SubmoduleLeftAloneReason says why a submodule was not moved to its newly
// recorded commit.
type SubmoduleLeftAloneReason int

const (
	// SubmoduleLeftAloneUnknown is for a submodule that had a conflict or no
	// commit before, which the reasons below do not describe.
	SubmoduleLeftAloneUnknown SubmoduleLeftAloneReason = iota
	// SubmoduleLeftAloneElsewhere is for one that was at another commit than its
	// recorded one before.
	SubmoduleLeftAloneElsewhere
	// SubmoduleLeftAloneInside is for one whose own commit was recorded before,
	// but a submodule inside it was not.
	SubmoduleLeftAloneInside
	// SubmoduleLeftAloneKept is for one whose changes were kept by choice.
	SubmoduleLeftAloneKept
)

// SubmoduleLeftAlone is a submodule whose recorded commit an operation changed,
// and that is still at its own commit.
type SubmoduleLeftAlone struct {
	Path   string
	Reason SubmoduleLeftAloneReason
	// Inner is the submodule below Path that was not at its recorded commit, for
	// SubmoduleLeftAloneInside.
	Inner string
	// Head is the commit that Path is at, and Recorded the commit it is recorded
	// at now. Head is "" when it has no commit.
	Head     string
	Recorded string
	// Counted says that Ahead and Behind were counted, against Recorded, which
	// the submodule has.
	Counted       bool
	Ahead, Behind int
}

// SubmoduleRecordedIn says which of the parent's records of a submodule's
// commit an inspection compares with.
type SubmoduleRecordedIn int

const (
	// SubmoduleInIndex is what an update checks out.
	SubmoduleInIndex SubmoduleRecordedIn = iota
	// SubmoduleInHead is what discarding the parent's changes returns to.
	SubmoduleInHead
)

// SubmoduleLeftBehind counts the commits of the submodule at Path that only its
// detached HEAD keeps reachable.
type SubmoduleLeftBehind struct {
	Path  string
	Count int
}

// SubmoduleUpdateInspection describes what updating one submodule would do.
type SubmoduleUpdateInspection struct {
	Recorded string
	// Subject is empty when the submodule lacks the recorded commit.
	Subject string
	// Head is empty when the submodule is not checked out.
	Head    string
	Differs bool
	// Dirty ignores the submodule's own submodules.
	Dirty bool
	// LeftBehind lists the submodule and those below it that an update would
	// move away from commits on no branch.
	LeftBehind []SubmoduleLeftBehind
	// Staged and Conflicted describe the index, and are only read when
	// comparing with HEAD.
	Staged     bool
	Conflicted bool
	// Unstage lists the staged submodule commits in the submodule and below
	// it, and is only read when comparing with HEAD.
	Unstage []SubmoduleStagedCommits
	// Replaced refuses a discard that would delete or write into the folder of
	// a nested submodule. It is only read when comparing with HEAD.
	Replaced error
}

// CaptureSubmodules records the state that FollowSubmodules compares against.
// It only reads.
func (self *SubmoduleCommands) CaptureSubmodules() (SubmoduleSnapshot, error) {
	if self.repoPaths.WorktreePath() == "" {
		return nil, nil
	}
	return self.readSubmodules("")
}

// FollowSubmodules updates the submodules that were in sync before an operation
// that changed their recorded commit, unless that would disturb an operation in
// progress or leave commits on no branch. It runs several processes and may fetch,
// so call it from a worker.
func (self *SubmoduleCommands) FollowSubmodules(snapshot SubmoduleSnapshot, task gocui.Task) SubmoduleFollowResult {
	result := SubmoduleFollowResult{}
	if len(snapshot) == 0 {
		return result
	}
	paths := make([]string, len(snapshot))
	for i, state := range snapshot {
		paths[i] = state.Path
	}
	recorded, err := self.submoduleGitlinks("", paths)
	if err != nil {
		for _, p := range paths {
			result.Failed = append(result.Failed, SubmoduleFollowFailure{Path: p, Err: err})
		}
		return result
	}

	for _, before := range snapshot {
		oid := recorded[before.Path]
		if oid == "" || oid == before.Recorded {
			continue
		}
		moved, leftAlone, err := self.followSubmodule(before, oid, task)
		switch {
		case err != nil:
			result.Failed = append(result.Failed, SubmoduleFollowFailure{Path: before.Path, Err: err})
		case leftAlone != nil:
			result.LeftAlone = append(result.LeftAlone, *leftAlone)
		case moved:
			result.Moved = append(result.Moved, before.Path)
		}
	}
	return result
}

// followSubmodule moves one submodule to recorded, or says why it does not. It
// returns what it left alone, and nil for a submodule that was moved or failed.
func (self *SubmoduleCommands) followSubmodule(before SubmoduleState, recorded string, task gocui.Task) (moved bool, leftAlone *SubmoduleLeftAlone, err error) {
	checkedOut, err := self.submoduleCheckedOut(before.Path)
	if err != nil || !checkedOut {
		return false, nil, err
	}
	head, err := self.submoduleHead(before.Path)
	if err != nil {
		return false, nil, err
	}
	// Not even its branch is chosen anew.
	if before.kept {
		if head == recorded {
			return false, nil, nil
		}
		return false, self.leftAloneAt(before, SubmoduleLeftAloneKept, head, recorded), nil
	}
	// The operation may have moved it itself, as with submodule.recurse.
	if head == recorded {
		self.attachSubmodules("", before.Path, &before)
		return false, nil, nil
	}
	if !before.InSync() {
		reason, inner := SubmoduleLeftAloneUnknown, ""
		if before.Recorded != "" && head != "" {
			reason, inner = leftAloneReasonBefore(before)
		}
		left := self.leftAloneAt(before, reason, head, recorded)
		left.Inner = inner
		return false, left, nil
	}

	state, found, err := self.currentSubmodule("", before.Path)
	if err != nil || !found {
		return false, nil, err
	}
	// Git will not move it, so there is nothing to report either.
	if skipped, err := self.submoduleUpdateSkipped("", state); err != nil || skipped {
		return false, nil, err
	}
	if err := self.rejectSubmoduleOperations(state); err != nil {
		return false, nil, err
	}
	if err := self.rejectAbandoningCommits(state, recorded); err != nil {
		return false, nil, err
	}

	updateErr := self.updateSubmodule("", before.Path, false, task)
	// A failure in a nested submodule can leave this one already moved.
	self.attachSubmodules("", before.Path, &before)
	if updateErr != nil {
		return false, nil, updateErr
	}
	// Git succeeds without moving it when the configuration says to skip it.
	newHead, err := self.submoduleHead(before.Path)
	return err == nil && newHead != head, nil, err
}

// leftAloneReasonBefore says why a submodule that has a commit and is recorded
// at one was not in step before. inner is the submodule below it that was not
// at its recorded commit, when it is the reason.
func leftAloneReasonBefore(before SubmoduleState) (reason SubmoduleLeftAloneReason, inner string) {
	if before.Head != before.Recorded {
		return SubmoduleLeftAloneElsewhere, ""
	}
	inner, _ = outOfStepBelow(before)
	return SubmoduleLeftAloneInside, inner
}

// outOfStepBelow is the first submodule below state, in path order, that is not
// at its recorded commit. A submodule below one that is at its own commit is
// named by the one of its own children that is out of step.
func outOfStepBelow(state SubmoduleState) (string, bool) {
	for _, child := range state.Submodules {
		if child.InSync() {
			continue
		}
		if child.Head == child.Recorded {
			if inner, found := outOfStepBelow(child); found {
				return inner, true
			}
		}
		return child.Path, true
	}
	return "", false
}

// leftAloneAt describes a submodule that stays at head, where recorded is
// recorded now. Its commits are counted against recorded when it has that
// commit.
func (self *SubmoduleCommands) leftAloneAt(before SubmoduleState, reason SubmoduleLeftAloneReason, head, recorded string) *SubmoduleLeftAlone {
	left := &SubmoduleLeftAlone{Path: before.Path, Reason: reason, Head: head, Recorded: recorded}
	if head == "" || recorded == "" {
		left.Reason = SubmoduleLeftAloneUnknown
		return left
	}
	// The counts are left out when they can't be read: the reason is what matters.
	if present, err := self.submoduleHasCommit(before.Path, recorded); err != nil || !present {
		return left
	}
	output, err := self.submoduleOutput(before.Path, NewGitCmd("rev-list").
		Arg("--left-right", "--count", head+"..."+recorded, "--"))
	if err != nil {
		return left
	}
	var ahead, behind int
	if _, err := fmt.Sscan(output, &ahead, &behind); err != nil {
		return left
	}
	left.Counted, left.Ahead, left.Behind = true, ahead, behind
	return left
}

// InspectSubmoduleUpdate reads what UpdateToRecorded would act on, once the
// index has the commit recorded in the given place.
func (self *SubmoduleCommands) InspectSubmoduleUpdate(config *models.SubmoduleConfig, recordedIn SubmoduleRecordedIn) (SubmoduleUpdateInspection, error) {
	result := SubmoduleUpdateInspection{}
	parent, dir := submoduleConfigDirs(config)
	if err := self.requireSubmoduleCheckedOut(parent); err != nil {
		return result, err
	}
	var err error
	if result.Recorded, err = self.recordedSubmoduleCommit(parent, config.Path, recordedIn); err != nil {
		return result, err
	}
	if result.Recorded == "" {
		return result, fmt.Errorf("no single commit is recorded for submodule %s", dir)
	}
	result.Differs = true
	if recordedIn == SubmoduleInHead {
		index, err := self.submoduleGitlinks(parent, []string{config.Path})
		if err != nil {
			return result, err
		}
		staged, found := index[config.Path]
		result.Conflicted = found && staged == ""
		result.Staged = staged != "" && staged != result.Recorded
	}

	checkedOut, err := self.submoduleCheckedOut(dir)
	if err != nil || !checkedOut {
		return result, err
	}
	if result.Head, err = self.submoduleHead(dir); err != nil {
		return result, err
	}
	result.Differs = result.Head != result.Recorded

	present, err := self.submoduleHasCommit(dir, result.Recorded)
	if err != nil {
		return result, err
	}
	if present {
		subject, err := self.submoduleOutput(dir, NewGitCmd("log").
			Arg("--format=%s", "--max-count=1", result.Recorded, "--").
			Config("log.showSignature=false"))
		if err != nil {
			return result, err
		}
		result.Subject = strings.TrimSuffix(subject, "\n")
	}

	if result.Dirty, err = self.submoduleHasOwnChanges(dir); err != nil {
		return result, err
	}

	if result.Head == "" {
		return result, nil
	}
	// Discarding also unstages below, so what is recorded there afterwards
	// differs from what an update goes by.
	if recordedIn == SubmoduleInHead {
		restore := SubmoduleRestore{}
		var visited []string
		var differing []string
		_, err = self.inspectSubmoduleRestore(dir, result.Recorded, result.Recorded, false, &restore, &visited, &differing)
		result.LeftBehind, result.Unstage = restore.LeftBehind, restore.Unstage
		if restore.Replaced != nil {
			result.Replaced = restore.Replaced
		}
		return result, err
	}
	state, found, err := self.currentSubmodule(parent, config.Path)
	if err != nil || !found {
		return result, err
	}
	err = self.walkAbandonedCommits(state, result.Recorded, func(left SubmoduleLeftBehind) error {
		result.LeftBehind = append(result.LeftBehind, left)
		return nil
	})
	return result, err
}

// recordedSubmoduleCommit returns "" when there is no single commit.
func (self *SubmoduleCommands) recordedSubmoduleCommit(parent, relativePath string, recordedIn SubmoduleRecordedIn) (string, error) {
	if recordedIn == SubmoduleInHead {
		return self.submoduleGitlinkIn(parent, "HEAD", relativePath)
	}
	recorded, err := self.submoduleGitlinks(parent, []string{relativePath})
	return recorded[relativePath], err
}

// RejectSubmoduleOperation rejects a submodule with a Git operation in progress,
// in itself or below. It is for callers that change the submodule before
// UpdateToRecorded would check.
func (self *SubmoduleCommands) RejectSubmoduleOperation(config *models.SubmoduleConfig) error {
	parent, _ := submoduleConfigDirs(config)
	state, found, err := self.currentSubmodule(parent, config.Path)
	if err != nil || !found {
		return err
	}
	return self.rejectSubmoduleOperations(state)
}

func (self *SubmoduleCommands) submoduleHasCommit(dir, oid string) (bool, error) {
	kind, err := self.submoduleOutput(dir, NewGitCmd("cat-file").Arg("--batch-check=%(objecttype)"), oid)
	return strings.TrimSpace(kind) == "commit", err
}

// submoduleCommitsOnNoBranch counts the commits of a detached HEAD that are on
// no branch, remote branch or tag, nor in keep if the submodule has it.
func (self *SubmoduleCommands) submoduleCommitsOnNoBranch(dir, keep string) (int, error) {
	present, err := self.submoduleHasCommit(dir, keep)
	if err != nil {
		return 0, err
	}
	count, err := self.submoduleOutput(dir, NewGitCmd("rev-list").
		Arg("--count", "HEAD", "--not", "--branches", "--remotes", "--tags").
		ArgIf(present, keep).
		Arg("--"))
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(count))
}

// rejectSubmoduleOperations rejects a submodule that has, itself or below it, a
// Git operation in progress.
func (self *SubmoduleCommands) rejectSubmoduleOperations(state SubmoduleState) error {
	if err := self.rejectOperationInSubmodule(state.Path); err != nil {
		return err
	}
	for _, child := range state.Submodules {
		if err := self.rejectSubmoduleOperations(child); err != nil {
			return err
		}
	}
	return nil
}

func (self *SubmoduleCommands) rejectOperationInSubmodule(dir string) error {
	gitDir, err := self.submoduleOutput(dir, NewGitCmd("rev-parse").Arg("--absolute-git-dir"))
	if err != nil {
		return err
	}
	return rejectOperationInGitDir(trimTerminalLineEnding(gitDir), "update submodule "+dir)
}

// rejectAbandoningCommits rejects moving a submodule, or one below it, to target
// when only the reflog would then keep some of its commits. An empty target is
// an unknown one.
func (self *SubmoduleCommands) rejectAbandoningCommits(state SubmoduleState, target string) error {
	return self.walkAbandonedCommits(state, target, func(left SubmoduleLeftBehind) error {
		return fmt.Errorf("submodule %s has commits on no branch; create a branch for them first", left.Path)
	})
}

// walkAbandonedCommits calls found for each submodule, the given one first, that
// moving it to target would take away from commits on no branch. It stops at an
// error from found.
func (self *SubmoduleCommands) walkAbandonedCommits(state SubmoduleState, target string, found func(SubmoduleLeftBehind) error) error {
	// Where this one stays, those below move to what its index records.
	if target == state.Head {
		for _, child := range state.Submodules {
			// Git skips a conflicted one.
			if child.Recorded == "" {
				continue
			}
			skipped, err := self.submoduleUpdateSkipped(state.Path, child)
			if err != nil {
				return err
			}
			if skipped {
				continue
			}
			if err := self.walkAbandonedCommits(child, child.Recorded, found); err != nil {
				return err
			}
		}
		return nil
	}
	if state.Branch == "" {
		count, err := self.submoduleCommitsOnNoBranch(state.Path, target)
		if err != nil {
			return err
		}
		if count > 0 {
			if err := found(SubmoduleLeftBehind{Path: state.Path, Count: count}); err != nil {
				return err
			}
		}
	}
	if len(state.Submodules) == 0 {
		return nil
	}

	known := false
	if target != "" {
		var err error
		if known, err = self.submoduleHasCommit(state.Path, target); err != nil {
			return err
		}
	}
	for _, child := range state.Submodules {
		skipped, err := self.submoduleUpdateSkipped(state.Path, child)
		if err != nil {
			return err
		}
		if skipped {
			continue
		}
		// Until the target is fetched, anything below may move.
		childTarget := ""
		if known {
			childTarget, err = self.submoduleGitlinkIn(state.Path, target, strings.TrimPrefix(child.Path, state.Path+"/"))
			if err != nil {
				return err
			}
			if childTarget == "" {
				continue
			}
		}
		if err := self.walkAbandonedCommits(child, childTarget, found); err != nil {
			return err
		}
	}
	return nil
}

// submoduleGitlinkIn returns the submodule commit that commit records at
// relativePath, "" for none.
func (self *SubmoduleCommands) submoduleGitlinkIn(dir, commit, relativePath string) (string, error) {
	output, _, err := self.submoduleCmd(dir, NewGitCmd("ls-tree").Arg("-z", commit, "--", relativePath)).
		AddEnvVars(literalPathspecsEnv).DontLog().RunWithOutputs()
	// "<mode> <type> <oid>\t<path>"
	header, _, _ := strings.Cut(output, "\t")
	fields := strings.Fields(header)
	if err != nil || len(fields) != 3 || fields[0] != "160000" {
		return "", err
	}
	return fields[2], nil
}

// UpdateToRecorded checks out the recorded commit of one submodule and of those
// below it, without force, then puts them on a branch where one fits.
func (self *SubmoduleCommands) UpdateToRecorded(config *models.SubmoduleConfig, init bool, task gocui.Task) error {
	parent, _ := submoduleConfigDirs(config)
	if err := self.requireSubmoduleCheckedOut(parent); err != nil {
		return err
	}

	var before *SubmoduleState
	state, found, err := self.currentSubmodule(parent, config.Path)
	if err != nil {
		return err
	}
	if found {
		if err := self.rejectSubmoduleOperations(state); err != nil {
			// With nothing to move, only the branch choice is left out.
			if state.InSync() {
				return nil
			}
			return err
		}
		before = &state
	}

	err = self.updateSubmodule(parent, config.Path, init, task)
	self.attachSubmodules(parent, config.Path, before)
	return err
}

// requireSubmoduleCheckedOut guards a command in a nested submodule's parent.
func (self *SubmoduleCommands) requireSubmoduleCheckedOut(dir string) error {
	if dir == "" {
		return nil
	}
	checkedOut, err := self.submoduleCheckedOut(dir)
	if err == nil && !checkedOut {
		err = fmt.Errorf("submodule %s is not checked out", dir)
	}
	return err
}

func submoduleConfigDirs(config *models.SubmoduleConfig) (parent string, dir string) {
	if config.ParentModule != nil {
		parent = config.ParentModule.FullPath()
	}
	return parent, config.FullPath()
}

// updateSubmodule runs Git's own update, which keeps to
// submodule.<name>.update and fetches only a missing commit. Every move of a
// submodule to a recorded commit passes here.
func (self *SubmoduleCommands) updateSubmodule(parent, relativePath string, init bool, task gocui.Task) error {
	if err := self.rejectReplacingByUpdate(parent, relativePath, task); err != nil {
		return err
	}
	return self.submoduleCmd(parent, NewGitCmd("submodule").
		Arg("update").
		ArgIf(init, "--init").
		Arg("--recursive", "--", relativePath)).
		AddEnvVars(literalPathspecsEnv).
		PromptOnCredentialRequest(task).
		Run()
}

// rejectReplacingByUpdate rejects an update that would delete, or write into,
// the folder of a checked out submodule below the one it moves.
func (self *SubmoduleCommands) rejectReplacingByUpdate(parent, relativePath string, task gocui.Task) error {
	state, found, err := self.currentSubmodule(parent, relativePath)
	// Git skips a conflicted one.
	if err != nil || !found || state.Recorded == "" {
		return err
	}
	if skipped, err := self.submoduleUpdateSkipped(parent, state); err != nil || skipped {
		return err
	}
	return self.rejectReplacingNested(state.Path, state.Recorded, task)
}

// rejectReplacingNested is rejectReplacingByUpdate for moving dir to target.
// Where nested submodules are checked out, a target that is not there is
// fetched first, to be able to look at it.
func (self *SubmoduleCommands) rejectReplacingNested(dir, target string, task gocui.Task) error {
	gitlinks, err := self.submoduleGitlinks(dir, nil)
	if err != nil {
		return err
	}
	var checkedOut []string
	for p := range gitlinks {
		found, err := self.submoduleCheckedOut(path.Join(dir, p))
		if err != nil {
			return err
		}
		if found {
			checkedOut = append(checkedOut, p)
		}
	}
	if len(checkedOut) == 0 {
		return nil
	}
	slices.Sort(checkedOut)

	head, err := self.submoduleHead(dir)
	if err != nil {
		return err
	}
	if target != head {
		if err := self.fetchSubmoduleCommit(dir, target, task); err != nil {
			return err
		}
		replaced, err := self.replacedSubmodule(dir, target, checkedOut)
		if err != nil {
			return err
		}
		if replaced != nil {
			return replaced
		}
	}

	names, err := self.submoduleNames(dir)
	if err != nil {
		return err
	}
	for _, p := range checkedOut {
		// Where dir stays, those below move to what its index records.
		childTarget := gitlinks[p]
		if target != head {
			if childTarget, err = self.submoduleGitlinkIn(dir, target, p); err != nil {
				return err
			}
		}
		if childTarget == "" || names[p] == "" {
			continue
		}
		skipped, err := self.submoduleUpdateSkipped(dir, SubmoduleState{name: names[p]})
		if err != nil {
			return err
		}
		if skipped {
			continue
		}
		if err := self.rejectReplacingNested(path.Join(dir, p), childTarget, task); err != nil {
			return err
		}
	}
	return nil
}

// fetchSubmoduleCommit fetches oid into the submodule at dir if it is missing,
// as the update would: first all of the default remote, then the commit itself.
func (self *SubmoduleCommands) fetchSubmoduleCommit(dir, oid string, task gocui.Task) error {
	present, err := self.submoduleHasCommit(dir, oid)
	if err != nil || present {
		return err
	}
	if err := self.submoduleCmd(dir, NewGitCmd("fetch")).PromptOnCredentialRequest(task).Run(); err != nil {
		return err
	}
	if present, err = self.submoduleHasCommit(dir, oid); err != nil || present {
		return err
	}
	remote, err := self.submoduleRemote(dir)
	if err != nil {
		return err
	}
	return self.submoduleCmd(dir, NewGitCmd("fetch").Arg(remote, oid)).PromptOnCredentialRequest(task).Run()
}

// submoduleRemote is the remote that a fetch of a detached HEAD uses.
func (self *SubmoduleCommands) submoduleRemote(dir string) (string, error) {
	output, err := self.submoduleOutput(dir, NewGitCmd("remote"))
	if remotes := strings.Fields(output); len(remotes) == 1 {
		return remotes[0], err
	}
	return "origin", err
}

// attachSubmodules puts the submodule at relativePath in parent, and those
// below it that moved since before, on a branch. The update has already
// happened, so failures are only logged and leave HEAD detached.
func (self *SubmoduleCommands) attachSubmodules(parent, relativePath string, before *SubmoduleState) {
	dir := path.Join(parent, relativePath)
	state, found, err := self.currentSubmodule(parent, relativePath)
	if err != nil {
		self.Log.Errorf("choose a branch for submodule %s: %v", dir, err)
		return
	}
	if !found {
		return
	}
	// Checking out a branch would, for one, forget a resolved merge.
	if err := self.rejectSubmoduleOperations(state); err != nil {
		self.Log.Infof("leaving submodule %s detached: %v", dir, err)
		return
	}
	self.attachSubmoduleTree(parent, state, before, true)
}

func (self *SubmoduleCommands) currentSubmodule(parent, relativePath string) (SubmoduleState, bool, error) {
	dir := path.Join(parent, relativePath)
	checkedOut, err := self.submoduleCheckedOut(dir)
	if err != nil || !checkedOut {
		return SubmoduleState{}, false, err
	}
	recorded, err := self.submoduleGitlinks(parent, []string{relativePath})
	if err != nil {
		return SubmoduleState{}, false, err
	}
	names, err := self.submoduleNames(parent)
	if err != nil {
		return SubmoduleState{}, false, err
	}
	state, err := self.readSubmodule(dir, recorded[relativePath], names[relativePath])
	return state, err == nil, err
}

func (self *SubmoduleCommands) attachSubmoduleTree(parent string, state SubmoduleState, before *SubmoduleState, top bool) {
	moved := before == nil || before.Head != state.Head
	if (top || moved) && state.Branch == "" && state.Head != "" && state.Head == state.Recorded {
		previous := ""
		if before != nil {
			previous = before.Branch
		}
		if err := self.attachSubmodule(parent, state, previous); err != nil {
			self.Log.Errorf("choose a branch for submodule %s: %v", state.Path, err)
		}
	}
	// Parents come first: a submodule can be configured to use their branch.
	for _, child := range state.Submodules {
		var childBefore *SubmoduleState
		if before != nil {
			if i := slices.IndexFunc(before.Submodules, func(s SubmoduleState) bool { return s.Path == child.Path }); i >= 0 {
				childBefore = &before.Submodules[i]
			}
		}
		self.attachSubmoduleTree(state.Path, child, childBefore, false)
	}
}

// attachSubmodule puts a detached submodule on the first candidate branch that
// can take its HEAD without creating, rewinding or merging anything.
func (self *SubmoduleCommands) attachSubmodule(parent string, state SubmoduleState, previous string) error {
	candidates := []func() (string, error){
		func() (string, error) { return previous, nil },
		func() (string, error) { return self.configuredSubmoduleBranch(parent, state.name) },
		func() (string, error) { return self.defaultRemoteBranch(state.Path, previous) },
	}
	for _, candidate := range candidates {
		branch, err := candidate()
		if err != nil {
			return err
		}
		if branch == "" {
			continue
		}
		fits, err := self.submoduleBranchFits(state.Path, branch, state.Head)
		if err != nil {
			return err
		}
		if fits {
			// HEAD is already there, so no file changes. Recursing could move
			// nested submodules that are to be left alone.
			return self.submoduleCmd(state.Path, NewGitCmd("checkout").
				Arg("--no-recurse-submodules", "-B", branch, state.Head, "--")).
				Run()
		}
	}
	return nil
}

// submoduleSetting reads submodule.<name>.<key> of the repository at parent,
// whose configuration overrides its .gitmodules.
func (self *SubmoduleCommands) submoduleSetting(parent, name, key string) (string, error) {
	if name == "" {
		return "", nil
	}
	key = "submodule." + name + "." + key
	value, err := self.submoduleQuery(parent, NewGitCmd("config").Arg("--get", key))
	if err == nil && value == "" {
		value, err = self.submoduleQuery(parent, NewGitCmd("config").Arg("--file", ".gitmodules", "--get", key))
	}
	return value, err
}

func (self *SubmoduleCommands) submoduleUpdateSkipped(parent string, state SubmoduleState) (bool, error) {
	mode, err := self.submoduleSetting(parent, state.name, "update")
	return mode == "none", err
}

func (self *SubmoduleCommands) configuredSubmoduleBranch(parent, name string) (string, error) {
	branch, err := self.submoduleSetting(parent, name, "branch")
	if err != nil || branch != "." {
		return branch, err
	}
	return self.submoduleBranch(parent)
}

// defaultRemoteBranch returns the name of the default branch of the remote that
// the previous branch tracked, else of origin or of the only remote.
func (self *SubmoduleCommands) defaultRemoteBranch(dir, previous string) (string, error) {
	remote := ""
	if previous != "" {
		var err error
		remote, err = self.submoduleQuery(dir, NewGitCmd("config").Arg("--get", "branch."+previous+".remote"))
		if err != nil {
			return "", err
		}
	}
	if remote == "" || remote == "." {
		output, err := self.submoduleOutput(dir, NewGitCmd("remote"))
		if err != nil {
			return "", err
		}
		remotes := strings.Fields(output)
		switch {
		case slices.Contains(remotes, "origin"):
			remote = "origin"
		case len(remotes) == 1:
			remote = remotes[0]
		default:
			return "", nil
		}
	}
	prefix := "refs/remotes/" + remote + "/"
	ref, err := self.submoduleQuery(dir, NewGitCmd("symbolic-ref").Arg("--quiet", prefix+"HEAD"))
	branch, ok := strings.CutPrefix(ref, prefix)
	if !ok {
		return "", err
	}
	return branch, nil
}

// submoduleBranchFits reports whether the local branch is at oid, or can fast
// forward to it because its upstream already has it.
func (self *SubmoduleCommands) submoduleBranchFits(dir, branch, oid string) (bool, error) {
	ref := "refs/heads/" + branch
	output, err := self.submoduleOutput(dir, NewGitCmd("for-each-ref").
		Arg("--format=%(refname)%00%(objectname)%00%(worktreepath)%00%(upstream)", ref))
	if err != nil {
		return false, err
	}
	for _, line := range strings.Split(output, "\n") {
		// The pattern also matches branches below a directory of this name.
		fields := strings.Split(line, "\x00")
		if len(fields) != 4 || fields[0] != ref {
			continue
		}
		tip, worktree, upstream := fields[1], fields[2], fields[3]
		// The submodule's HEAD is detached, so a worktree here is another one.
		if worktree != "" {
			return false, nil
		}
		if tip == oid {
			return true, nil
		}
		if upstream == "" {
			return false, nil
		}
		ancestor, err := self.submoduleIsAncestor(dir, tip, oid)
		if err != nil || !ancestor {
			return false, err
		}
		tracking, err := self.submoduleQuery(dir, NewGitCmd("rev-parse").Arg("--verify", "--quiet", upstream+"^{commit}"))
		if err != nil || tracking == "" {
			return false, err
		}
		return self.submoduleIsAncestor(dir, oid, tracking)
	}
	return false, nil
}

func (self *SubmoduleCommands) submoduleIsAncestor(dir, ancestor, descendant string) (bool, error) {
	_, err := self.submoduleOutput(dir, NewGitCmd("merge-base").Arg("--is-ancestor", ancestor, descendant))
	if commandExitedWithOne(err) {
		return false, nil
	}
	return err == nil, err
}

// submoduleQuery runs a query that exits with 1 when there is nothing to
// report.
func (self *SubmoduleCommands) submoduleQuery(dir string, args *GitCommandBuilder) (string, error) {
	output, err := self.submoduleOutput(dir, args)
	if commandExitedWithOne(err) {
		return "", nil
	}
	return strings.TrimSpace(output), err
}

func (self *SubmoduleCommands) submoduleHead(dir string) (string, error) {
	return self.submoduleQuery(dir, NewGitCmd("rev-parse").Arg("--verify", "--quiet", "HEAD"))
}

// submoduleBranch returns "" for a detached HEAD.
func (self *SubmoduleCommands) submoduleBranch(dir string) (string, error) {
	ref, err := self.submoduleQuery(dir, NewGitCmd("symbolic-ref").Arg("--quiet", "HEAD"))
	return strings.TrimPrefix(ref, "refs/heads/"), err
}

// readSubmodules returns the checked-out submodules of the repository at dir.
func (self *SubmoduleCommands) readSubmodules(dir string) ([]SubmoduleState, error) {
	names, err := self.submoduleNames(dir)
	if err != nil || len(names) == 0 {
		return nil, err
	}
	paths := slices.Sorted(maps.Keys(names))
	recorded, err := self.submoduleGitlinks(dir, paths)
	if err != nil {
		return nil, err
	}

	var result []SubmoduleState
	for _, relativePath := range paths {
		oid, ok := recorded[relativePath]
		if !ok {
			continue
		}
		full := path.Join(dir, relativePath)
		checkedOut, err := self.submoduleCheckedOut(full)
		if err != nil {
			return nil, err
		}
		if !checkedOut {
			continue
		}
		state, err := self.readSubmodule(full, oid, names[relativePath])
		if err != nil {
			return nil, err
		}
		result = append(result, state)
	}
	return result, nil
}

func (self *SubmoduleCommands) readSubmodule(dir, recorded, name string) (SubmoduleState, error) {
	state := SubmoduleState{Path: dir, Recorded: recorded, name: name}
	var err error
	if state.Head, err = self.submoduleHead(dir); err == nil {
		if state.Branch, err = self.submoduleBranch(dir); err == nil {
			state.Submodules, err = self.readSubmodules(dir)
		}
	}
	if err != nil {
		return state, fmt.Errorf("inspect submodule %s: %w", dir, err)
	}
	return state, nil
}

// submoduleNames maps the paths in the .gitmodules of the repository at dir to
// the submodules' names.
func (self *SubmoduleCommands) submoduleNames(dir string) (map[string]string, error) {
	if _, err := os.Stat(filepath.Join(self.submoduleDir(dir), ".gitmodules")); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	return self.readSubmoduleNames(dir, "--file", ".gitmodules")
}

// readSubmoduleNames reads the .gitmodules that the config arguments name.
func (self *SubmoduleCommands) readSubmoduleNames(dir string, source ...string) (map[string]string, error) {
	output, err := self.submoduleOutput(dir, NewGitCmd("config").
		Arg("-z").Arg(source...).Arg("--get-regexp", `^submodule\..*\.path$`))
	if commandExitedWithOne(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read .gitmodules: %w", err)
	}

	result := map[string]string{}
	for _, entry := range strings.Split(output, "\x00") {
		key, relativePath, ok := strings.Cut(entry, "\n")
		// A path leading elsewhere is no submodule of this repository.
		if !ok || !filepath.IsLocal(filepath.FromSlash(relativePath)) {
			continue
		}
		result[relativePath] = strings.TrimSuffix(strings.TrimPrefix(key, "submodule."), ".path")
	}
	return result, nil
}

// submoduleGitlinks returns the recorded commit of each of the paths that the
// index of the repository at dir has as a submodule, "" for a conflicted one.
// Without paths it returns all of them.
func (self *SubmoduleCommands) submoduleGitlinks(dir string, paths []string) (map[string]string, error) {
	cmd := self.submoduleCmd(dir, NewGitCmd("ls-files").Arg("-s", "-z", "--").Arg(paths...)).
		AddEnvVars(literalPathspecsEnv).DontLog()
	output, _, err := cmd.RunWithOutputs()
	if err != nil {
		return nil, fmt.Errorf("read recorded submodule commits: %w", err)
	}

	result := map[string]string{}
	for _, entry := range strings.Split(output, "\x00") {
		// "<mode> <oid> <stage>\t<path>"
		header, entryPath, ok := strings.Cut(entry, "\t")
		fields := strings.Fields(header)
		if !ok || len(fields) != 3 || fields[0] != "160000" || (len(paths) > 0 && !slices.Contains(paths, entryPath)) {
			continue
		}
		if fields[2] == "0" {
			result[entryPath] = fields[1]
		} else {
			result[entryPath] = ""
		}
	}
	return result, nil
}

// submoduleCheckedOut reports whether dir has a .git of its own. Without one,
// git would answer for the repository containing it.
func (self *GitCommon) submoduleCheckedOut(dir string) (bool, error) {
	if _, err := os.Lstat(filepath.Join(self.submoduleDir(dir), ".git")); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("inspect submodule %s: %w", dir, err)
	}
	return true, nil
}

func (self *GitCommon) submoduleDir(dir string) string {
	return filepath.Join(self.repoPaths.WorktreePath(), filepath.FromSlash(dir))
}

// submoduleCmd runs a command in the submodule at dir, or in the parent for "".
func (self *GitCommon) submoduleCmd(dir string, args *GitCommandBuilder) *oscommands.CmdObj {
	cmdObj := self.cmd.New(args.ToArgv()).SetWd(self.submoduleDir(dir))
	// The parent may be located by these variables.
	if dir == "" {
		return cmdObj
	}
	return ForOtherRepo(cmdObj)
}

// submoduleOutput runs a read-only query. Object IDs go to stdin, one per line,
// because a long history can need more than a command line holds.
func (self *GitCommon) submoduleOutput(dir string, args *GitCommandBuilder, stdin ...string) (string, error) {
	cmd := self.submoduleCmd(dir, args).DontLog()
	if len(stdin) > 0 {
		cmd.SetStdin(strings.Join(stdin, "\n") + "\n")
	}
	stdout, _, err := cmd.RunWithOutputs()
	return stdout, err
}

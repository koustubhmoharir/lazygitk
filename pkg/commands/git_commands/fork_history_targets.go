package git_commands

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: the commands that rewrite history take their targets from Git, not from the rows of
// the Commits list. A row only says which commit the user picked. ResolveHistoryTargets reads
// HEAD, the parents, the order and the base from Git, and returns the list that the rebase
// helpers index: the targets newest first, then the base they rebase from. Those helpers take
// commits[idx+1] as the base, so this list keeps that shape without changes to them.

// HistoryTargets describes commits of HEAD's history that a command rewrites, as Git has them.
type HistoryTargets struct {
	HeadRef, HeadOID string
	Commits          []*models.Commit // the targets, newest first, then the rebase base unless it is the root
	Count            int              // number of targets; Commits[:Count]
}

// TargetsHead reports whether the only target is HEAD itself, which can be amended directly.
func (self HistoryTargets) TargetsHead() bool {
	return self.Count == 1 && len(self.Commits) > 0 && self.Commits[0].Hash() == self.HeadOID
}

// CommitsNotInHeadError is the refusal when some selected commits are not in the history of
// the checked-out HEAD, so a command that rewrites history cannot change them. The GUI shows
// the commits by their short hashes in its own translated text; Error names them too.
type CommitsNotInHeadError struct {
	OIDs []string
}

func (err *CommitsNotInHeadError) Error() string {
	shortOIDs := make([]string, len(err.OIDs))
	for i, oid := range err.OIDs {
		shortOIDs[i] = utils.ShortHash(oid)
	}
	return "selected commits are not in the history of the checked-out branch: " + strings.Join(shortOIDs, ", ")
}

// ErrNoOwnCommits is returned by CurrentBranchCommits when the checked-out branch has no commit
// of its own to rewrite: HEAD is a merge or is already on a main branch, or the walk reaches
// the root without meeting either. The error is a NoOwnCommitsError, which says which it is.
var ErrNoOwnCommits = errors.New("the checked-out branch has no commits of its own to rewrite")

// ErrRebaseUnbornHead is returned when the checked-out branch has no commits yet, so it has no
// commits to rebase.
var ErrRebaseUnbornHead = errors.New("cannot rebase with an unborn HEAD")

// NoOwnCommitsReason says why the checked-out branch has no commits of its own to rewrite.
type NoOwnCommitsReason int

const (
	// NoOwnCommitsHeadMerge: HEAD is a merge commit, so no commit follows it on the branch.
	NoOwnCommitsHeadMerge NoOwnCommitsReason = iota + 1
	// NoOwnCommitsOnMain: every commit of the branch is already on a main branch.
	NoOwnCommitsOnMain
	// NoOwnCommitsRoot: the history reaches a root, or the end of a shallow clone, without a
	// merge or a main branch, so there is no base.
	NoOwnCommitsRoot
)

// NoOwnCommitsError is ErrNoOwnCommits with its reason. It matches ErrNoOwnCommits with errors.Is.
type NoOwnCommitsError struct {
	Reason NoOwnCommitsReason
}

func (err *NoOwnCommitsError) Error() string { return ErrNoOwnCommits.Error() }
func (err *NoOwnCommitsError) Unwrap() error { return ErrNoOwnCommits }

// ResolveHistoryTargets validates the selected full object IDs and reads from Git which of them
// lie in the history of HEAD, their order, their parents and the base they are rebased from.
// The base is the first parent of a single target, or the octopus merge base of the first
// parents of several. A target with no first parent has no base, and the rebase is --root.
func (self *RebaseCommands) ResolveHistoryTargets(oids []string) (HistoryTargets, error) {
	branches := NewBranchCommands(self.GitCommon)
	if len(oids) == 0 {
		return HistoryTargets{}, errors.New("select at least one commit")
	}
	selected := make([]string, 0, len(oids))
	seen := make(map[string]struct{}, len(oids))
	for _, oid := range oids {
		if err := branches.validateLiteralCommitOID(oid); err != nil {
			return HistoryTargets{}, err
		}
		oid = strings.ToLower(oid)
		if _, exists := seen[oid]; exists {
			return HistoryTargets{}, fmt.Errorf("selected commit %q is duplicated", oid)
		}
		seen[oid] = struct{}{}
		selected = append(selected, oid)
	}
	bare, err := branches.namedCheckoutContextIsBare()
	if err != nil {
		return HistoryTargets{}, err
	}
	if bare {
		return HistoryTargets{}, errors.New("cannot rewrite commits in a bare repository")
	}
	ref, head, err := branches.namedCheckoutHead()
	if err != nil {
		return HistoryTargets{}, err
	}
	if head == "" {
		return HistoryTargets{}, errors.New("cannot rewrite commits with an unborn HEAD")
	}
	head = strings.ToLower(head)
	if err := branches.validateLiteralCommitOID(head); err != nil {
		return HistoryTargets{}, fmt.Errorf("current HEAD is not an existing commit: %w", err)
	}

	targetParents, err := self.historyTargetParents(selected)
	if err != nil {
		return HistoryTargets{}, err
	}
	base, err := self.historyTargetsBase(selected, targetParents)
	if err != nil {
		return HistoryTargets{}, err
	}

	// One listing gives membership, order and parents: HEAD's history beyond the base, which
	// holds every target that HEAD can rewrite, topologically ordered newest first.
	args := NewGitCmd("rev-list").Arg("--topo-order", "--parents", head)
	if base != "" {
		args.Arg("^" + base)
	}
	args.Arg("--")
	output, diagnostic, err := self.cmd.New(args.ToArgv()).SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutputs()
	if err != nil {
		return HistoryTargets{}, fmt.Errorf("list the history of HEAD: %w: %s", err, strings.TrimSpace(diagnostic))
	}
	position := make(map[string]int)
	parents := make(map[string][]string)
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		oid := strings.ToLower(fields[0])
		position[oid] = len(position)
		parents[oid] = fields[1:]
	}

	var notInHead []string
	for _, oid := range selected {
		if _, ok := position[oid]; !ok {
			notInHead = append(notInHead, oid)
		}
	}
	if len(notInHead) > 0 {
		return HistoryTargets{}, &CommitsNotInHeadError{OIDs: notInHead}
	}
	slices.SortFunc(selected, func(a, b string) int { return position[a] - position[b] })

	pool := &utils.StringPool{}
	commits := make([]*models.Commit, 0, len(selected)+1)
	for _, oid := range selected {
		raw, err := self.readCombineCommit(oid)
		if err != nil {
			return HistoryTargets{}, err
		}
		subject, _, _ := strings.Cut(raw.Message, "\n")
		commits = append(commits, models.NewCommit(pool, models.NewCommitOpts{
			Hash:    oid,
			Name:    subject,
			Parents: parents[oid],
		}))
	}
	if base != "" {
		// The base is only a hash here: the rebase helpers take nothing else from it.
		commits = append(commits, models.NewCommit(pool, models.NewCommitOpts{Hash: base}))
	}
	return HistoryTargets{HeadRef: ref, HeadOID: head, Commits: commits, Count: len(selected)}, nil
}

// historyTargetParents returns each selected commit's parents as Git sees them, which for a
// shallow boundary commit has none.
func (self *RebaseCommands) historyTargetParents(selected []string) (map[string][]string, error) {
	// The IDs go to stdin: a selection can need more than a command line holds.
	args := NewGitCmd("rev-list").Arg("--no-walk", "--parents", "--stdin").Arg("--")
	output, diagnostic, err := self.cmd.New(args.ToArgv()).SetWd(self.repoPaths.WorktreePath()).
		SetStdin(strings.Join(selected, "\n") + "\n").DontLog().RunWithOutputs()
	if err != nil {
		return nil, fmt.Errorf("read the selected commits: %w: %s", err, strings.TrimSpace(diagnostic))
	}
	parents := make(map[string][]string, len(selected))
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 {
			parents[strings.ToLower(fields[0])] = fields[1:]
		}
	}
	for _, oid := range selected {
		if _, ok := parents[oid]; !ok {
			return nil, fmt.Errorf("selected commit %s is not an existing commit", oid)
		}
	}
	return parents, nil
}

// historyTargetsBase returns the commit the rebase starts from, or "" when it has none.
func (self *RebaseCommands) historyTargetsBase(selected []string, parents map[string][]string) (string, error) {
	firstParents := make([]string, 0, len(selected))
	for _, oid := range selected {
		if len(parents[oid]) == 0 {
			return "", nil
		}
		firstParents = append(firstParents, parents[oid][0])
	}
	if len(firstParents) == 1 {
		return firstParents[0], nil
	}
	args := NewGitCmd("merge-base").Arg("--octopus").Arg(firstParents...)
	output, diagnostic, err := self.cmd.New(args.ToArgv()).SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutputs()
	base := strings.Fields(output)
	if err != nil || len(base) == 0 {
		return "", fmt.Errorf("the selected commits have no common base: %s", strings.TrimSpace(diagnostic))
	}
	return strings.ToLower(base[0]), nil
}

// CurrentBranchCommits returns the commits of the checked-out branch that a rebase from its
// base replays, newest first, and the base. The branch is HEAD's first-parent chain up to the
// first merge commit or the first commit that a main branch reaches. The merge commit or that
// commit is the base. The commits are read from Git, so no list of rows is involved.
func (self *RebaseCommands) CurrentBranchCommits(mainBranches *MainBranches) ([]string, string, error) {
	_, head, err := NewBranchCommands(self.GitCommon).namedCheckoutHead()
	if err != nil {
		return nil, "", err
	}
	if head == "" {
		return nil, "", ErrRebaseUnbornHead
	}
	return self.CommitsOfBranchFrom(strings.ToLower(head), mainBranches)
}

// CommitsOfBranchFrom is CurrentBranchCommits for any revision that names a branch's tip, such
// as a full ref name (refs/heads/..., refs/remotes/...) or a commit. It returns the same
// commits and base, read from Git.
func (self *RebaseCommands) CommitsOfBranchFrom(revision string, mainBranches *MainBranches) ([]string, string, error) {
	args := NewGitCmd("rev-list").Arg("--first-parent", "--parents", revision)
	if mainBranches != nil {
		for _, main := range mainBranches.Get() {
			args.Arg("^" + main)
		}
	}
	args.Arg("--")
	output, diagnostic, err := self.cmd.New(args.ToArgv()).SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutputs()
	if err != nil {
		return nil, "", fmt.Errorf("list the commits of the branch: %w: %s", err, strings.TrimSpace(diagnostic))
	}
	var rows [][]string
	for _, line := range strings.Split(output, "\n") {
		if fields := strings.Fields(line); len(fields) > 0 {
			rows = append(rows, fields)
		}
	}
	if len(rows) == 0 {
		return nil, "", &NoOwnCommitsError{Reason: NoOwnCommitsOnMain}
	}
	for index, row := range rows {
		if len(row) > 2 {
			// A merge commit ends the branch. It is the base, unless it is HEAD itself.
			if index == 0 {
				return nil, "", &NoOwnCommitsError{Reason: NoOwnCommitsHeadMerge}
			}
			return ownOIDs(rows[:index]), row[0], nil
		}
	}
	last := rows[len(rows)-1]
	if len(last) < 2 {
		// The walk reached a root, or a shallow boundary, without a base.
		return nil, "", &NoOwnCommitsError{Reason: NoOwnCommitsRoot}
	}
	return ownOIDs(rows), last[1], nil
}

func ownOIDs(rows [][]string) []string {
	oids := make([]string, len(rows))
	for i, row := range rows {
		oids[i] = row[0]
	}
	return oids
}

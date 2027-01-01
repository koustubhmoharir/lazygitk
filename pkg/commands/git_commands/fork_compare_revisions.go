package git_commands

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// Fork: the comparison keys of branches, remote branches, tags and commits
// (controllers/fork_compare_keys.go) take their commits from here. Git answers
// every question: what HEAD names, whether one commit contains another and
// their common base. Each answer is read when the command runs.

// comparisonRefPrefixes are the namespaces that a comparison input is looked up
// in, in order of precedence: a branch hides a remote branch or tag of the same name.
var comparisonRefPrefixes = []string{"refs/heads/", "refs/remotes/", "refs/tags/"}

// RefShortName returns the name that a full ref name is shown by: the name of a
// branch, remote branch or tag.
func RefShortName(fullRef string) string {
	for _, prefix := range comparisonRefPrefixes {
		if name, ok := strings.CutPrefix(fullRef, prefix); ok {
			return name
		}
	}
	return fullRef
}

// ResolveComparisonInput resolves what was typed in a comparison prompt to a
// commit, and names the ref it was typed as. In order, it tries: a full object
// ID; a local branch, then a remote branch, then a tag of that name; an
// abbreviated object ID that names one object; and any other revision that names
// a commit, such as HEAD~2.
func (self *DiffCommands) ResolveComparisonInput(input string) (HistoricalDiffCommit, error) {
	input = strings.TrimFunc(input, unicode.IsSpace)
	if input == "" {
		return HistoricalDiffCommit{}, errors.New(self.Tr.CompareNoInput)
	}
	if IsFullObjectID(input) {
		return self.ResolveHistoricalComparisonCommit(input)
	}
	for _, prefix := range comparisonRefPrefixes {
		exists, err := self.refExists(prefix + input)
		if err != nil {
			return HistoricalDiffCommit{}, err
		}
		if exists {
			return self.ResolveComparisonRef(prefix + input)
		}
	}
	if validateHistoricalCommitID(input) == nil {
		commit, err := self.ResolveHistoricalComparisonCommit(input)
		if !errors.Is(err, errNoHistoricalObject) {
			return commit, err
		}
	}
	oid, ok, err := self.commitOf(input)
	if err != nil {
		return HistoricalDiffCommit{}, err
	}
	if !ok {
		return HistoricalDiffCommit{}, fmt.Errorf(self.Tr.CompareNoRevision, input)
	}
	return self.ResolveHistoricalDiffCommit(oid)
}

// ResolveComparisonRef resolves a ref, given by its full name such as
// refs/heads/main, to the commit it points at. A tag is peeled to its commit. HEAD
// resolves too, and its commit is then shown by its hash, as HEAD may move.
func (self *DiffCommands) ResolveComparisonRef(fullRef string) (HistoricalDiffCommit, error) {
	oid, ok, err := self.commitOf(fullRef)
	if err != nil {
		return HistoricalDiffCommit{}, err
	}
	if !ok {
		return HistoricalDiffCommit{}, fmt.Errorf(self.Tr.CompareNoRevision, RefShortName(fullRef))
	}
	commit, err := self.ResolveHistoricalDiffCommit(oid)
	if err != nil {
		return HistoricalDiffCommit{}, err
	}
	if strings.HasPrefix(fullRef, "refs/") {
		commit.Ref = fullRef
	}
	return commit, nil
}

// refExists reports whether fullRef is an existing ref. The name is matched
// exactly, so that a name with revision syntax in it is never parsed.
func (self *DiffCommands) refExists(fullRef string) (bool, error) {
	err := self.cmd.New(NewGitCmd("show-ref").Arg("--verify", "--quiet", fullRef).ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().Run()
	if err == nil {
		return true, nil
	}
	if commandExitedWithOne(err) {
		return false, nil
	}
	return false, err
}

// commitOf returns the full ID of the commit that rev names, with a tag peeled
// to its commit. ok is false when rev names no commit.
func (self *DiffCommands) commitOf(rev string) (oid string, ok bool, err error) {
	output, _, err := self.cmd.New(NewGitCmd("rev-parse").Arg("--verify", "--quiet", "--end-of-options", rev+"^{commit}").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutputs()
	if err != nil {
		if commandExitedWithOne(err) {
			return "", false, nil
		}
		return "", false, err
	}
	oid = strings.TrimSpace(output)
	if err := validateObjectID(oid); err != nil {
		return "", false, fmt.Errorf("git returned invalid commit object ID: %w", err)
	}
	return oid, true, nil
}

// HeadState is what HEAD names, as a comparison reads it.
type HeadState struct {
	// Ref is the full name of the branch that HEAD is on, or empty when HEAD is detached.
	Ref string
	// OID is the commit that HEAD names, or empty when it names none yet.
	OID string
}

// ReadHead returns what HEAD names now.
func (self *DiffCommands) ReadHead() (HeadState, error) {
	var state HeadState
	output, _, err := self.cmd.New(NewGitCmd("symbolic-ref").Arg("--quiet", "HEAD").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutputs()
	switch {
	case err == nil:
		state.Ref = strings.TrimSpace(output)
	case !commandExitedWithOne(err):
		return HeadState{}, err
	}
	oid, ok, err := self.commitOf("HEAD")
	if err != nil {
		return HeadState{}, err
	}
	if ok {
		state.OID = oid
	}
	return state, nil
}

// CommitIsAncestor reports whether ancestor is descendant or one of its ancestors.
func (self *DiffCommands) CommitIsAncestor(ancestor, descendant string) (bool, error) {
	return NewSyncCommands(self.GitCommon).branchSyncIsCommitAncestor(ancestor, descendant)
}

// MergeBase returns the common base of a and b that git merge-base prints first,
// which is the base that git diff a...b compares from. It is empty when the two
// have no common history.
func (self *DiffCommands) MergeBase(a, b string) (string, error) {
	return NewSyncCommands(self.GitCommon).pullReviewCommitQuery(a, b)
}

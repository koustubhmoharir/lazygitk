package git_commands

import (
	"fmt"
	"strings"
)

// TrackingTargetKind says why a branch can't track a ref, or why there is no
// tracking branch to change. The GUI words each kind for the action it ran.
type TrackingTargetKind uint8

const (
	// TrackingTargetNotFound means that no branch or ref has the name.
	TrackingTargetNotFound TrackingTargetKind = iota
	// TrackingTargetBoth means that a short name is both a local and a remote branch.
	TrackingTargetBoth
	// TrackingTargetItself means that the branch would track itself.
	TrackingTargetItself
	// TrackingTargetSymbolic means that the ref is a symbolic alias, such as origin/HEAD.
	TrackingTargetSymbolic
	// TrackingTargetNotCommit means that the ref does not point to a commit.
	TrackingTargetNotCommit
	// TrackingTargetNoTracking means that the branch has no tracking configuration.
	TrackingTargetNoTracking
)

// TrackingTargetError is a tracking branch that can't be used. Name is the name
// as the user typed it, when there is one; otherwise the short form of Ref is
// the name. Ref is the full ref, when there is one.
type TrackingTargetError struct {
	Kind TrackingTargetKind
	Name string
	Ref  string
	Err  error
}

func (err *TrackingTargetError) Error() string {
	name := err.Name
	if name == "" {
		name = err.Ref
	}
	switch err.Kind {
	case TrackingTargetNotFound:
		return fmt.Sprintf("there is no branch %s", name)
	case TrackingTargetBoth:
		return fmt.Sprintf("%s is both a local and a remote branch", name)
	case TrackingTargetItself:
		return "a branch can't track itself"
	case TrackingTargetSymbolic:
		return fmt.Sprintf("%s is a symbolic ref", name)
	case TrackingTargetNotCommit:
		return fmt.Sprintf("%s does not point to a commit", name)
	default:
		return "the branch has no tracking configuration"
	}
}

func (err *TrackingTargetError) Unwrap() error { return err.Err }

// ResolveTrackingTarget returns the full ref that a branch tracks for the name
// the user typed. A full ref (refs/...) is the ref itself. Any other name is a
// remote branch (origin/main) or a local branch (dev), and it must be exactly one
// of them. The branch itself is never a target. Git's refs decide, not the model.
func (self *SyncCommands) ResolveTrackingTarget(branchName, input string) (string, error) {
	branches := NewBranchCommands(self.GitCommon)
	if strings.HasPrefix(input, "refs/") {
		state, err := branches.lookupCheckoutByNameRef(input)
		if err != nil {
			return "", err
		}
		if !state.exists {
			return "", &TrackingTargetError{Kind: TrackingTargetNotFound, Name: input, Ref: input}
		}
		if state.symbolic != "" {
			return "", &TrackingTargetError{Kind: TrackingTargetSymbolic, Name: input, Ref: input}
		}
		if input == "refs/heads/"+branchName {
			return "", &TrackingTargetError{Kind: TrackingTargetItself, Name: input, Ref: input}
		}
		return input, nil
	}
	var matches []string
	for _, ref := range []string{"refs/remotes/" + input, "refs/heads/" + input} {
		state, err := branches.lookupCheckoutByNameRef(ref)
		if err != nil {
			return "", err
		}
		if !state.exists {
			continue
		}
		if state.symbolic != "" {
			return "", &TrackingTargetError{Kind: TrackingTargetSymbolic, Name: input, Ref: ref}
		}
		matches = append(matches, ref)
	}
	switch {
	case len(matches) == 0:
		return "", &TrackingTargetError{Kind: TrackingTargetNotFound, Name: input}
	case len(matches) == 2:
		return "", &TrackingTargetError{Kind: TrackingTargetBoth, Name: input}
	case matches[0] == "refs/heads/"+branchName:
		return "", &TrackingTargetError{Kind: TrackingTargetItself, Name: input, Ref: matches[0]}
	}
	return matches[0], nil
}

// errTrackingNotCommit wraps a Git error for a tracking ref that has no commit.
func errTrackingNotCommit(ref string, err error) error {
	return &TrackingTargetError{Kind: TrackingTargetNotCommit, Ref: ref, Err: err}
}

// ConfiguredTracking returns the remote and the full ref that the branch's configuration names
// as its tracking branch, or "" for both. Unlike BranchSyncInfo, it has them when no ref of this
// repository stands for that branch, as for a remote given by its URL.
func (self *SyncCommands) ConfiguredTracking(branchName string) (remote string, ref string, err error) {
	entries, err := self.branchSyncConfigEntries()
	if err != nil {
		return "", "", err
	}
	for _, entry := range entries {
		switch entry.key {
		case "branch." + branchName + ".remote":
			remote = entry.value
		case "branch." + branchName + ".merge":
			ref = entry.value
		}
	}
	if remote == "" || ref == "" {
		return "", "", nil
	}
	return remote, ref, nil
}

package git_commands

import (
	"strings"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: a commit's status says whether it is merged into a main branch, and whether it is
// pushed. With the whole graph (or a scope that can hold other branches' commits), the list
// shows the commits of every branch, so the statuses are computed over every ref, not over
// HEAD. Upstream computed both over the ref it listed, which drew a commit that only another
// branch reaches as merged. Now a commit is merged only if a main branch reaches it, and it
// is unpushed when its own upstream rule says so (for the listed branch), or when no
// remote-tracking ref reaches it (for the commits of other branches).

// statusListsAllRefs reports whether the statuses are computed over every ref. That is the
// case whenever the list can hold commits of other branches: the whole graph, a descendants
// scope (see commitScopeLog) and a scope of refs (ScopeRef or ScopeRefs). It is also the
// case for the list of a range, whose commits the simplified graph shows among those of
// every branch with w a.
func (opts GetCommitsOptions) statusListsAllRefs() bool {
	return opts.All || opts.ScopeDescendants || opts.ScopeRef != "" || len(opts.ScopeRefs) > 0 || opts.OldestCommit != ""
}

// statusRevision is the revision whose commits get an unmerged status: every ref when
// statusListsAllRefs, otherwise the ref the list walks.
func (opts GetCommitsOptions) statusRevision() string {
	if opts.statusListsAllRefs() {
		return "--all"
	}
	return opts.RefName
}

// getUnpushedOutsideRemotesHashes returns the commits of every ref that no remote-tracking
// ref reaches and that the listed branch does not reach either. The listed branch's own
// commits keep its rule (see GetCommits), so they are left out here, even when no upstream
// exists. Without any remote-tracking ref the result is empty: the commits are then not
// unpushed, as the commits of a branch without an upstream are not.
func (self *CommitLoader) getUnpushedOutsideRemotesHashes(refName string) *set.Set[string] {
	remotes, _, err := self.cmd.New(
		NewGitCmd("for-each-ref").
			Arg("--count=1", "--format=%(refname)", "refs/remotes/").
			ToArgv(),
	).DontLog().RunWithOutputs()
	if err != nil || strings.TrimSpace(remotes) == "" {
		return set.New[string]()
	}
	output, _, err := self.cmd.New(
		NewGitCmd("rev-list").Arg("--all", "--not", "--remotes", refName).ToArgv(),
	).DontLog().RunWithOutputs()
	if err != nil {
		return set.New[string]()
	}
	return set.NewFromSlice(utils.SplitLines(output))
}

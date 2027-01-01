package filtering

import "slices"

// Fork: a commit scope shows a set of commits and their history. It is a third kind
// of filtering mode next to path and author: setting one replaces the others.
//
// Hashes with Descendants unset show the commits in Hashes together with their
// ancestors; with Descendants set, together with their descendants. Ref, when set,
// shows that ref's commit with its ancestors: a local branch also shows its upstream,
// and a remote branch or tag shows alone. Ref is a full ref name (refs/heads/...,
// refs/remotes/... or refs/tags/...), and it is resolved on every load, so that the
// scope follows the ref when it moves or is fetched.
//
// Refs, when set, holds full ref names whose commits are the selection, as Hashes is:
// with Descendants unset they show those commits with their ancestors, with it set
// their descendants too. They are resolved on every load as Ref is, and a ref that no
// longer exists is left out. A scope has either Hashes, Refs or Ref, never two of them.
type CommitScope struct {
	Hashes      []string
	Refs        []string
	Descendants bool
	Ref         string
}

// Active reports whether a scope is set.
func (s CommitScope) Active() bool {
	return len(s.Hashes) > 0 || len(s.Refs) > 0 || s.Ref != ""
}

// SetCommitScope sets the scope in place of the path, author, message and text filters,
// and the mode keeps its own copy of the hashes and refs.
func (m *Filtering) SetCommitScope(scope CommitScope) {
	m.path = ""
	m.author = ""
	m.message = ""
	m.text = ""
	m.commitScope = CommitScope{
		Hashes:      slices.Clone(scope.Hashes),
		Refs:        slices.Clone(scope.Refs),
		Descendants: scope.Descendants,
		Ref:         scope.Ref,
	}
}

// GetCommitScope returns the scope, which is empty when none is set.
func (m *Filtering) GetCommitScope() CommitScope {
	return m.commitScope
}

// HasCommitScope reports whether a commit scope is set.
func (m *Filtering) HasCommitScope() bool {
	return m.commitScope.Active()
}

// HasPathOrAuthorFilter reports whether the path or author filter is set. Only
// these filters apply to the reflog and the graph; a commit scope does not.
func (m *Filtering) HasPathOrAuthorFilter() bool {
	return m.path != "" || m.author != ""
}

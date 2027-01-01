package filtering

// Fork: the message and text filters show the commits whose message contains a text,
// and the commits that added or removed a text. They combine with the path and author
// filters, and each is set on its own: setting one replaces only the same kind. Setting
// any of the four removes a commit scope (fork_commit_scope.go), as setting a path or
// an author does. They apply to Commits only; the reflog and sub-commits use the path
// and author.

// SetMessage sets the message filter. An empty message removes it.
func (m *Filtering) SetMessage(message string) {
	m.message = message
	m.commitScope = CommitScope{}
}

// GetMessage returns the message filter, or empty when none is set.
func (m *Filtering) GetMessage() string {
	return m.message
}

// SetText sets the text filter. An empty text removes it.
func (m *Filtering) SetText(text string) {
	m.text = text
	m.commitScope = CommitScope{}
}

// GetText returns the text filter, or empty when none is set.
func (m *Filtering) GetText() string {
	return m.text
}

// HasMessageOrTextFilter reports whether the message or the text filter is set. Such a
// list has no graph and no rebase rows, as a path filter has.
func (m *Filtering) HasMessageOrTextFilter() bool {
	return m.message != "" || m.text != ""
}

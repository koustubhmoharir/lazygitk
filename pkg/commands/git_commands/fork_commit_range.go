package git_commands

// Fork: the commits of a collapsed row of the simplified graph are listed on their own.
// They are linear and the oldest has exactly one parent, so they are a revision range.

// logRevision is the revision that the log walks: RefName, or the range from OldestCommit
// up to it.
func (opts GetCommitsOptions) logRevision() string {
	if opts.OldestCommit == "" {
		return opts.RefName
	}
	return opts.OldestCommit + "^.." + opts.RefName
}

package models

// Fork: Collapsed returns the commit that stands for a row of the simplified graph,
// which holds count commits from this one down to oldest. It is this commit with the
// parents of oldest, so that the graph goes on from the row. It shares this commit's
// hash pointer, by which the graph highlights the selected commit's line.
func (c *Commit) Collapsed(oldest *Commit, count int) *Commit {
	collapsed := *c
	collapsed.parents = oldest.parents
	collapsed.CollapsedCount = count
	return &collapsed
}

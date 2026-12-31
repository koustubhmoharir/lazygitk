package git_commands

import (
	"slices"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// RebasedCommits says how many commits a rebase of the checked-out branch would
// replay, and how many of them its remote tracking branch already contains.
// Rebasing those needs a force push.
type RebasedCommits struct {
	// Count is the number of commits reachable from HEAD and not from the excluded commits.
	Count int
	// Published is how many of those the tracking branch contains.
	Published int
	// Tracking is the remote tracking branch, such as origin/main. It is "" when
	// there is none, when HEAD is detached, or when the tracking branch is local.
	Tracking string
	// Contained is set by CountRebasedCommitsOnto when the target is already an
	// ancestor of HEAD. Rebasing onto it then rewrites nothing unless merge commits
	// are left out.
	Contained bool
}

// CountRebasedCommitsOnto counts the commits of HEAD that a rebase onto target
// replays, and says whether HEAD already contains target.
func (self *BranchCommands) CountRebasedCommitsOnto(target string) (RebasedCommits, error) {
	counts, err := self.CountRebasedCommits(target)
	if err != nil {
		return RebasedCommits{}, err
	}
	counts.Contained = self.headContains(target)
	return counts, nil
}

// countSingleLineRebase counts the commits that a rebase onto target rewrites when it
// leaves out the merge commits. Git replays the others in the order listed here. When
// HEAD contains target, the first ones that already follow it in a single line stay as
// they are.
func (self *BranchCommands) countSingleLineRebase(target string) (RebasedCommits, error) {
	list := func(exclude ...string) ([][]string, error) {
		output, err := self.cmd.New(NewGitCmd("rev-list").
			Arg("--reverse", "--topo-order", "--no-merges", "--parents", "HEAD", "--not").Arg(exclude...).ToArgv()).
			SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutput()
		if err != nil {
			return nil, err
		}
		var commits [][]string // the commit, then its parent if it has one
		for _, line := range strings.Split(output, "\n") {
			if fields := strings.Fields(line); len(fields) > 0 {
				commits = append(commits, fields)
			}
		}
		return commits, nil
	}
	commits, err := list(target)
	if err != nil {
		return RebasedCommits{}, err
	}
	counts := RebasedCommits{Contained: self.headContains(target)}
	if counts.Contained {
		for tip := target; len(commits) > 0 && len(commits[0]) == 2 && commits[0][1] == tip; commits = commits[1:] {
			tip = commits[0][0]
		}
	}
	counts.Count = len(commits)
	tracking := self.remoteTrackingRef()
	if tracking == "" {
		return counts, nil
	}
	counts.Tracking = strings.TrimPrefix(tracking, "refs/remotes/")
	unpublished, err := list(target, tracking)
	if err != nil {
		return RebasedCommits{}, err
	}
	isUnpublished := make(map[string]bool, len(unpublished))
	for _, commit := range unpublished {
		isUnpublished[commit[0]] = true
	}
	for _, commit := range commits {
		if !isUnpublished[commit[0]] {
			counts.Published++
		}
	}
	return counts, nil
}

// headContains reports whether target is an ancestor of HEAD.
func (self *BranchCommands) headContains(target string) bool {
	err := self.cmd.New(NewGitCmd("merge-base").Arg("--is-ancestor", target, "HEAD").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().Run()
	return err == nil
}

// CountRebasedCommits counts the commits of HEAD that are not reachable from any
// of exclude. One exclude is an exclusive base; several are the bases of a range.
func (self *BranchCommands) CountRebasedCommits(exclude ...string) (RebasedCommits, error) {
	count, err := self.revListCount(nil, "HEAD", exclude...)
	if err != nil {
		return RebasedCommits{}, err
	}
	tracking := self.remoteTrackingRef()
	if tracking == "" {
		return RebasedCommits{Count: count}, nil
	}
	// The commits that the tracking branch lacks are the ones it does not contain.
	notPublished, err := self.revListCount(nil, "HEAD", slices.Concat(exclude, []string{tracking})...)
	if err != nil {
		return RebasedCommits{}, err
	}
	return RebasedCommits{Count: count, Published: count - notPublished, Tracking: strings.TrimPrefix(tracking, "refs/remotes/")}, nil
}

// countRebasedMergeCommits counts the merge commits among the commits that
// CountRebasedCommits counts for the same exclusive base.
func (self *BranchCommands) countRebasedMergeCommits(base string) (int, error) {
	return self.revListCount([]string{"--merges"}, "HEAD", base)
}

// revListCount counts the commits reachable from include, with the given flags,
// and not reachable from any of exclude.
func (self *BranchCommands) revListCount(flags []string, include string, exclude ...string) (int, error) {
	args := NewGitCmd("rev-list").Arg("--count").Arg(flags...).Arg(include)
	if len(exclude) > 0 {
		args.Arg("--not").Arg(exclude...)
	}
	stdout, err := self.cmd.New(args.ToArgv()).SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutput()
	if err != nil {
		return 0, err
	}
	// Git may warn before the count, as when a ref is named like a commit ID.
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	count, err := strconv.Atoi(strings.TrimSpace(lines[len(lines)-1]))
	if err != nil {
		return 0, utils.BugError("Git returned an invalid commit count: %q", stdout)
	}
	return count, nil
}

// RewrittenCommits says what changing some commits of HEAD rewrites, by dropping
// them or amending them. The commits after them are rebased; the changed commits
// and the rebased ones are the rewritten ones.
type RewrittenCommits struct {
	// Others is the number of commits of HEAD that are not changed and have a
	// changed commit among their ancestors. Commits of a merged side branch that
	// the changed commits are not part of stay as they are.
	Others int
	// Count is the changed commits plus Others.
	Count int
	// Published is how many of the Count commits the tracking branch contains.
	Published int
	// Tracking is the remote tracking branch, such as origin/main. It is "" when
	// there is none, when HEAD is detached, or when the tracking branch is local.
	Tracking string
	// keptParents are the parents of rewritten commits that are neither changed
	// nor rewritten. Their own history stays on the branch after the change.
	keptParents []string
}

// Pushed gives the counts in the form that RebasePushedLine reads.
func (counts RewrittenCommits) Pushed() RebasedCommits {
	return RebasedCommits{Count: counts.Count, Published: counts.Published, Tracking: counts.Tracking}
}

// CountRewrittenCommits counts what changing the commits with the given IDs
// rewrites. One rev-list walks the commits of HEAD that the parents of the
// changed commits do not reach, in parents-first order. A commit is rewritten
// when one of its parents is changed or rewritten; every other commit keeps its ID.
func (self *BranchCommands) CountRewrittenCommits(ids []string) (RewrittenCommits, error) {
	changed := map[string]bool{}
	for _, id := range ids {
		changed[id] = true
	}
	parents, err := self.parentsOf(ids)
	if err != nil {
		return RewrittenCommits{}, err
	}
	stdin := "HEAD\n"
	for _, parent := range parents {
		stdin += "^" + parent + "\n"
	}
	output, _, err := self.cmd.New(NewGitCmd("rev-list").Arg("--topo-order", "--reverse", "--parents", "--stdin").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).SetStdin(stdin).DontLog().RunWithOutputs()
	if err != nil {
		return RewrittenCommits{}, err
	}
	rewritten := map[string]bool{}
	var rewrittenParents []string
	others := 0
	for _, line := range strings.Split(trimTerminalLineEnding(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		commit := fields[0]
		if changed[commit] {
			continue
		}
		if slices.ContainsFunc(fields[1:], func(parent string) bool { return changed[parent] || rewritten[parent] }) {
			rewritten[commit] = true
			rewrittenParents = append(rewrittenParents, fields[1:]...)
			others++
		}
	}
	counts := RewrittenCommits{Others: others, Count: len(changed) + others}
	for _, parent := range rewrittenParents {
		if !changed[parent] && !rewritten[parent] && !slices.Contains(counts.keptParents, parent) {
			counts.keptParents = append(counts.keptParents, parent)
		}
	}
	tracking := self.remoteTrackingRef()
	if tracking == "" {
		return counts, nil
	}
	counts.Tracking = strings.TrimPrefix(tracking, "refs/remotes/")
	unpublished, err := self.commitsNotReachableFrom("HEAD", tracking)
	if err != nil {
		return RewrittenCommits{}, err
	}
	for commit := range changed {
		if !unpublished[commit] {
			counts.Published++
		}
	}
	for commit := range rewritten {
		if !unpublished[commit] {
			counts.Published++
		}
	}
	return counts, nil
}

// parentsOf returns the parents of the commits with the given IDs, which the
// exclusion of a rev-list needs. A commit with no parent adds none.
func (self *BranchCommands) parentsOf(ids []string) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	output, _, err := self.cmd.New(NewGitCmd("rev-list").Arg("--no-walk", "--parents", "--stdin").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).SetStdin(strings.Join(ids, "\n") + "\n").DontLog().RunWithOutputs()
	if err != nil {
		return nil, err
	}
	var parents []string
	for _, line := range strings.Split(trimTerminalLineEnding(output), "\n") {
		if fields := strings.Fields(line); len(fields) > 1 {
			parents = append(parents, fields[1:]...)
		}
	}
	return parents, nil
}

// commitsNotReachableFrom returns the commits reachable from include and not from
// exclude, as a set of IDs.
func (self *BranchCommands) commitsNotReachableFrom(include, exclude string) (map[string]bool, error) {
	output, _, err := self.cmd.New(NewGitCmd("rev-list").Arg("--stdin").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).SetStdin(include + "\n^" + exclude + "\n").DontLog().RunWithOutputs()
	if err != nil {
		return nil, err
	}
	commits := map[string]bool{}
	for _, line := range strings.Split(trimTerminalLineEnding(output), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			commits[line] = true
		}
	}
	return commits, nil
}

// MergedCommits says which commits a merge commit brought in: those reachable
// from it and not from its first parent. Some of them may stay on the branch when
// the merge is dropped, because a commit that is kept reaches them too.
type MergedCommits struct {
	// Count is the number of merged commits. The merge commit itself is not counted.
	Count int
	// Leaving is how many of the merged commits leave the branch with the merge.
	Leaving int
	// Tip is the second parent, the tip of the merged line. It is "" unless the
	// merge has exactly two parents.
	Tip string
}

// CountMergedCommits counts the commits that the merge brought in, and those of
// them that leave the branch when the merge is dropped with the rewritten commits
// given. A merged commit stays when a kept parent of a rewritten commit reaches it.
func (self *BranchCommands) CountMergedCommits(merge string, rewritten RewrittenCommits) (MergedCommits, error) {
	output, _, err := self.cmd.New(NewGitCmd("rev-list").Arg("--no-walk", "--parents", merge).ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutputs()
	if err != nil {
		return MergedCommits{}, err
	}
	fields := strings.Fields(trimTerminalLineEnding(output))
	if len(fields) < 3 {
		return MergedCommits{}, nil
	}
	total, err := self.revListCount(nil, merge, fields[1])
	if err != nil {
		return MergedCommits{}, err
	}
	leaving, err := self.revListCount(nil, merge, slices.Concat([]string{fields[1]}, rewritten.keptParents)...)
	if err != nil {
		return MergedCommits{}, err
	}
	counts := MergedCommits{Count: total - 1, Leaving: leaving - 1}
	if len(fields) == 3 {
		counts.Tip = fields[2]
	}
	return counts, nil
}

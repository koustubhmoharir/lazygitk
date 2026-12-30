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

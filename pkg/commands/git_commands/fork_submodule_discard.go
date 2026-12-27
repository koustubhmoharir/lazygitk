package git_commands

import (
	"errors"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Discarding a submodule's changes, with x in Files or with "Nuke working
// tree", takes it and those below it back to recorded commits. This reads what
// that does to what is in them. Paths are relative as in
// fork_submodule_sync.go.

// SubmoduleRestore is what a restore does to the content of submodules.
type SubmoduleRestore struct {
	// Stash lists the submodules with uncommitted changes of their own, those
	// below before those above.
	Stash []string
	// Unstage lists the staged changes of submodule commits.
	Unstage []SubmoduleStagedCommits
	// LeftBehind lists the submodules that are moved away from commits on no
	// branch.
	LeftBehind []SubmoduleLeftBehind
	// New lists the new submodules, whose folders stay, untracked.
	New []string
	// Replaced is a nested submodule whose folder moving the one above it
	// would delete or write into, "" for none.
	Replaced string
}

// SubmoduleStagedCommits names the submodules of the one at Path whose commit
// is staged there.
type SubmoduleStagedCommits struct {
	Path string
	// Submodules are relative to Path.
	Submodules []string
}

// SubmoduleResetPlan is what a hard reset that takes the submodules along, as
// "Nuke working tree" does, does to them.
type SubmoduleResetPlan struct {
	// HasSubmodules says that HEAD, the index or the target records one.
	HasSubmodules bool
	// Changed lists the submodules, nested ones included, that have uncommitted
	// changes or a staged submodule commit, or are not at the commit that HEAD
	// records.
	Changed []string
	// Restored lists the top-level submodules to update afterwards.
	Restored []string
	// Removed lists the submodules that the target does not have. Their folders
	// stay as they are.
	Removed []string
	// Blocked says why nothing may be stashed or moved, as an operation in
	// progress does.
	Blocked error
	SubmoduleRestore
}

// submoduleLinks is what one repository records about its submodules.
type submoduleLinks struct {
	// inHead and inIndex map paths to commits; "" is a conflicted entry.
	inHead, inIndex map[string]string
	// names are the submodule names by path, from .gitmodules in HEAD and in
	// the worktree.
	names map[string]string
}

// InspectSubmoduleNuke reads what nuking the working tree would do to the
// submodules. It fails when nothing may be started.
func (self *SubmoduleCommands) InspectSubmoduleNuke() (SubmoduleResetPlan, error) {
	plan, err := self.InspectSubmoduleReset("HEAD")
	if err == nil && plan.Replaced != "" {
		err = self.nestedFolderInTheWay(self.Tr.SubmoduleNestedFolderInTheWay, plan.Replaced)
	}
	if err == nil {
		err = plan.Blocked
	}
	return plan, err
}

// InspectSubmoduleReset reads what a hard reset to the commit target would do
// to the submodules. It fails where the reset would overwrite one of their
// folders.
func (self *SubmoduleCommands) InspectSubmoduleReset(target string) (SubmoduleResetPlan, error) {
	plan := SubmoduleResetPlan{}
	head, err := self.submoduleHead("")
	if err != nil {
		return plan, err
	}
	var links submoduleLinks
	switch {
	case head != "":
		links, err = self.readSubmoduleLinks("")
	case target != "HEAD":
		links.inIndex, err = self.submoduleGitlinks("", nil)
		if err == nil {
			links.names, err = self.submoduleNames("")
		}
	default:
		// Without a commit the reset fails, so nothing is to be done before it.
		index, err := self.submoduleGitlinks("", nil)
		plan.HasSubmodules = len(index) > 0
		return plan, err
	}
	if err != nil {
		return plan, err
	}
	plan.HasSubmodules = len(links.inHead) > 0 || len(links.inIndex) > 0

	paths := slices.Collect(maps.Keys(links.inHead))
	paths = append(paths, slices.Collect(maps.Keys(links.inIndex))...)
	slices.Sort(paths)
	paths = slices.Compact(paths)
	targetLinks := links.inHead
	if target != "HEAD" {
		targetNames, err := self.committedSubmoduleNames("", target)
		if err != nil {
			return plan, err
		}
		// A folder that an earlier reset left behind must not be forced either.
		plan.HasSubmodules = plan.HasSubmodules || len(targetNames) > 0
		if targetLinks, err = self.submoduleGitlinksIn("", target, paths); err != nil {
			return plan, err
		}
	}

	for _, p := range paths {
		checkedOut, err := self.submoduleCheckedOut(p)
		if err != nil {
			return plan, err
		}
		if !checkedOut {
			continue
		}
		current, recorded := links.inHead[p], targetLinks[p]
		// Without recursion, Git removes the folder for a file and writes into
		// it for a directory.
		overwritten, err := self.commitHasContentAt("", target, p)
		if err != nil {
			return plan, err
		}
		if overwritten {
			message := self.Tr.SubmoduleFolderInTheWay
			if current == "" && target == "HEAD" {
				message = self.Tr.SubmoduleFolderWouldBeOverwritten
			}
			return plan, errors.New(utils.ResolvePlaceholderString(message, map[string]string{"path": p}))
		}

		if staged := links.inIndex[p]; staged != "" && staged != current {
			plan.Changed = append(plan.Changed, p)
		}
		if current == "" && recorded == "" {
			plan.New = append(plan.New, p)
			continue
		}
		if links.names[p] == "" {
			continue
		}
		var visited []string
		if recorded == "" {
			// Nothing happens to it; only what it has is of interest.
			if _, err := self.inspectSubmoduleRestore(p, current, current, true,
				&SubmoduleRestore{}, &visited, &plan.Changed); err != nil {
				return plan, err
			}
			plan.Removed = append(plan.Removed, p)
			continue
		}
		skipped, err := self.submoduleUpdateSkipped("", SubmoduleState{name: links.names[p]})
		if err != nil {
			return plan, err
		}
		plan.Restored = append(plan.Restored, p)
		changed, err := self.inspectSubmoduleRestore(p, current, recorded, skipped,
			&plan.SubmoduleRestore, &visited, &plan.Changed)
		if err != nil {
			return plan, err
		}
		if !changed || plan.Blocked != nil {
			continue
		}
		for _, dir := range visited {
			if plan.Blocked = self.rejectOperationInSubmodule(dir); plan.Blocked != nil {
				break
			}
		}
	}
	if plan.Replaced != "" && plan.Blocked == nil {
		plan.Blocked = self.nestedFolderInTheWay(self.Tr.SubmoduleNestedFolderKept, plan.Replaced)
	}
	slices.Sort(plan.Changed)
	plan.Changed = slices.Compact(plan.Changed)
	return plan, nil
}

// inspectSubmoduleRestore adds to result what restoring the submodule at dir to
// target, and those below it, does. stays is for one that Git's update leaves
// where it is. changed says that something in the tree is stashed, unstaged or
// moved, and visited collects its checked-out submodules. current is the commit
// recorded for dir now, "" for none; differing collects those that have changes
// against that.
func (self *SubmoduleCommands) inspectSubmoduleRestore(
	dir, current, target string, stays bool, result *SubmoduleRestore, visited, differing *[]string,
) (changed bool, err error) {
	*visited = append(*visited, dir)
	head, err := self.submoduleHead(dir)
	if err != nil {
		return false, err
	}
	if stays {
		target = head
	}
	differs := head != "" && current != "" && head != current

	if head != "" {
		if head != target {
			changed = true
			branch, err := self.submoduleBranch(dir)
			if err != nil {
				return false, err
			}
			if branch == "" {
				count, err := self.submoduleCommitsOnNoBranch(dir, target)
				if err != nil {
					return false, err
				}
				if count > 0 {
					result.LeftBehind = append(result.LeftBehind, SubmoduleLeftBehind{Path: dir, Count: count})
				}
			}
		}

		links, err := self.readSubmoduleLinks(dir)
		if err != nil {
			return false, err
		}
		// What is recorded below once dir is at target. Where target is not
		// here yet, its HEAD is the best known.
		present, err := self.submoduleHasCommit(dir, target)
		if err != nil {
			return false, err
		}
		recorded, names := links.inHead, links.names
		if present && target != head {
			names = maps.Clone(links.names)
			targetNames, err := self.committedSubmoduleNames(dir, target)
			if err != nil {
				return false, err
			}
			maps.Copy(names, targetNames)
			if recorded, err = self.submoduleGitlinksIn(dir, target, slices.Collect(maps.Keys(names))); err != nil {
				return false, err
			}
		}
		if present && target != head && result.Replaced == "" {
			paths := slices.AppendSeq(slices.Collect(maps.Keys(links.inHead)), maps.Keys(links.inIndex))
			if result.Replaced, err = self.replacedSubmodule(dir, target, paths); err != nil {
				return false, err
			}
		}
		if err := self.findNewSubmodules(dir, links, recorded, result); err != nil {
			return false, err
		}
		if staged := links.staged(); len(staged) > 0 {
			result.Unstage = append(result.Unstage, SubmoduleStagedCommits{Path: dir, Submodules: staged})
			changed = true
			differs = true
		}

		for _, p := range slices.Sorted(maps.Keys(names)) {
			if links.inHead[p] == "" && recorded[p] == "" {
				continue
			}
			child := path.Join(dir, p)
			checkedOut, err := self.submoduleCheckedOut(child)
			if err != nil {
				return false, err
			}
			if !checkedOut {
				continue
			}
			childStays := stays || recorded[p] == ""
			if !childStays {
				if childStays, err = self.submoduleUpdateSkipped(dir, SubmoduleState{name: names[p]}); err != nil {
					return false, err
				}
			}
			childChanged, err := self.inspectSubmoduleRestore(child, links.inHead[p], recorded[p], childStays,
				result, visited, differing)
			if err != nil {
				return false, err
			}
			changed = changed || childChanged
		}
	}

	dirty, err := self.submoduleHasOwnChanges(dir)
	if err != nil {
		return false, err
	}
	if dirty {
		result.Stash = append(result.Stash, dir)
		changed = true
		differs = true
	}
	if differs {
		*differing = append(*differing, dir)
	}
	return changed, nil
}

// findNewSubmodules adds the checked-out submodules that the index of dir
// records and its HEAD does not. A reset, and so a stash, leaves their folders
// alone, unless HEAD has a file or a directory there, which is rejected.
func (self *SubmoduleCommands) findNewSubmodules(
	dir string, links submoduleLinks, recordedAfter map[string]string, result *SubmoduleRestore,
) error {
	for _, p := range slices.Sorted(maps.Keys(links.inIndex)) {
		if links.inHead[p] != "" {
			continue
		}
		full := path.Join(dir, p)
		checkedOut, err := self.submoduleCheckedOut(full)
		if err != nil {
			return err
		}
		if !checkedOut {
			continue
		}
		overwritten, err := self.commitHasContentAt(dir, "HEAD", p)
		if err != nil {
			return err
		}
		if overwritten {
			return errors.New(utils.ResolvePlaceholderString(self.Tr.SubmoduleFolderWouldBeOverwritten,
				map[string]string{"path": full}))
		}
		if recordedAfter[p] == "" {
			result.New = append(result.New, full)
		}
	}
	return nil
}

// replacedSubmodule returns the first of the paths in dir that has a checked
// out submodule where commit has a file or a directory, "" for none. Moving dir
// to commit would delete that folder, or write into it.
func (self *SubmoduleCommands) replacedSubmodule(dir, commit string, paths []string) (string, error) {
	slices.Sort(paths)
	for _, p := range paths {
		full := path.Join(dir, p)
		checkedOut, err := self.submoduleCheckedOut(full)
		if err != nil {
			return "", err
		}
		if !checkedOut {
			continue
		}
		replaced, err := self.commitHasContentAt(dir, commit, p)
		if err != nil || replaced {
			return full, err
		}
	}
	return "", nil
}

// nestedFolderInTheWay is the error, worded by template, for moving the
// submodule that contains the one at full.
func (self *SubmoduleCommands) nestedFolderInTheWay(template, full string) error {
	return errors.New(utils.ResolvePlaceholderString(template, map[string]string{"path": full}))
}

// commitHasContentAt reports whether commit, in the repository at dir, has a
// file or a directory at relativePath, or a file where one of its parent
// directories is.
func (self *SubmoduleCommands) commitHasContentAt(dir, commit, relativePath string) (bool, error) {
	for p, isParent := relativePath, false; p != "."; p, isParent = path.Dir(p), true {
		entries, err := self.submoduleTreeEntries(dir, commit, []string{p})
		if err != nil {
			return false, err
		}
		kind := entries[p].kind
		if kind == "blob" || (kind == "tree" && !isParent) {
			return true, nil
		}
	}
	return false, nil
}

// submoduleHasOwnChanges reports whether a stash in the submodule at dir has
// something to take. Submodules and other repositories are never taken.
func (self *SubmoduleCommands) submoduleHasOwnChanges(dir string) (bool, error) {
	status, err := self.submoduleOutput(dir, NewGitCmd("status").
		Arg("--porcelain", "-z", "--untracked-files=all", "--ignore-submodules=all"))
	if err != nil {
		return false, err
	}
	for _, entry := range strings.Split(status, "\x00") {
		if entry == "" {
			continue
		}
		// Only a repository is listed as an untracked directory here.
		if !strings.HasPrefix(entry, "?? ") || !strings.HasSuffix(entry, "/") {
			return true, nil
		}
	}
	return false, nil
}

func (self *SubmoduleCommands) readSubmoduleLinks(dir string) (submoduleLinks, error) {
	links := submoduleLinks{}
	var err error
	if links.inIndex, err = self.submoduleGitlinks(dir, nil); err != nil {
		return links, err
	}
	if links.names, err = self.committedSubmoduleNames(dir, "HEAD"); err != nil {
		return links, err
	}
	// HEAD's .gitmodules says what HEAD has; the index's entries are asked
	// about as well, to see whether they are staged.
	paths := slices.Collect(maps.Keys(links.names))
	paths = append(paths, slices.Collect(maps.Keys(links.inIndex))...)
	slices.Sort(paths)
	if links.inHead, err = self.submoduleGitlinksIn(dir, "HEAD", slices.Compact(paths)); err != nil {
		return links, err
	}
	worktreeNames, err := self.submoduleNames(dir)
	if err != nil {
		return links, err
	}
	for p, name := range worktreeNames {
		if links.names[p] == "" {
			links.names[p] = name
		}
	}
	return links, nil
}

// staged lists the submodules whose entry in the index differs from HEAD.
// Conflicts are not among them.
func (self submoduleLinks) staged() []string {
	var result []string
	for p, oid := range self.inIndex {
		if oid != "" && oid != self.inHead[p] {
			result = append(result, p)
		}
	}
	for p := range self.inHead {
		if _, found := self.inIndex[p]; !found {
			result = append(result, p)
		}
	}
	slices.Sort(result)
	return result
}

// committedSubmoduleNames is submoduleNames of the .gitmodules in commit.
func (self *SubmoduleCommands) committedSubmoduleNames(dir, commit string) (map[string]string, error) {
	blob, err := self.submoduleQuery(dir, NewGitCmd("rev-parse").Arg("--verify", "--quiet", commit+":.gitmodules"))
	if err != nil || blob == "" {
		return map[string]string{}, err
	}
	return self.readSubmoduleNames(dir, "--blob", blob)
}

type submoduleTreeEntry struct{ kind, oid string }

// submoduleTreeEntries returns what commit has at the paths.
func (self *SubmoduleCommands) submoduleTreeEntries(dir, commit string, paths []string) (map[string]submoduleTreeEntry, error) {
	result := map[string]submoduleTreeEntry{}
	if len(paths) == 0 {
		return result, nil
	}
	output, _, err := self.submoduleCmd(dir, NewGitCmd("ls-tree").Arg("-z", commit, "--").Arg(paths...)).
		AddEnvVars(literalPathspecsEnv).DontLog().RunWithOutputs()
	if err != nil {
		return nil, err
	}
	for _, entry := range strings.Split(output, "\x00") {
		// "<mode> <type> <oid>\t<path>"
		header, entryPath, ok := strings.Cut(entry, "\t")
		if fields := strings.Fields(header); ok && len(fields) == 3 {
			result[entryPath] = submoduleTreeEntry{kind: fields[1], oid: fields[2]}
		}
	}
	return result, nil
}

// submoduleGitlinksIn returns the submodule commits that commit records at the
// paths.
func (self *SubmoduleCommands) submoduleGitlinksIn(dir, commit string, paths []string) (map[string]string, error) {
	entries, err := self.submoduleTreeEntries(dir, commit, paths)
	result := map[string]string{}
	for p, entry := range entries {
		if entry.kind == "commit" && slices.Contains(paths, p) {
			result[p] = entry.oid
		}
	}
	return result, err
}

// UnstageSubmoduleCommits leaves the checkouts of the submodules alone.
func (self *SubmoduleCommands) UnstageSubmoduleCommits(staged []SubmoduleStagedCommits) error {
	for _, entry := range staged {
		if err := self.submoduleCmd(entry.Path, NewGitCmd("reset").Arg("--quiet", "--").Arg(entry.Submodules...)).
			AddEnvVars(literalPathspecsEnv).
			Run(); err != nil {
			return err
		}
	}
	return nil
}

// ResetHardToHead is the reset of "Nuke working tree" and of "Hard reset" in the
// reset menu of Files. With submodules, submodule.recurse must not let it force
// them: that loses their changes and can delete the folder of a new one.
func (self *WorkingTreeCommands) ResetHardToHead(hasSubmodules bool) error {
	cmdArgs := NewGitCmd("reset").Arg("--hard").
		ArgIf(hasSubmodules, "--no-recurse-submodules").
		Arg("HEAD").
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

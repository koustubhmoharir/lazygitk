package git_commands

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
)

// SubmodulePushBlock is why a submodule's commits cannot be pushed from here.
type SubmodulePushBlock uint8

const (
	SubmodulePushReady SubmodulePushBlock = iota
	// No single local branch to push has all the commits.
	SubmodulePushNoBranch
	SubmodulePushNoDestination
	// The destination, as last fetched, has commits the branch lacks.
	SubmodulePushDiverged
)

// SubmodulePush describes a submodule with commits that a parent push needs and
// that are on no remote of the submodule.
type SubmodulePush struct {
	// Path is relative to the parent's worktree, with forward slashes.
	Path string
	// Branch is the short name of the local branch to push. It, TipOID and the
	// destination are empty when there is no such branch.
	Branch, TipOID string
	// Remote and RemoteRef are empty when the branch has no push destination.
	Remote, RemoteRef string
	// Commits is how many commits pushing the tip publishes. Without a branch it
	// counts the needed commits and their unpublished ancestors.
	Commits int
	Blocked SubmodulePushBlock
}

// InspectSubmodulePush returns the submodules that have commits, needed by
// pushing sourceOID to remote, on no remote of their own. It reads local
// repositories only and never contacts a remote. It runs several processes, so
// call it from a worker.
func (self *SyncCommands) InspectSubmodulePush(sourceOID, remote string) ([]SubmodulePush, error) {
	if err := validateObjectID(sourceOID); err != nil {
		return nil, err
	}
	// Without a remote nothing can be pushed, and preparing the push says so.
	// A bare repository has no checked-out submodules.
	if remote == "" || self.repoPaths.WorktreePath() == "" {
		return nil, nil
	}
	gitlinks, err := self.pushedGitlinks(sourceOID, remote)
	if err != nil {
		return nil, fmt.Errorf("find submodule commits to push: %w", err)
	}

	var result []SubmodulePush
	for _, path := range slices.Sorted(maps.Keys(gitlinks)) {
		// Without a .git of its own, git would answer for the parent instead.
		if _, err := os.Lstat(filepath.Join(self.submoduleDir(path), ".git")); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("inspect submodule %s: %w", path, err)
		}
		push, needed, err := self.inspectSubmodule(path, gitlinks[path])
		if err != nil {
			return nil, fmt.Errorf("inspect submodule %s: %w", path, err)
		}
		if needed {
			result = append(result, push)
		}
	}
	return result, nil
}

// pushedGitlinks returns, per path, the submodule commits that the commits to
// push record.
func (self *SyncCommands) pushedGitlinks(sourceOID, remote string) (map[string][]string, error) {
	// The diff options override user configuration that would hide gitlinks.
	output, err := self.parentOutput(NewGitCmd("log").
		Arg("--raw", "-z", "--no-abbrev", "--no-renames", "--diff-merges=separate", "--root", "--ignore-submodules=none", "--format=").
		Arg(sourceOID, "--not", "--remotes="+remote, "--").
		Config("log.showSignature=false"))
	if err != nil {
		return nil, err
	}

	result := map[string][]string{}
	tokens := strings.Split(output, "\x00")
	for i := 0; i+1 < len(tokens); i++ {
		// ":<old mode> <new mode> <old oid> <new oid> <status>", then the path
		header, ok := strings.CutPrefix(strings.TrimLeft(tokens[i], "\n"), ":")
		if !ok {
			continue
		}
		i++
		fields := strings.Fields(header)
		if len(fields) < 5 || fields[1] != "160000" {
			continue
		}
		if path := tokens[i]; !slices.Contains(result[path], fields[3]) {
			result[path] = append(result[path], fields[3])
		}
	}
	return result, nil
}

func (self *SyncCommands) inspectSubmodule(path string, recorded []string) (SubmodulePush, bool, error) {
	push := SubmodulePush{Path: path}

	// Commits the submodule lacks can't be checked, as in Git's own check.
	types, err := self.submoduleOutput(path, NewGitCmd("cat-file").Arg("--batch-check=%(objecttype)"), recorded...)
	if err != nil {
		return push, false, err
	}
	var present []string
	for i, kind := range strings.Split(strings.TrimSuffix(types, "\n"), "\n") {
		if kind == "commit" && i < len(recorded) {
			present = append(present, recorded[i])
		}
	}
	if len(present) == 0 {
		return push, false, nil
	}

	output, err := self.submoduleOutput(path, NewGitCmd("rev-list").Arg("--stdin", "--not", "--remotes"), present...)
	if err != nil {
		return push, false, err
	}
	unpublished := map[string]bool{}
	for _, oid := range strings.Fields(output) {
		unpublished[oid] = true
	}
	needed := slices.DeleteFunc(present, func(oid string) bool { return !unpublished[oid] })
	if len(needed) == 0 {
		return push, false, nil
	}

	push.Branch, err = self.submodulePushBranch(path, needed)
	if err != nil {
		return push, false, err
	}
	if push.Branch == "" {
		push.Blocked = SubmodulePushNoBranch
		push.Commits, err = self.submoduleUnpublishedCount(path, needed...)
		return push, true, err
	}
	if err := self.inspectSubmoduleDestination(&push); err != nil {
		return push, false, err
	}
	push.Commits, err = self.submoduleUnpublishedCount(path, push.TipOID)
	return push, true, err
}

// submodulePushBranch returns the checked-out branch if it has all the commits,
// else the only local branch that does, else "".
func (self *SyncCommands) submodulePushBranch(path string, needed []string) (string, error) {
	var candidates []string
	current := ""
	for i, oid := range needed {
		output, err := self.submoduleOutput(path, NewGitCmd("for-each-ref").
			Arg("--contains="+oid, "--format=%(HEAD)%(refname)", "refs/heads"))
		if err != nil {
			return "", err
		}
		var containing []string
		for _, line := range strings.Split(strings.TrimSuffix(output, "\n"), "\n") {
			if line == "" {
				continue
			}
			// %(HEAD) is "*" for the checked-out branch and a space otherwise.
			name := strings.TrimPrefix(line[1:], "refs/heads/")
			if line[0] == '*' {
				current = name
			}
			containing = append(containing, name)
		}
		if i == 0 {
			candidates = containing
		} else {
			candidates = slices.DeleteFunc(candidates, func(name string) bool { return !slices.Contains(containing, name) })
		}
		if len(candidates) == 0 {
			return "", nil
		}
	}
	if slices.Contains(candidates, current) {
		return current, nil
	}
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	return "", nil
}

func (self *SyncCommands) inspectSubmoduleDestination(push *SubmodulePush) error {
	output, err := self.submoduleOutput(push.Path, NewGitCmd("for-each-ref").
		Arg("--format=%(objectname)%00%(push:remotename)%00%(push:remoteref)%00%(push)%00%(upstream:remoteref)", "refs/heads/"+push.Branch))
	if err != nil {
		return err
	}
	fields := strings.Split(strings.TrimSuffix(output, "\n"), "\x00")
	if len(fields) != 5 {
		return fmt.Errorf("unexpected description of branch %q", push.Branch)
	}
	tip, remote, remoteRef, tracking, upstreamRef := fields[0], fields[1], fields[2], fields[3], fields[4]
	push.TipOID = tip

	// Without a tracking ref a push could never be seen to have published
	// anything, and "." publishes nothing.
	if remote == "" || remote == "." || tracking == "" {
		push.Blocked = SubmodulePushNoDestination
		return nil
	}
	// Git reports the destination ref only when a push refspec names it.
	// Otherwise push.default decides it.
	if remoteRef == "" {
		mode, err := self.submoduleOutput(push.Path, NewGitCmd("config").Arg("--default", "simple", "--get", "push.default"))
		if err != nil {
			return err
		}
		switch strings.TrimSpace(mode) {
		case "upstream", "tracking":
			remoteRef = upstreamRef
		default:
			remoteRef = "refs/heads/" + push.Branch
		}
	}
	push.Remote, push.RemoteRef = remote, remoteRef

	fetched, err := self.submoduleOutput(push.Path, NewGitCmd("for-each-ref").Arg("--format=%(objectname)", tracking))
	if err != nil {
		return err
	}
	if fetched = strings.TrimSpace(fetched); fetched != "" {
		missing, err := self.submoduleOutput(push.Path, NewGitCmd("rev-list").Arg("--max-count=1", fetched, "--not", tip))
		if err != nil {
			return err
		}
		if strings.TrimSpace(missing) != "" {
			push.Blocked = SubmodulePushDiverged
		}
	}
	return nil
}

func (self *SyncCommands) submoduleUnpublishedCount(path string, tips ...string) (int, error) {
	output, err := self.submoduleOutput(path, NewGitCmd("rev-list").Arg("--count", "--stdin", "--not", "--remotes"), tips...)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(output))
}

// SubmodulePushCommand pushes the inspected tip, and nothing else, without
// force.
func (self *SyncCommands) SubmodulePushCommand(push SubmodulePush, task gocui.Task) (*oscommands.CmdObj, error) {
	if push.Blocked != SubmodulePushReady {
		return nil, fmt.Errorf("submodule %s cannot be pushed", push.Path)
	}
	return self.submoduleCmd(push.Path, NewGitCmd("push").
		Arg("--porcelain", "--no-follow-tags", "--recurse-submodules=check").
		Arg("--", push.Remote, push.TipOID+":"+push.RemoteRef)).
		DisableLockRetries().PromptOnCredentialRequest(task), nil
}

// SubmoduleFetchCommand fetches every remote of one submodule.
func (self *SyncCommands) SubmoduleFetchCommand(path string, task gocui.Task) *oscommands.CmdObj {
	return self.submoduleCmd(path, NewGitCmd("fetch").
		Arg("--all", "--no-recurse-submodules", "--no-write-fetch-head")).
		PromptOnCredentialRequest(task)
}

func (self *SyncCommands) submoduleDir(path string) string {
	return filepath.Join(self.repoPaths.WorktreePath(), filepath.FromSlash(path))
}

func (self *SyncCommands) submoduleCmd(path string, args *GitCommandBuilder) *oscommands.CmdObj {
	return ForOtherRepo(self.cmd.New(args.ToArgv()).SetWd(self.submoduleDir(path)))
}

// submoduleOutput runs a read-only query. Object IDs go to stdin, one per line,
// because a long history can need more than a command line holds.
func (self *SyncCommands) submoduleOutput(path string, args *GitCommandBuilder, stdin ...string) (string, error) {
	cmd := self.submoduleCmd(path, args).DontLog()
	if len(stdin) > 0 {
		cmd.SetStdin(strings.Join(stdin, "\n") + "\n")
	}
	stdout, _, err := cmd.RunWithOutputs()
	return stdout, err
}

func (self *SyncCommands) parentOutput(args *GitCommandBuilder) (string, error) {
	stdout, _, err := self.cmd.New(args.ToArgv()).SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutputs()
	return stdout, err
}

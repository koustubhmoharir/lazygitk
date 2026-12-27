package git_commands

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// submodulePushRepos is a parent with one submodule at "sub". Both are on main,
// pushed to their own bare remote.
type submodulePushRepos struct {
	t                                  *testing.T
	root, bare, sub, subBare, recorded string
}

func newSubmodulePushRepos(t *testing.T) submodulePushRepos {
	t.Helper()
	dir := t.TempDir()
	r := submodulePushRepos{t: t, root: filepath.Join(dir, "parent"), bare: filepath.Join(dir, "parent.git"), subBare: filepath.Join(dir, "sub.git")}
	r.sub = filepath.Join(r.root, "sub")
	seed := filepath.Join(dir, "seed")
	for _, path := range []string{r.bare, r.subBare} {
		gitTest(t, dir, "init", "--bare", "-q", "-b", "main", path)
	}
	for _, path := range []string{seed, r.root} {
		gitTest(t, dir, "init", "-q", "-b", "main", path)
		submodulePushIdentity(t, path)
	}
	r.recorded = branchPlacementTestCommit(t, seed, "file", "base\n", "sub base")
	gitTest(t, seed, "push", "-q", r.subBare, "main")
	gitTest(t, r.root, "-c", "protocol.file.allow=always", "submodule", "add", "-q", r.subBare, "sub")
	submodulePushIdentity(t, r.sub)
	gitTest(t, r.root, "commit", "-qm", "add submodule")
	gitTest(t, r.root, "remote", "add", "origin", r.bare)
	gitTest(t, r.root, "push", "-q", "-u", "origin", "main")
	return r
}

func submodulePushIdentity(t *testing.T, dir string) {
	t.Helper()
	gitTest(t, dir, "config", "user.name", "Test")
	gitTest(t, dir, "config", "user.email", "test@example.invalid")
}

func (r submodulePushRepos) subCommit(message string) string {
	r.t.Helper()
	gitTest(r.t, r.sub, "commit", "-q", "--allow-empty", "-m", message)
	return gitTest(r.t, r.sub, "rev-parse", "HEAD")
}

// record commits the submodule's checked-out commit in the parent and returns
// the parent's new tip.
func (r submodulePushRepos) record() string {
	r.t.Helper()
	gitTest(r.t, r.root, "add", "sub")
	gitTest(r.t, r.root, "commit", "-qm", "record sub")
	return r.head()
}

func (r submodulePushRepos) head() string {
	r.t.Helper()
	return gitTest(r.t, r.root, "rev-parse", "HEAD")
}

func (r submodulePushRepos) inspect() []SubmodulePush {
	r.t.Helper()
	result, err := branchSyncTestCommands(r.t, r.root).InspectSubmodulePush(r.head(), "origin")
	branchPushRequireNoError(r.t, err)
	return result
}

func TestSubmodulePushInspection(t *testing.T) {
	ready := func(branch string, commits int) func(submodulePushRepos) []SubmodulePush {
		return func(r submodulePushRepos) []SubmodulePush {
			return []SubmodulePush{{
				Path: "sub", Branch: branch, TipOID: gitTest(r.t, r.sub, "rev-parse", "refs/heads/"+branch),
				Remote: "origin", RemoteRef: "refs/heads/" + branch, Commits: commits,
			}}
		}
	}
	none := func(submodulePushRepos) []SubmodulePush { return nil }
	noBranch := func(submodulePushRepos) []SubmodulePush {
		return []SubmodulePush{{Path: "sub", Commits: 1, Blocked: SubmodulePushNoBranch}}
	}

	for _, tc := range []struct {
		name  string
		setup func(r submodulePushRepos)
		want  func(r submodulePushRepos) []SubmodulePush
	}{
		{name: "nothing to push", setup: func(submodulePushRepos) {}, want: none},
		{name: "submodule commit already pushed", setup: func(r submodulePushRepos) {
			r.subCommit("one")
			gitTest(r.t, r.sub, "push", "-q")
			r.record()
		}, want: none},
		{name: "unpushed on the current branch", setup: func(r submodulePushRepos) {
			r.subCommit("one")
			r.record()
			// Not recorded, but pushing the tip publishes it too.
			r.subCommit("two")
		}, want: ready("main", 2)},
		{name: "detached and on no branch", setup: func(r submodulePushRepos) {
			gitTest(r.t, r.sub, "checkout", "-q", "--detach")
			r.subCommit("one")
			r.record()
		}, want: noBranch},
		{name: "detached but on one other branch", setup: func(r submodulePushRepos) {
			gitTest(r.t, r.sub, "checkout", "-q", "-b", "topic", "--track", "origin/main")
			gitTest(r.t, r.sub, "config", "push.default", "current")
			r.subCommit("one")
			r.record()
			gitTest(r.t, r.sub, "checkout", "-q", "--detach")
		}, want: ready("topic", 1)},
		{name: "on several branches, none checked out", setup: func(r submodulePushRepos) {
			r.subCommit("one")
			r.record()
			gitTest(r.t, r.sub, "branch", "copy")
			gitTest(r.t, r.sub, "checkout", "-q", "--detach")
		}, want: noBranch},
		{name: "on several branches, one checked out", setup: func(r submodulePushRepos) {
			r.subCommit("one")
			r.record()
			gitTest(r.t, r.sub, "branch", "copy")
		}, want: ready("main", 1)},
		{name: "upstream with another name", setup: func(r submodulePushRepos) {
			gitTest(r.t, r.sub, "checkout", "-q", "-b", "topic", "--track", "origin/main")
			gitTest(r.t, r.sub, "config", "push.default", "upstream")
			r.subCommit("one")
			r.record()
		}, want: func(r submodulePushRepos) []SubmodulePush {
			want := ready("topic", 1)(r)
			want[0].RemoteRef = "refs/heads/main"
			return want
		}},
		{name: "push refspec", setup: func(r submodulePushRepos) {
			gitTest(r.t, r.sub, "config", "remote.origin.push", "refs/heads/*:refs/heads/review/*")
			r.subCommit("one")
			r.record()
		}, want: func(r submodulePushRepos) []SubmodulePush {
			want := ready("main", 1)(r)
			want[0].RemoteRef = "refs/heads/review/main"
			return want
		}},
		{name: "no push destination", setup: func(r submodulePushRepos) {
			gitTest(r.t, r.sub, "checkout", "-q", "-b", "topic")
			r.subCommit("one")
			r.record()
		}, want: func(r submodulePushRepos) []SubmodulePush {
			return []SubmodulePush{{Path: "sub", Branch: "topic", TipOID: gitTest(r.t, r.sub, "rev-parse", "topic"), Commits: 1, Blocked: SubmodulePushNoDestination}}
		}},
		{name: "diverged", setup: func(r submodulePushRepos) {
			r.subCommit("theirs")
			gitTest(r.t, r.sub, "push", "-q")
			gitTest(r.t, r.sub, "reset", "-q", "--hard", "HEAD^")
			r.subCommit("ours")
			r.record()
		}, want: func(r submodulePushRepos) []SubmodulePush {
			want := ready("main", 1)(r)
			want[0].Blocked = SubmodulePushDiverged
			return want
		}},
		{name: "not checked out", setup: func(r submodulePushRepos) {
			r.subCommit("one")
			r.record()
			gitTest(r.t, r.root, "submodule", "deinit", "-q", "-f", "sub")
		}, want: none},
		{name: "commit the submodule does not have", setup: func(r submodulePushRepos) {
			gitTest(r.t, r.root, "update-index", "--cacheinfo", "160000,1111111111111111111111111111111111111111,sub")
			gitTest(r.t, r.root, "commit", "-qm", "record a missing commit")
		}, want: none},
		{name: "only in an intermediate parent commit", setup: func(r submodulePushRepos) {
			// A diff configuration that hides gitlinks must not hide them here.
			gitTest(r.t, r.root, "config", "diff.ignoreSubmodules", "all")
			r.subCommit("one")
			gitTest(r.t, r.root, "-c", "diff.ignoreSubmodules=none", "add", "sub")
			gitTest(r.t, r.root, "commit", "-qm", "record unpushed")
			gitTest(r.t, r.sub, "checkout", "-q", r.recorded)
			gitTest(r.t, r.root, "-c", "diff.ignoreSubmodules=none", "add", "sub")
			gitTest(r.t, r.root, "commit", "-qm", "record pushed")
			gitTest(r.t, r.sub, "checkout", "-q", "main")
		}, want: ready("main", 1)},
		{name: "remote without tracking refs", setup: func(r submodulePushRepos) {
			r.subCommit("one")
			r.record()
			gitTest(r.t, r.root, "commit", "-q", "--allow-empty", "-m", "later")
			gitTest(r.t, r.root, "update-ref", "-d", "refs/remotes/origin/main")
		}, want: ready("main", 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newSubmodulePushRepos(t)
			tc.setup(r)
			assert.Equal(t, tc.want(r), r.inspect())
		})
	}
}

func TestSubmodulePushPublishesTheTip(t *testing.T) {
	r := newSubmodulePushRepos(t)
	r.subCommit("one")
	r.record()
	tip := r.subCommit("two")
	gitTest(t, r.sub, "tag", "-a", "-m", "tag", "annotated")
	gitTest(t, r.sub, "config", "push.followTags", "true")
	pushes := r.inspect()
	// The branch moves after the inspection; the reviewed tip is what goes.
	r.subCommit("three")
	commands := branchSyncTestCommands(t, r.root)
	cmd, err := commands.SubmodulePushCommand(pushes[0], nil)
	branchPushRequireNoError(t, err)
	assert.Equal(t, []string{"git", "push", "--porcelain", "--no-follow-tags", "--recurse-submodules=check", "--", "origin", tip + ":refs/heads/main"}, cmd.Args())
	assert.True(t, cmd.LockRetriesDisabled())
	output, err := cmd.GetCmd().CombinedOutput()
	branchPushRequireNoError(t, err, string(output))
	assert.Equal(t, tip, gitTest(t, r.subBare, "rev-parse", "main"))
	assert.Empty(t, gitTest(t, r.subBare, "tag"))
	assert.Empty(t, r.inspect())

	_, err = commands.SubmodulePushCommand(SubmodulePush{Path: "sub", Blocked: SubmodulePushDiverged}, nil)
	assert.Error(t, err)
}

func TestSubmodulePushFetchUpdatesRemoteRefs(t *testing.T) {
	r := newSubmodulePushRepos(t)
	tip := r.subCommit("one")
	r.record()
	// Published without the submodule's tracking ref learning of it.
	gitTest(t, r.subBare, "-c", "protocol.file.allow=always", "fetch", "-q", r.sub, "+main:main")
	assert.Len(t, r.inspect(), 1)
	output, err := branchSyncTestCommands(t, r.root).SubmoduleFetchCommand("sub", nil).GetCmd().CombinedOutput()
	branchPushRequireNoError(t, err, string(output))
	assert.Equal(t, tip, gitTest(t, r.sub, "rev-parse", "origin/main"))
	assert.Empty(t, r.inspect())
}

func TestSubmodulePushGitRefusesTheParent(t *testing.T) {
	r := newSubmodulePushRepos(t)
	r.subCommit("one")
	tip := r.record()
	before := gitTest(t, r.bare, "rev-parse", "main")
	commands := branchSyncTestCommands(t, r.root)
	plan, err := commands.PrepareBranchPush("main", tip, BranchPushOptions{Remote: "origin", DestinationRef: "refs/heads/main"})
	branchPushRequireNoError(t, err)
	output, err := runBranchPush(t, commands, plan)
	assert.Error(t, err)
	assert.Contains(t, string(output), "sub")
	assert.Equal(t, before, gitTest(t, r.bare, "rev-parse", "main"))
}

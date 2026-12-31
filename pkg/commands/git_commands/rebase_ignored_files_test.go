package git_commands

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func TestRebaseIgnoredFilesApprovalAndFreshFingerprint(t *testing.T) {
	root := initHistoricalRepo(t)
	selectedCommitRebaseCommit(t, root, "base", "base\n", "base")
	baseBranch := gitTest(t, root, "branch", "--show-current")
	gitTest(t, root, "checkout", "-qb", "topic")
	selectedCommitRebaseCommit(t, root, "topic", "topic\n", "topic")
	gitTest(t, root, "checkout", "-q", baseBranch)
	target := selectedCommitRebaseCommit(t, root, "collision", "target\n", "target")
	gitTest(t, root, "checkout", "-q", "topic")
	writeTestFile(t, filepath.Join(root, ".gitignore"), []byte("collision\n"), 0o644)
	collision := filepath.Join(root, "collision")
	writeTestFile(t, collision, []byte("precious\n"), 0o600)
	commands := selectedCommitRebaseCommands(t, root)
	plan, err := commands.PrepareSelectedCommitRebase(target, false)
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, []string{"collision"}, plan.IgnoredFiles())
	plan.IgnoredFiles()[0] = "mutated"
	_, err = commands.SelectedCommitRebaseCommand(plan)
	assert.ErrorIs(t, err, ErrRebaseIgnoredApprovalRequired)
	approved := plan.WithIgnoredFilesApproved()
	cmd, err := commands.SelectedCommitRebaseCommand(approved)
	selectedRebaseRequireNoError(t, err)
	selectedRebaseRequireNoError(t, cmd.Run())
	contents, err := os.ReadFile(collision)
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, "target\n", string(contents))
}

func TestRebaseIgnoredFilesAmbiguousTargetRefKeepsFirstRiskPath(t *testing.T) {
	root := initHistoricalRepo(t)
	selectedCommitRebaseCommit(t, root, "base", "base\n", "base")
	baseBranch := gitTest(t, root, "branch", "--show-current")
	gitTest(t, root, "checkout", "-qb", "topic")
	selectedCommitRebaseCommit(t, root, "topic", "topic\n", "topic")
	topicOID := gitTest(t, root, "rev-parse", "HEAD")
	gitTest(t, root, "checkout", "-q", baseBranch)
	target := selectedCommitRebaseCommit(t, root, "aaa-risk", "target\n", "first target path")
	gitTest(t, root, "update-ref", "refs/heads/"+target, topicOID)
	gitTest(t, root, "checkout", "-q", "topic")
	writeTestFile(t, filepath.Join(root, ".gitignore"), []byte("aaa-risk\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "aaa-risk"), []byte("user bytes\n"), 0o600)
	commands := selectedCommitRebaseCommands(t, root)
	plan, err := commands.PrepareSelectedCommitRebase(target, false)
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, []string{"aaa-risk"}, plan.IgnoredFiles())
	_, err = commands.SelectedCommitRebaseCommand(plan)
	assert.ErrorIs(t, err, ErrRebaseIgnoredApprovalRequired)
}

func TestRebaseIgnoredFilesANSIPathBytes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("control bytes are not valid in Windows filenames")
	}
	root := initHistoricalRepo(t)
	selectedCommitRebaseCommit(t, root, "base", "base\n", "base")
	baseBranch := gitTest(t, root, "branch", "--show-current")
	gitTest(t, root, "checkout", "-qb", "topic")
	selectedCommitRebaseCommit(t, root, "topic", "topic\n", "topic")
	gitTest(t, root, "checkout", "-q", baseBranch)
	path := "aaa-\x1b[31m-risk"
	target := selectedCommitRebaseCommit(t, root, path, "target\n", "ANSI path")
	gitTest(t, root, "checkout", "-q", "topic")
	writeTestFile(t, filepath.Join(root, ".gitignore"), []byte("aaa-*\n"), 0o644)
	writeTestFile(t, filepath.Join(root, path), []byte("user bytes\n"), 0o600)
	plan, err := selectedCommitRebaseCommands(t, root).PrepareSelectedCommitRebase(target, false)
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, []string{path}, plan.IgnoredFiles())
}

func TestRebaseIgnoredFilesChangedAfterApprovalRequiresReview(t *testing.T) {
	root := initHistoricalRepo(t)
	selectedCommitRebaseCommit(t, root, "base", "base\n", "base")
	baseBranch := gitTest(t, root, "branch", "--show-current")
	gitTest(t, root, "checkout", "-qb", "topic")
	selectedCommitRebaseCommit(t, root, "topic", "topic\n", "topic")
	gitTest(t, root, "checkout", "-q", baseBranch)
	target := selectedCommitRebaseCommit(t, root, "risk", "target\n", "target")
	gitTest(t, root, "checkout", "-q", "topic")
	writeTestFile(t, filepath.Join(root, ".gitignore"), []byte("risk\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "risk"), []byte("one"), 0o644)
	commands := selectedCommitRebaseCommands(t, root)
	plan, err := commands.PrepareSelectedCommitRebase(target, false)
	selectedRebaseRequireNoError(t, err)
	approved := plan.WithIgnoredFilesApproved()
	writeTestFile(t, filepath.Join(root, "risk"), []byte("two"), 0o644)
	_, err = commands.SelectedCommitRebaseCommand(approved)
	assert.ErrorIs(t, err, ErrSelectedCommitRebaseChanged)
}

func TestRebaseIgnoredFilesApprovalInvalidatedByRiskSetAndMode(t *testing.T) {
	for _, change := range []string{"new", "deleted", "mode", "type"} {
		t.Run(change, func(t *testing.T) {
			if change == "mode" && runtime.GOOS == "windows" {
				t.Skip("Windows does not reliably expose Unix permission mode changes")
			}
			root := initHistoricalRepo(t)
			selectedCommitRebaseCommit(t, root, "base", "base\n", "base")
			baseBranch := gitTest(t, root, "branch", "--show-current")
			gitTest(t, root, "checkout", "-qb", "topic")
			selectedCommitRebaseCommit(t, root, "topic", "topic\n", "topic")
			gitTest(t, root, "checkout", "-q", baseBranch)
			target := selectedCommitRebaseCommit(t, root, "risk", "target\n", "target")
			gitTest(t, root, "checkout", "-q", "topic")
			writeTestFile(t, filepath.Join(root, ".gitignore"), []byte("risk\nnew-risk\n"), 0o644)
			riskPath := filepath.Join(root, "risk")
			if change != "new" {
				writeTestFile(t, riskPath, []byte("risk"), 0o600)
			}
			commands := selectedCommitRebaseCommands(t, root)
			plan, err := commands.PrepareSelectedCommitRebase(target, false)
			selectedRebaseRequireNoError(t, err)
			if change == "new" {
				writeTestFile(t, riskPath, []byte("new"), 0o600)
			} else if change == "deleted" {
				if err := os.Remove(riskPath); err != nil {
					t.Fatal(err)
				}
			} else if change == "type" {
				if err := os.Remove(riskPath); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink("destination", riskPath); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
			} else if err := os.Chmod(riskPath, 0o644); err != nil {
				t.Fatal(err)
			}
			_, err = commands.SelectedCommitRebaseCommand(plan.WithIgnoredFilesApproved())
			assert.ErrorIs(t, err, ErrSelectedCommitRebaseChanged)
		})
	}
}

func TestRebaseIgnoredFilesUnicodeNewlinePath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows filenames cannot contain line feeds")
	}
	root := initHistoricalRepo(t)
	selectedCommitRebaseCommit(t, root, "base", "base\n", "base")
	baseBranch := gitTest(t, root, "branch", "--show-current")
	gitTest(t, root, "checkout", "-qb", "topic")
	selectedCommitRebaseCommit(t, root, "topic", "topic\n", "topic")
	gitTest(t, root, "checkout", "-q", baseBranch)
	target := selectedCommitRebaseCommit(t, root, "雪\nfile", "target\n", "unicode newline path")
	gitTest(t, root, "checkout", "-q", "topic")
	writeTestFile(t, filepath.Join(root, ".git", "info", "exclude"), []byte("*\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "雪\nfile"), []byte("ignored bytes"), 0o600)
	plan, err := selectedCommitRebaseCommands(t, root).PrepareSelectedCommitRebase(target, false)
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, []string{"雪\nfile"}, plan.IgnoredFiles())
}

func TestRebaseIgnoredFilesSymlinkAndIgnoreCase(t *testing.T) {
	root := initHistoricalRepo(t)
	selectedCommitRebaseCommit(t, root, "base", "base\n", "base")
	baseBranch := gitTest(t, root, "branch", "--show-current")
	gitTest(t, root, "checkout", "-qb", "topic")
	selectedCommitRebaseCommit(t, root, "topic", "topic\n", "topic")
	gitTest(t, root, "checkout", "-q", baseBranch)
	target := selectedCommitRebaseCommit(t, root, "casepath", "case target\n", "case path")
	gitTest(t, root, "checkout", "-q", "topic")
	writeTestFile(t, filepath.Join(root, ".git", "info", "exclude"), []byte("*\n"), 0o644)
	if err := os.Symlink("destination 雪", filepath.Join(root, "CasePath")); err != nil {
		t.Skipf("symlink creation is unavailable: %v", err)
	}
	gitTest(t, root, "config", "core.ignoreCase", "true")
	plan, err := selectedCommitRebaseCommands(t, root).PrepareSelectedCommitRebase(target, false)
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, []string{"CasePath"}, plan.IgnoredFiles())
}

func TestRebaseIgnoredFilesConservativeCandidatesAndUnrelatedIgnore(t *testing.T) {
	root := initHistoricalRepo(t)
	selectedCommitRebaseCommit(t, root, "base", "base\n", "base")
	branch := gitTest(t, root, "branch", "--show-current")
	gitTest(t, root, "checkout", "-qb", "topic")
	transientPath := "transient\n雪"
	if runtime.GOOS == "windows" {
		transientPath = "transient 雪"
	}
	selectedCommitRebaseCommit(t, root, transientPath, "once\n", "add transient")
	gitTest(t, root, "rm", "--", transientPath)
	gitTest(t, root, "commit", "-qm", "delete transient")
	gitTest(t, root, "checkout", "-q", branch)
	target := selectedCommitRebaseCommit(t, root, "target", "target\n", "target")
	gitTest(t, root, "checkout", "-q", "topic")
	writeTestFile(t, filepath.Join(root, ".gitignore"), []byte("transient*\nunrelated\n"), 0o644)
	writeTestFile(t, filepath.Join(root, transientPath), []byte("possibly gone"), 0o644)
	writeTestFile(t, filepath.Join(root, "unrelated"), []byte("safe"), 0o644)
	plan, err := selectedCommitRebaseCommands(t, root).PrepareSelectedCommitRebase(target, false)
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, []string{transientPath}, plan.IgnoredFiles())
}

func TestRebaseIgnoredFingerprintFramesFileContents(t *testing.T) {
	fingerprint := func(contents string) []byte {
		path := filepath.Join(t.TempDir(), "file")
		writeTestFile(t, path, []byte(contents), 0o644)
		info, err := os.Lstat(path)
		selectedRebaseRequireNoError(t, err)
		h := sha256.New()
		selectedRebaseRequireNoError(t, fingerprintRegularFile(h, path, info))
		contentHash := sha256.Sum256([]byte(contents))
		framedHash := sha256.Sum256(contentHash[:])
		assert.Equal(t, framedHash[:], h.Sum(nil), "record must contain a fixed-size content digest, not raw bytes")
		return h.Sum(nil)
	}
	first := fingerprint("abc")
	second := fingerprint("abcd")
	assert.Len(t, first, sha256.Size)
	assert.Len(t, second, sha256.Size)
	assert.NotEqual(t, first, second)
}

func TestRebaseIgnoredFilesRecursiveSubmoduleOverwriteProbe(t *testing.T) {
	root := initHistoricalRepo(t)
	childSource := filepath.Join(t.TempDir(), "child-source")
	if err := os.MkdirAll(childSource, 0o755); err != nil {
		t.Fatal(err)
	}
	runGitAt(t, childSource, "init", "-q")
	runGitAt(t, childSource, "config", "user.name", "Test")
	runGitAt(t, childSource, "config", "user.email", "test@example.invalid")
	writeTestFile(t, filepath.Join(childSource, "base"), []byte("base\n"), 0o644)
	runGitAt(t, childSource, "add", "--", "base")
	runGitAt(t, childSource, "commit", "-qm", "child base")
	childBase := runGitAt(t, childSource, "rev-parse", "HEAD")
	writeTestFile(t, filepath.Join(childSource, "collision"), []byte("target child bytes\n"), 0o644)
	runGitAt(t, childSource, "add", "--", "collision")
	runGitAt(t, childSource, "commit", "-qm", "introduce child collision")
	childTarget := runGitAt(t, childSource, "rev-parse", "HEAD")

	runGitAt(t, root, "-c", "protocol.file.allow=always", "submodule", "add", "-q", childSource, "child")
	runGitAt(t, filepath.Join(root, "child"), "checkout", "--detach", "-q", childBase)
	runGitAt(t, root, "add", "--", "child")
	runGitAt(t, root, "commit", "-qam", "add child")
	baseBranch := runGitAt(t, root, "branch", "--show-current")
	runGitAt(t, root, "checkout", "-qb", "topic")
	selectedCommitRebaseCommit(t, root, "topic", "topic\n", "topic commit")
	runGitAt(t, root, "checkout", "-q", baseBranch)
	runGitAt(t, filepath.Join(root, "child"), "checkout", "--detach", "-q", childTarget)
	runGitAt(t, root, "add", "--", "child")
	runGitAt(t, root, "commit", "-qm", "advance child")
	target := runGitAt(t, root, "rev-parse", "HEAD")
	runGitAt(t, root, "checkout", "-q", "topic")
	runGitAt(t, filepath.Join(root, "child"), "checkout", "--detach", "-q", childBase)
	runGitAt(t, filepath.Join(root, "child"), "checkout", "-qb", "child-topic")
	ignoreFile := runGitAt(t, filepath.Join(root, "child"), "rev-parse", "--path-format=absolute", "--git-path", "info/exclude")
	writeTestFile(t, ignoreFile, []byte("collision\n"), 0o644)
	collision := filepath.Join(root, "child", "collision")
	writeTestFile(t, collision, []byte("ignored child bytes\n"), 0o600)
	runGitAt(t, root, "config", "submodule.recurse", "true")

	commands := selectedCommitRebaseCommands(t, root)
	plan, err := commands.PrepareSelectedCommitRebase(target, false)
	selectedRebaseRequireNoError(t, err)
	cmd, err := commands.SelectedCommitRebaseCommand(plan)
	selectedRebaseRequireNoError(t, err)
	selectedRebaseRequireNoError(t, cmd.Run())
	contents, err := os.ReadFile(collision)
	selectedRebaseRequireNoError(t, err)
	childHead := runGitAt(t, filepath.Join(root, "child"), "rev-parse", "HEAD")
	assert.Equal(t, childBase, childHead, "native parent rebase leaves the child checkout at its original gitlink")
	assert.Equal(t, "ignored child bytes\n", string(contents), "the ignored child collision remains unchanged")
}

func runGitAt(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", dir}, args...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s failed: %v\n%s", args, dir, err, output)
	}
	return strings.TrimSuffix(string(output), "\n")
}

func TestRebasePathCollisionAndNULPathParsing(t *testing.T) {
	for _, test := range []struct {
		path          string
		candidates    []string
		wantCollision bool
	}{
		{"cache", []string{"cache/file"}, true},
		{"cache/file/deeper", []string{"cache"}, true},
		{"cache/a", []string{"cache/a"}, true},
		{"cache2", []string{"cache"}, false},
	} {
		candidateSet := make(map[string]struct{}, len(test.candidates))
		for _, candidate := range test.candidates {
			candidateSet[candidate] = struct{}{}
		}
		assert.Equal(t, test.wantCollision, rebaseCandidatePathCollides(test.path, candidateSet, test.candidates))
	}
	assert.Equal(t, []string{"line\nbreak", "雪"}, nulPaths([]byte("line\nbreak\x00雪\x00")))
}

// fullIgnoredRiskOracle applies the collision test to every entry of the full
// listing, which is the policy the collapsed search must reproduce.
func fullIgnoredRiskOracle(t *testing.T, root string, candidates []string, ignoreCase bool) []string {
	t.Helper()
	output := runGitAt(t, root, "ls-files", "--others", "--ignored", "--exclude-standard", "-z")
	candidateSet := make(map[string]struct{})
	var sorted []string
	for _, candidate := range candidates {
		key := rebasePathKey(candidate, ignoreCase)
		candidateSet[key] = struct{}{}
		sorted = append(sorted, key)
	}
	slices.Sort(sorted)
	want := []string{}
	for _, path := range nulPaths([]byte(output)) {
		if rebaseCandidatePathCollides(rebasePathKey(path, ignoreCase), candidateSet, sorted) {
			want = append(want, path)
		}
	}
	return want
}

// collapsedIgnoredRiskFixture makes every shape the collapsed search must handle.
func collapsedIgnoredRiskFixture(t *testing.T) string {
	t.Helper()
	root := initHistoricalRepo(t)
	writeTestFile(t, filepath.Join(root, "tracked.txt"), []byte("tracked\n"), 0o644)
	writeTestFile(t, filepath.Join(root, ".gitignore"), []byte(strings.Join([]string{
		"/build/", "*.ign", "/emptyign/", "/repoign/", "/mixed/", "/outer/",
		"/sp ace/", `/\[br\]/`, `/st\*r/`, "/:lead/", "/ñé/", "",
	}, "\n")), 0o644)
	gitTest(t, root, "add", ".gitignore", "tracked.txt")
	gitTest(t, root, "commit", "-qm", "base")
	writeTestFile(t, filepath.Join(root, "build", "a.bin"), []byte("a\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "build", "sub", "b.bin"), []byte("b\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "build", "repo", "y.txt"), []byte("y\n"), 0o644)
	gitTest(t, filepath.Join(root, "build", "repo"), "init", "-q")
	writeTestFile(t, filepath.Join(root, "ign_only", "c.ign"), []byte("c\n"), 0o644)
	selectedRebaseRequireNoError(t, os.MkdirAll(filepath.Join(root, "emptyign"), 0o755))
	writeTestFile(t, filepath.Join(root, "repoign", "q.txt"), []byte("q\n"), 0o644)
	gitTest(t, filepath.Join(root, "repoign"), "init", "-q")
	writeTestFile(t, filepath.Join(root, "mixed", "keep.txt"), []byte("tracked in ignored folder\n"), 0o644)
	gitTest(t, root, "add", "-f", "mixed/keep.txt")
	writeTestFile(t, filepath.Join(root, "mixed", "x.bin"), []byte("x\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "outer", "inner", "deep.bin"), []byte("d\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "sp ace", "[br]", "f*.bin"), []byte("s\n"), 0o644)
	writeTestFile(t, filepath.Join(root, ":lead", "f"), []byte("l\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "ñé", "ü.bin"), []byte("u\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "st*r", "a.bin"), []byte("a\n"), 0o644)
	return root
}

func TestCollidingIgnoredPathsMatchFullListing(t *testing.T) {
	cases := []struct {
		name       string
		candidates []string
	}{
		{"file inside a collapsed folder", []string{"build/sub/b.bin"}},
		{"the collapsed folder itself", []string{"build"}},
		{"a parent of a file inside a folder", []string{"outer/inner"}},
		{"a candidate under an ignored file", []string{"ign_only/c.ign/x"}},
		{"no collision", []string{"tracked.txt", "nothing/here"}},
		{"a folder with only ignored files", []string{"ign_only"}},
		{"a folder with only ignored files and an unrelated candidate", []string{"ign_only/other"}},
		{"an ignored folder with a tracked file", []string{"mixed"}},
		{"an empty ignored folder", []string{"emptyign"}},
		{"a repository inside an ignored folder", []string{"build/repo"}},
		{"a parent of a repository inside an ignored folder", []string{"build/repo/y.txt"}},
		{"a repository that is ignored", []string{"repoign"}},
		{"a repository under a candidate directory", []string{"build"}},
		{"names with spaces and brackets", []string{"sp ace/[br]"}},
		{"names with a star", []string{"st*r/a.bin"}},
		{"names with a leading colon", []string{":lead"}},
		{"non-ASCII names", []string{"ñé/ü.bin"}},
		{"the root candidate", []string{""}},
		{"several candidates", []string{"tracked.txt", "build/sub", "ign_only/c.ign", "emptyign", "repoign/q.txt"}},
	}
	for _, ignoreCase := range []bool{false, true} {
		root := collapsedIgnoredRiskFixture(t)
		if ignoreCase {
			gitTest(t, root, "config", "core.ignoreCase", "true")
		}
		commands := selectedCommitRebaseCommands(t, root)
		snapshot, err := commands.ignoredFilesSnapshot()
		selectedRebaseRequireNoError(t, err)
		assert.Equal(t, ignoreCase, snapshot.ignoreCase)
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s ignoreCase=%t", tc.name, ignoreCase), func(t *testing.T) {
				candidates := make(map[string]struct{})
				for _, candidate := range tc.candidates {
					candidates[candidate] = struct{}{}
				}
				got, err := commands.collidingIgnoredPaths(candidates, snapshot)
				selectedRebaseRequireNoError(t, err)
				assert.Equal(t, fullIgnoredRiskOracle(t, root, tc.candidates, ignoreCase), got)
			})
		}
	}
}

func TestCollidingIgnoredPathsCaseFoldsCandidatesOnlyWithIgnoreCase(t *testing.T) {
	root := collapsedIgnoredRiskFixture(t)
	commands := selectedCommitRebaseCommands(t, root)
	snapshot, err := commands.ignoredFilesSnapshot()
	selectedRebaseRequireNoError(t, err)
	candidates := map[string]struct{}{"BUILD/SUB/B.BIN": {}}
	got, err := commands.collidingIgnoredPaths(candidates, snapshot)
	selectedRebaseRequireNoError(t, err)
	assert.Empty(t, got)
	gitTest(t, root, "config", "core.ignoreCase", "true")
	snapshot, err = commands.ignoredFilesSnapshot()
	selectedRebaseRequireNoError(t, err)
	got, err = commands.collidingIgnoredPaths(candidates, snapshot)
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, []string{"build/sub/b.bin"}, got)
}

// recordingCommandBuilder records the argument vectors of the Git commands that a
// check runs, so a test can see which listings it made.
type recordingCommandBuilder struct {
	rootedTestBuilder
	argvs *[][]string
}

func (builder recordingCommandBuilder) New(args []string) *oscommands.CmdObj {
	*builder.argvs = append(*builder.argvs, slices.Clone(args))
	return builder.rootedTestBuilder.New(args)
}

// ignoredFolderListingRan reports whether a recorded command listed inside a folder
// with a literal pathspec, which is how the collapsed search reads an ignored folder.
func ignoredFolderListingRan(argvs [][]string) bool {
	for _, argv := range argvs {
		if slices.Contains(argv, "--literal-pathspecs") {
			return true
		}
	}
	return false
}

func TestRebaseCheckWithoutCollisionNeverListsInsideIgnoredFolder(t *testing.T) {
	root := collapsedIgnoredRiskFixture(t)
	base := gitTest(t, root, "branch", "--show-current")
	gitTest(t, root, "checkout", "-qb", "topic")
	writeTestFile(t, filepath.Join(root, "topic.txt"), []byte("topic\n"), 0o644)
	gitTest(t, root, "add", "topic.txt")
	gitTest(t, root, "commit", "-qm", "topic")
	var argvs [][]string
	commands := NewRebaseCommands(NewGitCommon(common.NewDummyCommon(), nil, recordingCommandBuilder{
		rootedTestBuilder: rootedTestBuilder{inner: oscommands.NewDummyOSCommand().Cmd, root: root}, argvs: &argvs,
	}, oscommands.NewDummyOSCommand(), MockRepoPaths(root), nil), nil, nil)
	plan, err := commands.PrepareSelectedCommitRebase(gitTest(t, root, "rev-parse", base), false)
	selectedRebaseRequireNoError(t, err)
	assert.Empty(t, plan.IgnoredFiles())
	assert.NotEmpty(t, argvs)
	assert.False(t, ignoredFolderListingRan(argvs), "argv: %v", argvs)

	// A target that tracks a path inside an ignored folder collides, and the
	// collapsed search then lists inside that folder.
	gitTest(t, root, "checkout", "-q", "-b", "side", base)
	selectedRebaseRequireNoError(t, os.Remove(filepath.Join(root, "build", "sub", "b.bin")))
	writeTestFile(t, filepath.Join(root, "build", "sub", "b.bin"), []byte("tracked\n"), 0o644)
	gitTest(t, root, "add", "-f", "build/sub/b.bin")
	gitTest(t, root, "commit", "-qm", "track ignored path")
	target := gitTest(t, root, "rev-parse", "HEAD")
	gitTest(t, root, "checkout", "-q", "topic")
	writeTestFile(t, filepath.Join(root, "build", "sub", "b.bin"), []byte("precious\n"), 0o600)
	argvs = nil
	plan, err = commands.PrepareSelectedCommitRebase(target, false)
	selectedRebaseRequireNoError(t, err)
	assert.Equal(t, []string{"build/sub/b.bin"}, plan.IgnoredFiles())
	assert.True(t, ignoredFolderListingRan(argvs), "argv: %v", argvs)
}

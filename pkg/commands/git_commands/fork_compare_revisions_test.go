package git_commands

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// compareRevisionsRepo has master at b, two commits after a; feature at c, which
// branches from a and so has diverged from master; an annotated tag v1 at b; and
// the remote-tracking branch origin/main at b.
func compareRevisionsRepo(t *testing.T) (root, a, b, c string) {
	t.Helper()
	root = initHistoricalRepo(t)
	gitTest(t, root, "symbolic-ref", "HEAD", "refs/heads/master")
	writeTestFile(t, filepath.Join(root, "tracked"), []byte("one"), 0o644)
	gitTest(t, root, "add", "tracked")
	gitTest(t, root, "commit", "-qm", "one")
	a = gitTest(t, root, "rev-parse", "HEAD")
	gitTest(t, root, "branch", "feature")
	writeTestFile(t, filepath.Join(root, "tracked"), []byte("two"), 0o644)
	gitTest(t, root, "commit", "-qam", "two")
	b = gitTest(t, root, "rev-parse", "HEAD")
	gitTest(t, root, "tag", "-a", "v1", "-m", "v1")
	gitTest(t, root, "update-ref", "refs/remotes/origin/main", b)
	gitTest(t, root, "checkout", "-q", "feature")
	writeTestFile(t, filepath.Join(root, "tracked"), []byte("three"), 0o644)
	gitTest(t, root, "commit", "-qam", "three")
	c = gitTest(t, root, "rev-parse", "HEAD")
	gitTest(t, root, "checkout", "-q", "master")
	return root, a, b, c
}

func TestResolveComparisonInputByKind(t *testing.T) {
	root, a, b, c := compareRevisionsRepo(t)
	commands := realHistoricalDiffCommands(t, root)

	resolved, err := commands.ResolveComparisonInput(" " + b + "\n")
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, b, resolved.OID)
	assert.Empty(t, resolved.Ref, "a full object ID names no ref")

	resolved, err = commands.ResolveComparisonInput("feature")
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, c, resolved.OID)
	assert.Equal(t, "refs/heads/feature", resolved.Ref)

	resolved, err = commands.ResolveComparisonInput("origin/main")
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, b, resolved.OID)
	assert.Equal(t, "refs/remotes/origin/main", resolved.Ref)

	resolved, err = commands.ResolveComparisonInput("v1")
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, b, resolved.OID, "an annotated tag is peeled to its commit")
	assert.Equal(t, "refs/tags/v1", resolved.Ref)

	resolved, err = commands.ResolveComparisonInput(a[:8])
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, a, resolved.OID)
	assert.Empty(t, resolved.Ref)

	resolved, err = commands.ResolveComparisonInput("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, b, resolved.OID)
	assert.Equal(t, a, resolved.FirstParent, "the parent of the resolved commit is read")
	assert.Empty(t, resolved.Ref, "another revision names no ref")
}

func TestResolveComparisonInputPrecedence(t *testing.T) {
	root, a, b, c := compareRevisionsRepo(t)
	commands := realHistoricalDiffCommands(t, root)

	// A branch hides a tag of the same name, whatever the tag names.
	gitTest(t, root, "tag", "feature", b)
	resolved, err := commands.ResolveComparisonInput("feature")
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, c, resolved.OID)
	assert.Equal(t, "refs/heads/feature", resolved.Ref)

	// A branch named like an abbreviated hash is the branch, not the object.
	gitTest(t, root, "update-ref", "refs/heads/"+a[:8], c)
	resolved, err = commands.ResolveComparisonInput(a[:8])
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, c, resolved.OID)
	assert.Equal(t, "refs/heads/"+a[:8], resolved.Ref)

	// A full object ID is never taken for a branch of the same spelling.
	gitTest(t, root, "update-ref", "refs/heads/"+a, c)
	resolved, err = commands.ResolveComparisonInput(a)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, a, resolved.OID)
	assert.Empty(t, resolved.Ref)
}

func TestResolveComparisonInputUnknownAndEmpty(t *testing.T) {
	root, _, _, _ := compareRevisionsRepo(t)
	commands := realHistoricalDiffCommands(t, root)

	for _, input := range []string{"nosuch", "feature nosuch", "HEAD:tracked", "--help"} {
		_, err := commands.ResolveComparisonInput(input)
		assert.Error(t, err, input)
	}
	_, err := commands.ResolveComparisonInput("nosuch")
	assert.EqualError(t, err, "No commit, branch or tag is named nosuch.")
	_, err = commands.ResolveComparisonInput("  ")
	assert.EqualError(t, err, "Type a commit, branch or tag.")
}

func TestResolveComparisonRefOfHeadIsNamedByItsHash(t *testing.T) {
	root, _, _, _ := compareRevisionsRepo(t)
	commit, err := realHistoricalDiffCommands(t, root).ResolveComparisonRef("HEAD")
	assert.NoError(t, err)
	assert.True(t, IsFullObjectID(commit.OID))
	assert.Empty(t, commit.Ref)
}

func TestResolveComparisonInputAmbiguousAbbreviation(t *testing.T) {
	root := initHistoricalRepo(t)
	// Four hexadecimal characters are shared by some pair of these blobs, so git
	// reports the prefix as ambiguous.
	dir := t.TempDir()
	var paths []string
	for i := range 3000 {
		path := filepath.Join(dir, fmt.Sprint(i))
		writeTestFile(t, path, []byte(fmt.Sprintf("blob %d\n", i)), 0o644)
		paths = append(paths, path)
	}
	hashes := gitTestWithStdin(t, root, strings.Join(paths, "\n")+"\n", "hash-object", "-w", "--stdin-paths")
	seen := map[string]string{}
	var prefix string
	for _, oid := range strings.Fields(hashes) {
		if other, ok := seen[oid[:4]]; ok && other != oid {
			prefix = oid[:4]
			break
		}
		seen[oid[:4]] = oid
	}
	if prefix == "" {
		t.Fatal("no two objects share a four-character prefix")
	}

	_, err := realHistoricalDiffCommands(t, root).ResolveComparisonInput(prefix)
	if err == nil {
		t.Fatal("expected an error")
	}
	assert.Contains(t, err.Error(), "ambiguous")
}

func TestResolveComparisonRefPeelsTag(t *testing.T) {
	root, _, b, _ := compareRevisionsRepo(t)
	resolved, err := realHistoricalDiffCommands(t, root).ResolveComparisonRef("refs/tags/v1")
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, b, resolved.OID)
	assert.Equal(t, "refs/tags/v1", resolved.Ref)
	assert.Equal(t, "v1", RefShortName(resolved.Ref))
}

func TestRefShortName(t *testing.T) {
	assert.Equal(t, "main", RefShortName("refs/heads/main"))
	assert.Equal(t, "origin/main", RefShortName("refs/remotes/origin/main"))
	assert.Equal(t, "v1", RefShortName("refs/tags/v1"))
	assert.Equal(t, "abc", RefShortName("abc"))
}

func TestReadHead(t *testing.T) {
	root, _, b, _ := compareRevisionsRepo(t)
	commands := realHistoricalDiffCommands(t, root)

	head, err := commands.ReadHead()
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, HeadState{Ref: "refs/heads/master", OID: b}, head)

	gitTest(t, root, "checkout", "-q", "--detach")
	head, err = commands.ReadHead()
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, HeadState{OID: b}, head, "a detached HEAD has no branch")

	empty := initHistoricalRepo(t)
	head, err = realHistoricalDiffCommands(t, empty).ReadHead()
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, HeadState{Ref: "refs/heads/master"}, head, "an unborn branch has no commit yet")
	assert.Empty(t, head.OID)
}

func TestCommitIsAncestorAndMergeBase(t *testing.T) {
	root, a, b, c := compareRevisionsRepo(t)
	commands := realHistoricalDiffCommands(t, root)

	ancestor, err := commands.CommitIsAncestor(a, b)
	if err != nil {
		t.Fatal(err)
	}
	assert.True(t, ancestor)
	ancestor, err = commands.CommitIsAncestor(b, a)
	if err != nil {
		t.Fatal(err)
	}
	assert.False(t, ancestor)
	ancestor, err = commands.CommitIsAncestor(b, b)
	if err != nil {
		t.Fatal(err)
	}
	assert.True(t, ancestor, "a commit contains itself")
	ancestor, err = commands.CommitIsAncestor(b, c)
	if err != nil {
		t.Fatal(err)
	}
	assert.False(t, ancestor, "diverged commits contain neither")

	base, err := commands.MergeBase(b, c)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, a, base)

	gitTest(t, root, "checkout", "-q", "--orphan", "unrelated")
	writeTestFile(t, filepath.Join(root, "other"), []byte("x"), 0o644)
	gitTest(t, root, "add", "other")
	gitTest(t, root, "commit", "-qm", "unrelated")
	unrelated := gitTest(t, root, "rev-parse", "HEAD")
	base, err = commands.MergeBase(b, unrelated)
	if err != nil {
		t.Fatal(err)
	}
	assert.Empty(t, base, "commits without common history have no base")
	_, err = commands.MergeBase(b, strings.Repeat("0", 40))
	assert.Error(t, err, "a missing commit is a failure, not an absent base")
}

func gitTestWithStdin(t *testing.T, root, stdin string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	cmd.Stdin = strings.NewReader(stdin)
	output, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(output))
}

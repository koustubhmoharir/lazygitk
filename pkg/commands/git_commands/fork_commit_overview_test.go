package git_commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func commitOverviewRepo(t *testing.T) (string, *CommitCommands) {
	t.Helper()
	root := initHistoricalRepo(t)
	osCommand := oscommands.NewDummyOSCommand()
	gitCommon := NewGitCommon(common.NewDummyCommon(), nil, osCommand.Cmd, osCommand, MockRepoPaths(root), nil, nil)
	return root, NewCommitCommands(gitCommon)
}

func commitOverviewWrite(t *testing.T, root string, name string, content string) {
	t.Helper()
	assert.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755))
	writeTestFile(t, filepath.Join(root, name), []byte(content), 0o644)
}

func commitOverviewCommit(t *testing.T, root string, message string) string {
	t.Helper()
	gitTest(t, root, "add", "-A")
	gitTest(t, root, "commit", "-q", "--allow-empty", "-m", message)
	return gitTest(t, root, "rev-parse", "HEAD")
}

// changeSummary is what a case asserts about a file: its letter, paths, counts and whether binary.
type changeSummary struct {
	status, oldPath, path string
	added, deleted        int
	binary                bool
}

func summarise(files []ChangedFile) []changeSummary {
	result := make([]changeSummary, 0, len(files))
	for _, f := range files {
		result = append(result, changeSummary{f.Status, f.OldPath, f.Path, f.Added, f.Deleted, f.Binary})
	}
	return result
}

func TestCommitOverviewHeader(t *testing.T) {
	root, commands := commitOverviewRepo(t)
	commitOverviewWrite(t, root, "a", "a\n")
	first := commitOverviewCommit(t, root, "first")
	gitTest(t, root, "checkout", "-q", "-b", "side")
	commitOverviewWrite(t, root, "b", "b\n")
	side := commitOverviewCommit(t, root, "side")
	gitTest(t, root, "checkout", "-q", "-")
	commitOverviewWrite(t, root, "c", "c\n")
	main := commitOverviewCommit(t, root, "main")
	gitTest(t, root, "merge", "-q", "--no-ff", "-m", "merge the side\n\nbody line one\n\nbody line two", "side")
	gitTest(t, root, "notes", "add", "-m", "a note\nof two lines")
	gitTest(t, root, "tag", "v1")
	gitTest(t, root, "config", "log.showSignature", "true")
	gitTest(t, root, "config", "log.decorate", "full")

	header, err := commands.CommitHeader("HEAD")
	assert.NoError(t, err)
	assert.Equal(t, []string{main, side}, header.Parents)
	assert.Equal(t, "Test", header.AuthorName)
	assert.Contains(t, header.AuthorEmail, "@")
	assert.Equal(t, "Test", header.CommitterName)
	assert.Equal(t, "test@example.invalid", header.CommitterEmail)
	assert.Positive(t, header.AuthorTime.Unix())
	assert.Len(t, header.Hash, 40)
	assert.Contains(t, header.Refs, "tag: v1")
	assert.NotContains(t, header.Refs, "refs/")
	assert.Equal(t, "merge the side", header.Subject)
	assert.Equal(t, "body line one\n\nbody line two", header.Body)
	assert.Equal(t, "a note\nof two lines", header.Notes)

	rootHeader, err := commands.CommitHeader(first)
	assert.NoError(t, err)
	assert.Empty(t, rootHeader.Parents)
	assert.Empty(t, rootHeader.Body)
	assert.Empty(t, rootHeader.Notes)

	_, err = commands.CommitHeader("nosuchrev")
	assert.Error(t, err)
}

// commitOverviewCommitDated makes an empty commit by a different author and committer, with the
// dates given in git's formats.
func commitOverviewCommitDated(t *testing.T, root string, authorDate string, committerDate string) {
	t.Helper()
	cmd := exec.Command("git", "-C", root, "commit", "-q", "--allow-empty", "-m", "dated")
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Ann", "GIT_AUTHOR_EMAIL=ann@example.com", "GIT_AUTHOR_DATE="+authorDate,
		"GIT_COMMITTER_NAME=Carl", "GIT_COMMITTER_EMAIL=carl@example.com", "GIT_COMMITTER_DATE="+committerDate)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, output)
	}
}

// Dates keep the zone that the commit records, whatever the log's date configuration says.
func TestCommitOverviewHeaderDates(t *testing.T) {
	root, commands := commitOverviewRepo(t)
	gitTest(t, root, "config", "log.date", "relative")
	commitOverviewWrite(t, root, "a", "a\n")
	gitTest(t, root, "add", "-A")
	commitOverviewCommitDated(t, root, "2026-03-07T12:00:00+05:30", "2026-03-08T02:30:00-03:30")

	header, err := commands.CommitHeader("HEAD")
	assert.NoError(t, err)
	authorWant := time.Date(2026, time.March, 7, 12, 0, 0, 0, time.FixedZone("", 5*3600+30*60))
	committerWant := time.Date(2026, time.March, 8, 2, 30, 0, 0, time.FixedZone("", -3*3600-30*60))
	assert.Equal(t, authorWant.Unix(), header.AuthorTime.Unix())
	assert.Equal(t, committerWant.Unix(), header.CommitterTime.Unix())
	_, offset := header.AuthorTime.Zone()
	assert.Equal(t, 5*3600+30*60, offset)
	_, offset = header.CommitterTime.Zone()
	assert.Equal(t, -(3*3600 + 30*60), offset)
	assert.Equal(t, "Ann", header.AuthorName)
	assert.Equal(t, "ann@example.com", header.AuthorEmail)
	assert.Equal(t, "Carl", header.CommitterName)
	assert.Equal(t, "carl@example.com", header.CommitterEmail)

	// Git's raw dates are the seconds and an offset with its sign; anything else is an error.
	_, err = parseGitDate("1700000000")
	assert.Error(t, err)
	_, err = parseGitDate("1700000000 0530")
	assert.Error(t, err)
	_, err = parseGitDate("soon +0530")
	assert.Error(t, err)
}

func TestCommitOverviewChangedFiles(t *testing.T) {
	long := strings.Repeat("line\n", 20)
	oddName := "dir with space/né\nw line"
	scenarios := []struct {
		name string
		// setup commits and returns the two revisions compared.
		setup            func(t *testing.T, root string) (string, string)
		paths            []string
		ignoreWhitespace bool
		want             []changeSummary
	}{
		{
			name: "a root commit compares with the empty tree",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "a", "1\n2\n")
				return models.EmptyTreeCommitHash, commitOverviewCommit(t, root, "one")
			},
			want: []changeSummary{{"A", "a", "a", 2, 0, false}},
		},
		{
			name: "a merge compares with its first parent",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "a", "a\n")
				commitOverviewCommit(t, root, "first")
				gitTest(t, root, "checkout", "-q", "-b", "side")
				commitOverviewWrite(t, root, "from-side", "b\n")
				commitOverviewCommit(t, root, "side")
				gitTest(t, root, "checkout", "-q", "-")
				commitOverviewWrite(t, root, "on-main", "c\n")
				commitOverviewCommit(t, root, "main")
				gitTest(t, root, "merge", "-q", "--no-ff", "-m", "merge", "side")
				return "HEAD^", "HEAD"
			},
			want: []changeSummary{{"A", "from-side", "from-side", 1, 0, false}},
		},
		{
			name: "a rename, a deletion and a binary file",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "old", long)
				commitOverviewWrite(t, root, "gone", "x\n")
				commitOverviewCommit(t, root, "one")
				gitTest(t, root, "mv", "old", "new")
				gitTest(t, root, "rm", "-q", "gone")
				commitOverviewWrite(t, root, "new", long+"more\n")
				commitOverviewWrite(t, root, "bin", "a\x00b")
				commitOverviewCommit(t, root, "two")
				return "HEAD^", "HEAD"
			},
			want: []changeSummary{
				{"A", "bin", "bin", 0, 0, true},
				{"D", "gone", "gone", 0, 1, false},
				{"R", "old", "new", 1, 0, false},
			},
		},
		{
			name: "a mode change alone",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "a", "a\n")
				commitOverviewCommit(t, root, "one")
				assert.NoError(t, os.Chmod(filepath.Join(root, "a"), 0o755))
				commitOverviewCommit(t, root, "two")
				return "HEAD^", "HEAD"
			},
			want: []changeSummary{{"M", "a", "a", 0, 0, false}},
		},
		{
			name: "names with spaces, non-ASCII characters and newlines",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, oddName, long)
				commitOverviewWrite(t, root, "a\tb", "x\n")
				commitOverviewCommit(t, root, "one")
				commitOverviewWrite(t, root, "a\tb", "y\n")
				gitTest(t, root, "mv", oddName, oddName+" moved")
				commitOverviewCommit(t, root, "two")
				return "HEAD^", "HEAD"
			},
			want: []changeSummary{
				{"M", "a\tb", "a\tb", 1, 1, false},
				{"R", oddName, oddName + " moved", 0, 0, false},
			},
		},
		{
			name: "the filter paths limit the files",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "in/a", "a\n")
				commitOverviewWrite(t, root, "out", "a\n")
				return models.EmptyTreeCommitHash, commitOverviewCommit(t, root, "one")
			},
			paths: []string{"in"},
			want:  []changeSummary{{"A", "in/a", "in/a", 1, 0, false}},
		},
		{
			name: "ignoring whitespace leaves the patch headers git writes out of the files",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "moved", long)
				commitOverviewWrite(t, root, "mode", "a\n")
				commitOverviewWrite(t, root, "space", "a  b\n")
				commitOverviewCommit(t, root, "one")
				gitTest(t, root, "mv", "moved", "renamed")
				assert.NoError(t, os.Chmod(filepath.Join(root, "mode"), 0o755))
				commitOverviewWrite(t, root, "space", "a b\n")
				commitOverviewCommit(t, root, "two")
				return "HEAD^", "HEAD"
			},
			ignoreWhitespace: true,
			want: []changeSummary{
				{"M", "mode", "mode", 0, 0, false},
				{"R", "moved", "renamed", 0, 0, false},
			},
		},
		{
			name: "nothing but whitespace",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "space", "a  b\n")
				commitOverviewCommit(t, root, "one")
				commitOverviewWrite(t, root, "space", "a b\n")
				commitOverviewCommit(t, root, "two")
				return "HEAD^", "HEAD"
			},
			ignoreWhitespace: true,
			want:             []changeSummary{},
		},
		{
			name: "an empty commit",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewCommit(t, root, "one")
				commitOverviewCommit(t, root, "two")
				return "HEAD^", "HEAD"
			},
			want: []changeSummary{},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			root, commands := commitOverviewRepo(t)
			commands.UserConfig().Git.IgnoreWhitespaceInDiffView = s.ignoreWhitespace
			from, to := s.setup(t, root)
			files, err := commands.ChangedFilesBetween(from, to, s.paths)
			assert.NoError(t, err)
			assert.Equal(t, s.want, summarise(files))
		})
	}
}

func TestCommitOverviewSubmodule(t *testing.T) {
	sub := initHistoricalRepo(t)
	commitOverviewWrite(t, sub, "s", "one\n")
	old := commitOverviewCommit(t, sub, "one")
	commitOverviewWrite(t, sub, "s", "two\n")
	updated := commitOverviewCommit(t, sub, "two")

	root, commands := commitOverviewRepo(t)
	gitTest(t, root, "update-index", "--add", "--cacheinfo", "160000,"+old+",sub")
	gitTest(t, root, "commit", "-qm", "add")
	gitTest(t, root, "update-index", "--cacheinfo", "160000,"+updated+",sub")
	gitTest(t, root, "commit", "-qm", "move")

	files, err := commands.ChangedFilesBetween("HEAD^", "HEAD", nil)
	assert.NoError(t, err)
	if !assert.Len(t, files, 1) {
		return
	}
	assert.Equal(t, GitModeSubmodule, files[0].NewMode)
	assert.Equal(t, old, files[0].OldObject)
	assert.Equal(t, updated, files[0].NewObject)
}

func TestCommitOverviewFileAttributes(t *testing.T) {
	root, commands := commitOverviewRepo(t)
	commitOverviewWrite(t, root, ".gitattributes",
		"*.gen linguist-generated\n*.yes linguist-generated=true\n*.no linguist-generated=false\n*.unset -linguist-generated\n*.bin filter=lfs\n*.nofilter -filter\n")

	filtered, generated, err := commands.FileAttributes([]string{"a.gen", "dir with space/b.yes", "c.no", "d.unset", "e", "f\ng.gen", "h.bin", "i.nofilter"})
	assert.NoError(t, err)
	assert.Equal(t, map[string]bool{"a.gen": true, "dir with space/b.yes": true, "f\ng.gen": true}, generated)
	assert.Equal(t, map[string]bool{"h.bin": true}, filtered)

	filtered, generated, err = commands.FileAttributes(nil)
	assert.NoError(t, err)
	assert.Empty(t, filtered)
	assert.Empty(t, generated)
}

// Contents are cut by their sizes, so they may hold what the output is made of.
func TestCommitOverviewObjects(t *testing.T) {
	root, commands := commitOverviewRepo(t)
	contents := []string{"", "a\r\nb", "no newline", "nul\x00 and \x1b\n\n", "0000000000000000000000000000000000000000 blob 3\nxyz\n"}
	objects := make([]string, 0, len(contents))
	for i, content := range contents {
		name := string(rune('a' + i))
		commitOverviewWrite(t, root, name, content)
		objects = append(objects, gitTest(t, root, "hash-object", "-w", "--no-filters", name))
	}

	sizes, err := commands.ObjectSizes(objects)
	assert.NoError(t, err)
	got, err := commands.ObjectContents(objects)
	assert.NoError(t, err)
	for i, content := range contents {
		assert.Equal(t, int64(len(content)), sizes[objects[i]])
		assert.Equal(t, content, got[objects[i]])
	}

	missing := strings.Repeat("1", 40)
	sizes, err = commands.ObjectSizes([]string{missing, objects[1]})
	assert.NoError(t, err)
	assert.Equal(t, map[string]int64{objects[1]: 4}, sizes)
	_, err = commands.ObjectContents([]string{missing})
	assert.ErrorContains(t, err, "is missing")
}

func TestCommitOverviewFoldReason(t *testing.T) {
	scenarios := []struct {
		file      ChangedFile
		generated bool
		want      FoldReason
	}{
		{ChangedFile{Path: "a", Added: 600, Deleted: 400}, false, NotFolded},
		{ChangedFile{Path: "a", Added: 600, Deleted: 401}, false, FoldedAsLarge},
		{ChangedFile{Path: "web/yarn.lock", Added: 1}, false, FoldedAsLockFile},
		{ChangedFile{Path: "my-yarn.lock", Added: 1}, false, NotFolded},
		{ChangedFile{Path: "api.pb.go", Added: 1}, true, FoldedAsGenerated},
	}
	for _, s := range scenarios {
		assert.Equal(t, s.want, FoldReasonOf(s.file, s.generated), s.file.Path)
	}
}

package filetree

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/stretchr/testify/assert"
)

// runGit runs git in the repository, for setting up the test repositories.
func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// listRepo returns the tracked and ignored entries of a repository, as the All files list reads them.
func listRepo(t *testing.T, dir string) ([]string, []IgnoredEntry) {
	t.Helper()
	nul := func(out string) []string {
		if out == "" {
			return []string{}
		}
		return strings.Split(strings.TrimRight(out, "\x00"), "\x00")
	}
	tracked := nul(runGit(t, dir, "ls-files", "-z"))
	var ignored []IgnoredEntry
	for _, path := range nul(runGit(t, dir, "ls-files", "-z", "-o", "-i", "--exclude-standard", "--directory")) {
		trimmed, isDir := TrimIgnoredDirSlash(path)
		ignored = append(ignored, NewIgnoredEntry(dir, trimmed, isDir))
	}
	return tracked, ignored
}

func rowsOf(files []*models.File) map[string]string {
	rows := map[string]string{}
	for _, file := range files {
		rows[file.Path] = file.ShortStatus
	}
	return rows
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBuildAllFilesWithRealRepository(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeFile(t, filepath.Join(dir, ".gitignore"), "build/\nvendor/\n*.log\n!keep.log\n")
	writeFile(t, filepath.Join(dir, "tracked.txt"), "a")
	writeFile(t, filepath.Join(dir, "name with spaces.txt"), "b")
	writeFile(t, filepath.Join(dir, "ünïcode.txt"), "c")
	writeFile(t, filepath.Join(dir, "star*name.txt"), "d")
	writeFile(t, filepath.Join(dir, "build", "out.o"), "e")
	writeFile(t, filepath.Join(dir, "build", "sub", "deep.o"), "f")
	writeFile(t, filepath.Join(dir, "debug.log"), "g")
	writeFile(t, filepath.Join(dir, "keep.log"), "h")
	writeFile(t, filepath.Join(dir, "dist", "forced.txt"), "i")
	writeFile(t, filepath.Join(dir, "dist", "ignored.log"), "j")
	runGit(t, dir, "add", "-f", "dist/forced.txt")
	runGit(t, dir, "add", ".gitignore", "tracked.txt", "name with spaces.txt", "ünïcode.txt", "star*name.txt", "keep.log")
	runGit(t, dir, "commit", "-q", "-m", "init")
	writeFile(t, filepath.Join(dir, "tracked.txt"), "changed")
	writeFile(t, filepath.Join(dir, "new.txt"), "new")

	// An ignored folder with a nested repository and a linked worktree in it, and a plain folder.
	writeFile(t, filepath.Join(dir, "vendor", "plain", "f.txt"), "y")
	writeFile(t, filepath.Join(dir, "vendor", "nested", "file.txt"), "x")
	runGit(t, filepath.Join(dir, "vendor", "nested"), "init", "-q")
	runGit(t, dir, "worktree", "add", "-q", "--detach", filepath.Join(dir, "vendor", "wt"))

	tracked, ignored := listRepo(t, dir)
	changed := []*models.File{{Path: "tracked.txt", ShortStatus: " M"}, {Path: "new.txt", ShortStatus: "??"}}
	for _, file := range changed {
		SetStatusFieldsForTest(file)
	}

	files := BuildAllFiles(AllFilesListing{Tracked: tracked, Ignored: ignored, Changed: changed})
	rows := rowsOf(files)

	assert.Equal(t, " M", rows["tracked.txt"])
	assert.Equal(t, "??", rows["new.txt"])
	assert.Equal(t, "  ", rows["name with spaces.txt"])
	assert.Equal(t, "  ", rows["ünïcode.txt"])
	assert.Equal(t, "  ", rows["star*name.txt"])
	assert.Equal(t, "  ", rows["keep.log"])
	assert.Equal(t, "  ", rows["dist/forced.txt"], "a tracked file in an ignored folder is tracked")
	assert.Equal(t, IgnoredStatus, rows["build"], "an ignored folder is one row")
	assert.NotContains(t, rows, "build/out.o")
	assert.Equal(t, IgnoredStatus, rows["debug.log"])
	assert.Equal(t, IgnoredStatus, rows["dist/ignored.log"])
	assert.Equal(t, IgnoredStatus, rows["vendor"], "an ignored folder is one closed row")
	assert.NotContains(t, rows, "vendor/plain")
	assert.Equal(t, models.PlainDirectory, fileByPath(files, "vendor").DirectoryKind)
	assert.Equal(t, models.PlainDirectory, fileByPath(files, "build").DirectoryKind)
	assert.False(t, fileByPath(files, "debug.log").Tracked)
	assert.False(t, fileByPath(files, "build").HasStagedChanges)

	// Opening the folder reads one level: its plain folder is closed, and its repositories are one row each.
	entries, err := ReadIgnoredFolder(dir, "vendor")
	assert.NoError(t, err)
	assert.Equal(t, []IgnoredEntry{
		{Path: "vendor/nested", IsDir: true, Expandable: false},
		{Path: "vendor/plain", IsDir: true, Expandable: true},
		{Path: "vendor/wt", IsDir: true, Expandable: false},
	}, entries)
	opened := rowsOf(BuildAllFiles(AllFilesListing{Tracked: tracked, Ignored: ignored, Changed: changed, Opened: map[string][]IgnoredEntry{"vendor": entries}}))
	assert.NotContains(t, opened, "vendor")
	assert.Equal(t, IgnoredStatus, opened["vendor/nested"])
	assert.Equal(t, IgnoredStatus, opened["vendor/plain"])
	assert.Equal(t, IgnoredStatus, opened["vendor/wt"])
	assert.Equal(t, models.NestedRepository, fileByPath(BuildAllFiles(AllFilesListing{Opened: map[string][]IgnoredEntry{"vendor": entries}, Ignored: ignored}), "vendor/nested").DirectoryKind)
}

func fileByPath(files []*models.File, path string) *models.File {
	for _, file := range files {
		if file.Path == path {
			return file
		}
	}
	return nil
}

// SetStatusFieldsForTest derives the status fields of a file from its short status, as the status does.
func SetStatusFieldsForTest(file *models.File) {
	models.SetStatusFields(file, file.ShortStatus)
}

func TestBuildAllFilesKeepsTrackedDeletedFilesWithTheirCode(t *testing.T) {
	files := BuildAllFiles(AllFilesListing{
		Tracked: []string{"gone.txt", "kept.txt"},
		Changed: []*models.File{{Path: "gone.txt", ShortStatus: " D"}},
	})
	rows := rowsOf(files)
	assert.Equal(t, " D", rows["gone.txt"])
	assert.Equal(t, "  ", rows["kept.txt"])
}

func TestBuildAllFilesOpenFolderShowsItsEntries(t *testing.T) {
	listing := AllFilesListing{
		Ignored: []IgnoredEntry{{Path: "build", IsDir: true, Expandable: true}, {Path: "debug.log"}},
		Opened: map[string][]IgnoredEntry{
			"build": {
				{Path: "build/out.o"},
				{Path: "build/sub", IsDir: true, Expandable: true},
				{Path: "build/.repo", IsDir: true, Expandable: false},
			},
		},
	}
	rows := rowsOf(BuildAllFiles(listing))
	assert.NotContains(t, rows, "build")
	assert.Equal(t, IgnoredStatus, rows["build/out.o"])
	assert.Equal(t, IgnoredStatus, rows["build/sub"])
	assert.Equal(t, IgnoredStatus, rows["build/.repo"])
	assert.Equal(t, IgnoredStatus, rows["debug.log"])
	assert.Equal(t, models.PlainDirectory, fileByPath(BuildAllFiles(listing), "build/sub").DirectoryKind)
	assert.Equal(t, models.NestedRepository, fileByPath(BuildAllFiles(listing), "build/.repo").DirectoryKind)

	// An open folder that is empty is shown as a closed row.
	listing.Opened = map[string][]IgnoredEntry{"build": {}}
	assert.Equal(t, IgnoredStatus, rowsOf(BuildAllFiles(listing))["build"])
}

func TestReadIgnoredFolder(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "build", "a.o"), "a")
	writeFile(t, filepath.Join(dir, "build", "sub", "b.o"), "b")
	writeFile(t, filepath.Join(dir, "build", "nested", ".git", "HEAD"), "ref")
	writeFile(t, filepath.Join(dir, "target", "x"), "x")
	assert.NoError(t, os.Symlink(filepath.Join(dir, "target"), filepath.Join(dir, "build", "link")))

	entries, err := ReadIgnoredFolder(dir, "build")
	assert.NoError(t, err)
	assert.Equal(t, []IgnoredEntry{
		{Path: "build/a.o"},
		{Path: "build/link"},
		{Path: "build/nested", IsDir: true, Expandable: false},
		{Path: "build/sub", IsDir: true, Expandable: true},
	}, entries)

	_, err = ReadIgnoredFolder(dir, "missing")
	assert.Error(t, err)
}

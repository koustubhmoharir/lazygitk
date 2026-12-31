package controllers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/stretchr/testify/assert"
)

// scriptedFolderGit answers the listing with what git's records say, and records the paths it is asked about.
type scriptedFolderGit struct {
	changesList []git_commands.ChangedFile
	filters     map[string]bool
	submodules  map[string]string
	asked       [][]string
}

func (g *scriptedFolderGit) changes(_ git_commands.WorkingFileComparison, _ bool, paths []string) ([]git_commands.ChangedFile, error) {
	g.asked = append(g.asked, paths)
	return g.changesList, nil
}

func (g *scriptedFolderGit) revisionChanges(_ git_commands.RevisionComparison, paths []string) ([]git_commands.ChangedFile, error) {
	g.asked = append(g.asked, paths)
	return g.changesList, nil
}

func (g *scriptedFolderGit) submoduleHead(path string) (string, error) {
	if head, ok := g.submodules[path]; ok {
		return head, nil
	}
	return "", os.ErrNotExist
}

func (g *scriptedFolderGit) filtered(_ []string) (map[string]bool, error) {
	return g.filters, nil
}

const (
	testHead  = "1111111111111111111111111111111111111111"
	testNew   = "2222222222222222222222222222222222222222"
	testOther = "3333333333333333333333333333333333333333"
)

// listFolderFixture lists the files of a folder in a temporary worktree, where untracked files are
// written by the caller.
func listFolderFixture(t *testing.T, git *scriptedFolderGit, comparison git_commands.WorkingFileComparison, files []models.File) types.CommitViewFiles {
	t.Helper()
	worktree := t.TempDir()
	reader := &fileSideReader{worktreePath: worktree}
	tr := i18n.EnglishTranslationSet()
	for i := range files {
		if !files[i].Tracked {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(worktree, files[i].Path)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(worktree, files[i].Path), []byte("fresh\nlines\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	result, err := listWorkingFolder(git, reader, tr, files, []string{"src"}, comparison, false, "none")
	if err := err; err != nil {
		t.Fatal(err)
	}
	return result
}

func changedRecord(path string, status string) git_commands.ChangedFile {
	return git_commands.ChangedFile{
		Status: status, Path: path, OldPath: path,
		OldMode: "100644", NewMode: "100644",
		OldObject: testHead, NewObject: testNew,
		Added: 1, Deleted: 1,
	}
}

func TestListWorkingFolderModifiedDeletedAndNoChanges(t *testing.T) {
	git := &scriptedFolderGit{changesList: []git_commands.ChangedFile{
		changedRecord("src/a.txt", "M"),
		{Status: "D", Path: "src/gone.txt", OldPath: "src/gone.txt", OldMode: "100644", NewMode: "000000", OldObject: testOther, NewObject: zeroObject},
	}}
	files := []models.File{
		{Path: "src/a.txt", Tracked: true, HasUnstagedChanges: true},
		{Path: "src/clean.txt", Tracked: true},
		{Path: "src/gone.txt", Tracked: true, HasUnstagedChanges: true},
	}
	result := listFolderFixture(t, git, git_commands.ComparisonCommittedWorking, files)

	if len(result.Changed) != 2 {
		t.Fatalf("got %d entries", len(result.Changed))
	}
	assert.Equal(t, "M", result.Changed[0].Status)
	assert.Equal(t, "src/a.txt", result.Changed[0].Path)
	assert.Equal(t, "D", result.Changed[1].Status)
	// The sides are the file's in HEAD and in the working tree, in the order of the comparison.
	assert.Equal(t, types.FileInHead, result.Sides["src/a.txt"][0].Source)
	assert.Equal(t, types.FileInWorkingTree, result.Sides["src/a.txt"][1].Source)
	assert.Equal(t, "none", result.NoChanges)
	assert.Empty(t, result.Notes)
}

func TestListWorkingFolderNoChangesIsEmpty(t *testing.T) {
	git := &scriptedFolderGit{}
	files := []models.File{{Path: "src/clean.txt", Tracked: true}}
	result := listFolderFixture(t, git, git_commands.ComparisonStagedWorking, files)
	assert.Empty(t, result.Changed)
}

func TestListWorkingFolderUntrackedIsReadAndCounted(t *testing.T) {
	git := &scriptedFolderGit{}
	files := []models.File{{Path: "src/new.txt", Tracked: false}}

	result := listFolderFixture(t, git, git_commands.ComparisonCommittedWorking, files)
	if len(result.Changed) != 1 {
		t.Fatalf("got %d entries", len(result.Changed))
	}
	change := result.Changed[0]
	assert.Equal(t, "?", change.Status)
	assert.Equal(t, 2, change.Added)
	assert.False(t, change.Binary)
	assert.Equal(t, types.FileInWorkingTree, result.Sides["src/new.txt"][1].Source)
}

func TestListWorkingFolderUntrackedNotInCommittedStaged(t *testing.T) {
	git := &scriptedFolderGit{}
	files := []models.File{{Path: "src/new.txt", Tracked: false}}
	result := listFolderFixture(t, git, git_commands.ComparisonCommittedStaged, files)
	assert.Empty(t, result.Changed)
}

func TestListWorkingFolderConflictedIsNotShown(t *testing.T) {
	git := &scriptedFolderGit{changesList: []git_commands.ChangedFile{changedRecord("src/c.txt", "M")}}
	files := []models.File{{Path: "src/c.txt", Tracked: true, HasMergeConflicts: true}}
	result := listFolderFixture(t, git, git_commands.ComparisonCommittedWorking, files)

	if len(result.Changed) != 1 {
		t.Fatalf("got %d entries", len(result.Changed))
	}
	assert.Equal(t, "U", result.Changed[0].Status)
	assert.Equal(t, i18n.EnglishTranslationSet().WorkingFolderConflict, result.Notes["src/c.txt"])
}

func TestListWorkingFolderNestedRepositoryNote(t *testing.T) {
	git := &scriptedFolderGit{}
	files := []models.File{{Path: "src/inner", Tracked: false, DirectoryKind: models.NestedRepository}}

	result := listFolderFixture(t, git, git_commands.ComparisonStagedWorking, files)
	if len(result.Changed) != 1 {
		t.Fatalf("got %d entries", len(result.Changed))
	}
	assert.Equal(t, i18n.EnglishTranslationSet().WorkingFolderNested, result.Notes["src/inner"])

	// Another repository is not in the index, so the commit comparison lists nothing.
	result = listFolderFixture(t, git, git_commands.ComparisonCommittedStaged, files)
	assert.Empty(t, result.Changed)
}

func TestListWorkingFolderRenameAsGitPairsIt(t *testing.T) {
	rename := git_commands.ChangedFile{Status: "R", Path: "src/new.txt", OldPath: "src/old.txt", OldMode: "100644", NewMode: "100644", OldObject: testHead, NewObject: testNew}
	git := &scriptedFolderGit{changesList: []git_commands.ChangedFile{rename}}
	files := []models.File{{Path: "src/new.txt", PreviousPath: "src/old.txt", Tracked: true, HasStagedChanges: true}}

	result := listFolderFixture(t, git, git_commands.ComparisonCommittedWorking, files)
	if len(result.Changed) != 1 {
		t.Fatalf("got %d entries", len(result.Changed))
	}
	assert.Equal(t, "R", result.Changed[0].Status)
	assert.Equal(t, "src/old.txt", result.Changed[0].OldPath)
	// The paired record needs no question of its own.
	assert.Len(t, git.asked, 1)
}

func TestListWorkingFolderRenameMispairedAsksAboutTheFile(t *testing.T) {
	// git pairs src/new.txt as a copy of another file, so the model's rename is asked about alone.
	git := &scriptedFolderGit{changesList: []git_commands.ChangedFile{
		{Status: "C", Path: "src/new.txt", OldPath: "src/other.txt", OldMode: "100644", NewMode: "100644", OldObject: testOther, NewObject: testNew},
	}}
	files := []models.File{{Path: "src/new.txt", PreviousPath: "src/old.txt", Tracked: true, HasStagedChanges: true}}

	result := listFolderFixture(t, git, git_commands.ComparisonCommittedWorking, files)
	if len(result.Changed) != 1 {
		t.Fatalf("got %d entries", len(result.Changed))
	}
	assert.Equal(t, "src/other.txt", result.Changed[0].OldPath)
	assert.Equal(t, []string{"src/new.txt", "src/old.txt"}, git.asked[len(git.asked)-1])
}

func TestListWorkingFolderSubmoduleDirtyNote(t *testing.T) {
	submodule := git_commands.ChangedFile{
		Status: "M", Path: "src/sub", OldPath: "src/sub",
		OldMode: git_commands.GitModeSubmodule, NewMode: git_commands.GitModeSubmodule,
		OldObject: testHead, NewObject: testHead,
	}
	git := &scriptedFolderGit{changesList: []git_commands.ChangedFile{submodule}, submodules: map[string]string{"src/sub": testHead}}
	files := []models.File{{Path: "src/sub", Tracked: true, DirectoryKind: models.NotADirectory, HasUnstagedChanges: true}}

	result := listFolderFixture(t, git, git_commands.ComparisonCommittedWorking, files)
	if len(result.Changed) != 1 {
		t.Fatalf("got %d entries", len(result.Changed))
	}
	assert.Equal(t, i18n.EnglishTranslationSet().WorkingFolderSubmoduleDirty, result.Notes["src/sub"])
}

func TestListWorkingFolderFilteredPathsAreReadWithFilters(t *testing.T) {
	git := &scriptedFolderGit{
		changesList: []git_commands.ChangedFile{changedRecord("src/a.txt", "M")},
		filters:     map[string]bool{"src/a.txt": true},
	}
	files := []models.File{{Path: "src/a.txt", Tracked: true, HasUnstagedChanges: true}}
	result := listFolderFixture(t, git, git_commands.ComparisonCommittedWorking, files)

	filtered, err := result.Reader.HasFilter([]string{"src/a.txt"})
	if err := err; err != nil {
		t.Fatal(err)
	}
	assert.True(t, filtered)
}

func TestCountLinesOfWorkingFile(t *testing.T) {
	const block = 64 * 1024
	for name, tc := range map[string]struct {
		content string
		lines   int
		binary  bool
	}{
		"empty":                      {"", 0, false},
		"last line without a break":  {"a\nb", 2, false},
		"last line with a break":     {"a\nb\n", 2, false},
		"exactly one block":          {strings.Repeat("a", block-1) + "\n", 1, false},
		"one block without a break":  {strings.Repeat("a", block), 1, false},
		"over a block":               {strings.Repeat("ab\n", block) + "c", block + 1, false},
		"binary":                     {"a\n\x00b\n", 0, true},
		"a NUL past where git looks": {strings.Repeat("a", 8000) + "\x00\n", 1, false},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			assert.NoError(t, os.WriteFile(filepath.Join(dir, "file"), []byte(tc.content), 0o644))
			lines, binary, err := (&fileSideReader{worktreePath: dir}).countLines("file")
			assert.NoError(t, err)
			assert.Equal(t, tc.lines, lines)
			assert.Equal(t, tc.binary, binary)
		})
	}
}

// While a merge has conflicts, git lists a conflicted file twice in a comparison with the index.
func TestListComparisonFolderListsAConflictedFileOnce(t *testing.T) {
	conflicted := git_commands.ChangedFile{Status: "U", Path: "src/a.txt", OldPath: "src/a.txt", OldMode: absentMode, NewMode: "100644", OldObject: zeroObject, NewObject: zeroObject}
	git := &scriptedFolderGit{changesList: []git_commands.ChangedFile{conflicted, changedRecord("src/a.txt", "M"), changedRecord("src/b.txt", "M")}}
	r := &context.Comparison{RevisionComparison: git_commands.RevisionComparison{Left: git_commands.ComparisonIndex}}
	tr := i18n.EnglishTranslationSet()

	result, err := listComparisonFolder(git, &fileSideReader{worktreePath: t.TempDir()}, tr, r, []string{"src"})
	assert.NoError(t, err)
	assert.Len(t, result.Changed, 2)
	assert.Equal(t, "U", result.Changed[0].Status)
	assert.Equal(t, map[string]string{"src/a.txt": tr.WorkingFolderConflict}, result.Notes)
	assert.Equal(t, types.FileRevision{Source: types.FileInIndex, Path: "src/b.txt"}, result.Sides["src/b.txt"][0])
	assert.Equal(t, types.FileInWorkingTree, result.Sides["src/b.txt"][1].Source)
}

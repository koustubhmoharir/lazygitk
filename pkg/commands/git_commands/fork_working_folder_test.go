package git_commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func TestChangedFilesOfComparisonLimitsToPathsAndComparison(t *testing.T) {
	root, _ := externalToolRepo(t)
	write := func(path string, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("fold/mod.txt", "one\n")
	write("fold/old.txt", "two\nthree\nfour\n")
	write("other/z.txt", "z\n")
	gitTest(t, root, "add", "-A")
	gitTest(t, root, "commit", "-m", "folder")

	write("fold/mod.txt", "changed\n")
	write("other/z.txt", "changed\n")
	write("fold/new.txt", "untracked\n")
	gitTest(t, root, "mv", "fold/old.txt", "fold/renamed.txt")

	osCommand := oscommands.NewDummyOSCommand()
	gitCommon := NewGitCommon(common.NewDummyCommon(), nil, osCommand.Cmd, osCommand, MockRepoPaths(root), nil, nil)
	commands := NewWorkingTreeCommands(gitCommon, nil, nil)
	changes := func(comparison WorkingFileComparison) map[string]ChangedFile {
		t.Helper()
		files, err := commands.ChangedFilesOfComparison(comparison, false, []string{"fold"})
		if err != nil {
			t.Fatal(err)
		}
		byPath := map[string]ChangedFile{}
		for _, file := range files {
			byPath[file.Path] = file
		}
		return byPath
	}

	committed := changes(ComparisonCommittedWorking)
	assert.Equal(t, "M", committed["fold/mod.txt"].Status)
	assert.Equal(t, "R", committed["fold/renamed.txt"].Status)
	assert.Equal(t, "fold/old.txt", committed["fold/renamed.txt"].OldPath)
	assert.NotContains(t, committed, "other/z.txt", "a path outside the folder is not listed")
	assert.NotContains(t, committed, "fold/new.txt", "an untracked file is in no git diff")

	staged := changes(ComparisonCommittedStaged)
	assert.Equal(t, "R", staged["fold/renamed.txt"].Status)
	assert.NotContains(t, staged, "fold/mod.txt")

	working := changes(ComparisonStagedWorking)
	assert.Equal(t, "M", working["fold/mod.txt"].Status)
	assert.NotContains(t, working, "fold/renamed.txt")
}

func TestChangedFilesOfRevisionsReadsFolderNamesLiterally(t *testing.T) {
	root, _ := externalToolRepo(t)
	write := func(path string, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A folder named with pattern characters, and another that the pattern would match.
	write("a*b[1]/mod.txt", "one\n")
	write("aXb1/other.txt", "one\n")
	gitTest(t, root, "add", "-A")
	gitTest(t, root, "commit", "-m", "folders")

	write("a*b[1]/mod.txt", "changed\n")
	write("aXb1/other.txt", "changed\n")

	osCommand := oscommands.NewDummyOSCommand()
	gitCommon := NewGitCommon(common.NewDummyCommon(), nil, osCommand.Cmd, osCommand, MockRepoPaths(root), nil, nil)
	commands := NewWorkingTreeCommands(gitCommon, nil, nil)

	// The folder is read as it is named: the listing reads its paths literally, as the comparison's diff does.
	files, err := commands.ChangedFilesOfRevisions(RevisionComparison{Left: "HEAD"}, []string{"a*b[1]"})
	if err != nil {
		t.Fatal(err)
	}
	if assert.Len(t, files, 1) {
		assert.Equal(t, "a*b[1]/mod.txt", files[0].Path)
		assert.Equal(t, "M", files[0].Status)
	}

	// The index and the working tree are compared when the left end is the index.
	files, err = commands.ChangedFilesOfRevisions(RevisionComparison{Left: ComparisonIndex}, []string{"aXb1"})
	if err != nil {
		t.Fatal(err)
	}
	if assert.Len(t, files, 1) {
		assert.Equal(t, "aXb1/other.txt", files[0].Path)
	}
}

func TestStashChangedFilesListsUntrackedAsNew(t *testing.T) {
	root, _ := externalToolRepo(t)
	write := func(path string, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("keep.txt", "one\n")
	write("staged.txt", "one\n")
	write("unstaged.txt", "one\n")
	gitTest(t, root, "add", "-A")
	gitTest(t, root, "commit", "-m", "base")

	// A stash with staged, unstaged and untracked changes.
	write("staged.txt", "two\n")
	gitTest(t, root, "add", "staged.txt")
	write("unstaged.txt", "two\n")
	write("untracked.txt", "new\n")
	gitTest(t, root, "stash", "push", "-u", "-m", "all")

	osCommand := oscommands.NewDummyOSCommand()
	gitCommon := NewGitCommon(common.NewDummyCommon(), nil, osCommand.Cmd, osCommand, MockRepoPaths(root), nil, nil)
	commands := NewCommitCommands(gitCommon)

	files, err := commands.StashChangedFiles("stash@{0}")
	if err != nil {
		t.Fatal(err)
	}
	byPath := map[string]ChangedFile{}
	for _, file := range files {
		byPath[file.Path] = file
	}
	assert.Equal(t, "M", byPath["staged.txt"].Status)
	assert.Equal(t, "M", byPath["unstaged.txt"].Status)
	assert.Equal(t, "?", byPath["untracked.txt"].Status, "an untracked file of the stash is listed as new")
	assert.Len(t, files, 3)

	// A stash without untracked files lists only its tracked changes.
	write("unstaged.txt", "three\n")
	gitTest(t, root, "stash", "push", "-m", "tracked")
	files, err = commands.StashChangedFiles("stash@{0}")
	if err != nil {
		t.Fatal(err)
	}
	if assert.Len(t, files, 1) {
		assert.Equal(t, "unstaged.txt", files[0].Path)
		assert.Equal(t, "M", files[0].Status)
	}
}

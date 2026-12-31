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

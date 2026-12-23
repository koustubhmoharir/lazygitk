package git_commands

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/stretchr/testify/assert"
)

type unmergedIndexRunner struct {
	oscommands.ICmdObjRunner
	stdout, stderr string
	err            error
}

func (runner unmergedIndexRunner) RunWithOutputs(_ *oscommands.CmdObj) (string, string, error) {
	return runner.stdout, runner.stderr, runner.err
}

func TestRebaseUnmergedIndexUsesOnlyStdout(t *testing.T) {
	queryErr := errors.New("index unreadable")
	for _, tc := range []struct {
		name, stdout, stderr string
		err                  error
		want                 bool
	}{
		{name: "clean"},
		{name: "warning only", stderr: "Git configuration warning\n"},
		{name: "literal unresolved path", stdout: "line\n\x1b[31mname\x00", want: true},
		{name: "failed query", stderr: "cannot read index", err: queryErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			common := buildGitCommon(commonDeps{})
			common.cmd = oscommands.NewDummyCmdObjBuilder(unmergedIndexRunner{stdout: tc.stdout, stderr: tc.stderr, err: tc.err})
			unmerged, err := NewRebaseCommands(common, nil, nil).HasUnmergedFiles()
			assert.Equal(t, tc.want, unmerged)
			assert.ErrorIs(t, err, tc.err)
		})
	}
}

// rebaseReturnRepo returns a repository where merging topic into the checked-out
// branch conflicts on file.
func rebaseReturnRepo(t *testing.T) string {
	t.Helper()
	root := initHistoricalRepo(t)
	writeTestFile(t, filepath.Join(root, "file"), []byte("base\n"), 0o644)
	gitTest(t, root, "add", "file")
	gitTest(t, root, "commit", "-qm", "base")
	base := gitTest(t, root, "rev-parse", "--abbrev-ref", "HEAD")
	gitTest(t, root, "checkout", "-q", "-b", "topic")
	writeTestFile(t, filepath.Join(root, "file"), []byte("topic\n"), 0o644)
	gitTest(t, root, "commit", "-qam", "topic")
	gitTest(t, root, "checkout", "-q", base)
	writeTestFile(t, filepath.Join(root, "file"), []byte("main\n"), 0o644)
	gitTest(t, root, "commit", "-qam", "main")
	return root
}

func TestReturnToAppOnConflictPromptsOnlyForUnhandledFailures(t *testing.T) {
	t.Run("conflicted merge returns without prompt", func(t *testing.T) {
		root := rebaseReturnRepo(t)
		t.Chdir(root)
		commands := selectedCommitRebaseCommands(t, root)
		cmd := commands.ReturnToAppOnConflict(commands.cmd.New(NewGitCmd("merge").Arg("topic").ToArgv()))
		err := cmd.Run()
		assert.Error(t, err)
		if unmerged, queryErr := commands.HasUnmergedFiles(); queryErr != nil || !unmerged {
			t.Fatalf("merge did not leave unmerged files: unmerged=%v err=%v", unmerged, queryErr)
		}
		assert.False(t, cmd.PromptsToReturn(true, err))
	})

	t.Run("failure on a clean repository prompts", func(t *testing.T) {
		root := rebaseReturnRepo(t)
		t.Chdir(root)
		commands := selectedCommitRebaseCommands(t, root)
		cmd := commands.ReturnToAppOnConflict(commands.cmd.New(NewGitCmd("merge").Arg("no-such-ref").ToArgv()))
		err := cmd.Run()
		assert.Error(t, err)
		assert.True(t, cmd.PromptsToReturn(false, err))
	})
}

package git_commands

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_config"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

// combineTodosRepo makes a repo with a base and four commits, one per file, and pauses an
// interactive rebase of them at the first (edit). The pending todos are two, three and four,
// in that order. It returns the root and the commit IDs, oldest first, including the base.
func combineTodosRepo(t *testing.T, extraConfig ...string) (string, []string) {
	t.Helper()
	root := initHistoricalRepo(t)
	commits := []string{selectedCommitRebaseCommit(t, root, "base", "base\n", "base")}
	for _, name := range []string{"one", "two", "three", "four"} {
		commits = append(commits, selectedCommitRebaseCommit(t, root, name, name+"\n", name+" subject"))
	}
	for _, setting := range extraConfig {
		key, value, _ := strings.Cut(setting, "=")
		gitTest(t, root, "config", key, value)
	}
	cmd := exec.Command("git", "-C", root, "rebase", "-i", commits[0])
	cmd.Env = append(os.Environ(), "GIT_SEQUENCE_EDITOR=sed -i '1s/^pick/edit/'", "GIT_EDITOR=true")
	output, err := cmd.CombinedOutput()
	noErrorOrFail(t, err, "start the rebase: "+string(output))
	assert.FileExists(t, filepath.Join(root, ".git", "rebase-merge", "git-rebase-todo"))
	return root, commits
}

func combineTodosCommands(t *testing.T, root string) *RebaseCommands {
	t.Helper()
	osCommand := oscommands.NewDummyOSCommand()
	cmn := common.NewDummyCommon()
	configCommands := NewConfigCommands(cmn, git_config.NewFakeGitConfig(nil))
	gitCommon := NewGitCommon(cmn, nil, rootedTestBuilder{inner: osCommand.Cmd, root: root}, osCommand, MockRepoPaths(root), configCommands, nil)
	return NewRebaseCommands(gitCommon, nil, nil)
}

// applyCombineTodosForTest makes the combined commit and writes the todo list the way
// ApplyCombineTodos does. It replaces only the editor: in a test the lazygit binary is the test
// binary, so git rebase --edit-todo cannot run it. The integration tests run the real editor.
func applyCombineTodosForTest(t *testing.T, root string, commands *RebaseCommands, plan CombineTodosPlan, message string) string {
	t.Helper()
	newOID, content, err := commands.combineTodoContent(plan, message)
	noErrorOrFail(t, err)
	editor := filepath.Join(t.TempDir(), "todo")
	noErrorOrFail(t, os.WriteFile(editor, content, 0o600))
	cmd := exec.Command("git", "-C", root, "-c", combineTodosMissingCheckSetting, "rebase", "--edit-todo")
	cmd.Env = append(os.Environ(), "GIT_SEQUENCE_EDITOR=cp "+editor)
	output, err := cmd.CombinedOutput()
	noErrorOrFail(t, err, "edit the todo list: "+string(output))
	return newOID
}

func continueCombinedRebase(t *testing.T, root string) {
	t.Helper()
	cmd := exec.Command("git", "-C", root, "rebase", "--continue")
	cmd.Env = append(os.Environ(), "GIT_EDITOR=true")
	output, err := cmd.CombinedOutput()
	noErrorOrFail(t, err, "continue: "+string(output))
}

func TestCombineTodosCombinesThenContinues(t *testing.T) {
	root, commits := combineTodosRepo(t)
	base, one, two, three, four := commits[0], commits[1], commits[2], commits[3], commits[4]
	commands := combineTodosCommands(t, root)

	plan, err := commands.PrepareCombineTodos([]string{four, two})
	noErrorOrFail(t, err)
	assert.Equal(t, two, plan.Oldest())
	assert.Equal(t, []string{two, four}, plan.Hashes())
	assert.Equal(t, "two subject", plan.Summary())
	assert.Equal(t, "two subject\n\n\nfour subject\n", plan.Description())

	newOID := applyCombineTodosForTest(t, root, commands, plan, "combined subject")
	assert.NotEqual(t, two, newOID)

	todoFile := combineReadFile(t, filepath.Join(root, ".git", "rebase-merge", "git-rebase-todo"))
	assert.Contains(t, todoFile, "pick "+newOID+" combined subject\n")
	assert.Contains(t, todoFile, "fixup "+four+"\n")
	assert.Less(t, strings.Index(todoFile, "pick "+newOID), strings.Index(todoFile, "fixup "+four))
	assert.Less(t, strings.Index(todoFile, "fixup "+four), strings.Index(todoFile, "pick "+three))

	continueCombinedRebase(t, root)
	assert.Equal(t, "combined subject", gitTest(t, root, "log", "-1", "--format=%s", "HEAD~1"))
	assert.Equal(t, "three subject", gitTest(t, root, "log", "-1", "--format=%s"))
	assert.Equal(t, base, gitTest(t, root, "rev-parse", "HEAD~3"))
	assert.Equal(t, one, gitTest(t, root, "rev-parse", "HEAD~2"))
	// The combined commit keeps the author and date of the oldest combined commit.
	assert.Equal(t, gitTest(t, root, "log", "-1", "--format=%an <%ae> %ad", "--date=raw", two),
		gitTest(t, root, "log", "-1", "--format=%an <%ae> %ad", "--date=raw", "HEAD~1"))
	// The tree has the changes of two and four, and not three.
	gitTest(t, root, "cat-file", "-e", "HEAD~1:two")
	gitTest(t, root, "cat-file", "-e", "HEAD~1:four")
	assert.Error(t, exec.Command("git", "-C", root, "cat-file", "-e", "HEAD~1:three").Run())
	assert.Equal(t, "three\n", combineReadFile(t, filepath.Join(root, "three")))
}

func TestCombineTodosKeepsMessageWithCommentCharacterAndNoDescription(t *testing.T) {
	root, commits := combineTodosRepo(t)
	commands := combineTodosCommands(t, root)
	plan, err := commands.PrepareCombineTodos([]string{commits[2], commits[3]})
	noErrorOrFail(t, err)
	applyCombineTodosForTest(t, root, commands, plan, "fix # not a comment")
	continueCombinedRebase(t, root)
	assert.Equal(t, "fix # not a comment", gitTest(t, root, "log", "-1", "--format=%B", "HEAD~1"))
}

func TestCombineTodosWithMissingCommitsCheckError(t *testing.T) {
	root, commits := combineTodosRepo(t, "rebase.missingCommitsCheck=error")
	commands := combineTodosCommands(t, root)
	plan, err := commands.PrepareCombineTodos([]string{commits[2], commits[4]})
	noErrorOrFail(t, err)
	applyCombineTodosForTest(t, root, commands, plan, "combined under error check")
	continueCombinedRebase(t, root)
	assert.Equal(t, "combined under error check", gitTest(t, root, "log", "-1", "--format=%s", "HEAD~1"))
}

func TestCombineTodosRefusesCommitsThatAreNotPending(t *testing.T) {
	root, commits := combineTodosRepo(t)
	commands := combineTodosCommands(t, root)
	_, err := commands.PrepareCombineTodos([]string{commits[1], commits[2]})
	var notPending *utils.ErrCombineNotPending
	if !errors.As(err, &notPending) {
		t.Fatalf("want a not-pending refusal, got %v", err)
	}
	assert.Equal(t, []string{commits[1]}, notPending.Hashes)
}

func TestCombineTodosRefusesWhenTheTodoListChangedAfterReview(t *testing.T) {
	root, commits := combineTodosRepo(t)
	commands := combineTodosCommands(t, root)
	plan, err := commands.PrepareCombineTodos([]string{commits[2], commits[3]})
	noErrorOrFail(t, err)
	todoPath := filepath.Join(root, ".git", "rebase-merge", "git-rebase-todo")
	content := combineReadFile(t, todoPath)
	noErrorOrFail(t, os.WriteFile(todoPath, append([]byte("# edited\n"), []byte(content)...), 0o600))
	_, err = commands.ApplyCombineTodos(plan, "never written")
	assert.ErrorIs(t, err, ErrCombineTodosChanged)
	assert.Equal(t, "# edited\n"+content, combineReadFile(t, todoPath))
}

// combineReadFile returns the content of the file at path, exactly as on disk.
func combineReadFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	noErrorOrFail(t, err)
	return string(content)
}

// noErrorOrFail stops the test on an error, with the optional message in front of it.
func noErrorOrFail(t *testing.T, err error, message ...any) {
	t.Helper()
	if err != nil {
		t.Fatalf("%v: %v", fmt.Sprint(message...), err)
	}
}

// A raw author date is "<unix time> <zone>". Git reads a small unix time as a date near 1970
// unless the value has the @ prefix, so the combined commit must keep 1971 in a +0530 zone.
func TestCombineTodosKeepsAuthorDateOfOldestCommitInRawForm(t *testing.T) {
	t.Setenv("GIT_AUTHOR_DATE", "@31536000 +0530")
	root, commits := combineTodosRepo(t)
	two, four := commits[2], commits[4]
	commands := combineTodosCommands(t, root)

	plan, err := commands.PrepareCombineTodos([]string{four, two})
	noErrorOrFail(t, err)
	applyCombineTodosForTest(t, root, commands, plan, "combined subject")
	continueCombinedRebase(t, root)

	assert.Equal(t, "31536000 +0530", gitTest(t, root, "log", "-1", "--format=%ad", "--date=raw", "HEAD~1"))
}

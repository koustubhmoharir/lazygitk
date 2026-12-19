package git_commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_config"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stefanhaller/git-todo-parser/todo"
	"github.com/stretchr/testify/assert"
)

// The rows of a rebase in progress come from .git alone, so they do not depend on the loaded
// Commits list. A conflict stop is the last done command, and the rest is the todo list.
func TestMergeRebasingCommitsReadsTheOperationFromGit(t *testing.T) {
	root := initHistoricalRepo(t)
	gitDir := filepath.Join(root, ".git")
	first := branchPlacementTestCommit(t, root, "tracked", "first\n", "first")
	second := branchPlacementTestCommit(t, root, "tracked", "second\n", "second")

	rebaseDir := filepath.Join(gitDir, "rebase-merge")
	if err := os.MkdirAll(rebaseDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// The stop: "first" conflicted, and "second" and a test run are still to be replayed.
	writeTestFile(t, filepath.Join(rebaseDir, "done"), []byte("pick "+first+" first\n"), 0o644)
	writeTestFile(t, filepath.Join(rebaseDir, "git-rebase-todo"), []byte("pick "+second+" second\nexec make test\n"), 0o644)

	osCommand := oscommands.NewDummyOSCommand()
	cmn := common.NewDummyCommon()
	builder := rootedTestBuilder{inner: osCommand.Cmd, root: root}
	gitCommon := NewGitCommon(cmn, nil, builder, osCommand, MockRepoPaths(root), nil, nil)
	gitCommon.config = NewConfigCommands(cmn, git_config.NewFakeGitConfig(nil))
	loader := NewCommitLoader(cmn, builder, func() models.WorkingTreeState { return models.WorkingTreeState{Rebasing: true} }, gitCommon)

	rows, err := loader.MergeRebasingCommits(&utils.StringPool{}, nil)
	if !assert.NoError(t, err) {
		return
	}
	byHash := map[string]*models.Commit{}
	for _, row := range rows {
		byHash[row.Hash()] = row
	}
	if assert.Contains(t, byHash, first) {
		assert.Equal(t, models.StatusConflicted, byHash[first].Status)
	}
	if assert.Contains(t, byHash, second) {
		assert.Equal(t, models.StatusRebasing, byHash[second].Status)
	}
	execRows := 0
	for _, row := range rows {
		if row.Action == todo.Exec {
			execRows++
		}
	}
	assert.Equal(t, 1, execRows)
	assert.Len(t, rows, 3)
}

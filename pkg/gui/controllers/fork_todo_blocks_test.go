package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stefanhaller/git-todo-parser/todo"
	"github.com/stretchr/testify/assert"
)

func forkBlockTestCommit(hashPool *utils.StringPool, hash string, action todo.TodoCommand, status models.CommitStatus) *models.Commit {
	return models.NewCommit(hashPool, models.NewCommitOpts{Hash: hash, Action: action, Status: status})
}

func TestForkTodoBlocksInView(t *testing.T) {
	hashPool := &utils.StringPool{}
	// The view lists the todos newest first: the fixup of head NEW sits above it, and B is a
	// block of its own. The done commit below the todos is not a block.
	commits := []*models.Commit{
		forkBlockTestCommit(hashPool, "c-fixup", todo.Fixup, models.StatusRebasing),
		forkBlockTestCommit(hashPool, "new", todo.Pick, models.StatusRebasing),
		forkBlockTestCommit(hashPool, "b", todo.Pick, models.StatusRebasing),
		forkBlockTestCommit(hashPool, "done", models.ActionNone, models.StatusNone),
	}
	assert.Equal(t, []utils.TodoBlock{
		{Start: 0, End: 1, Kind: utils.TodoRowMovable},
		{Start: 2, End: 2, Kind: utils.TodoRowMovable},
	}, forkTodoBlocksInView(commits))

	start, end := forkExpandToTodoBlocks(forkTodoBlocksInView(commits), 0, 0)
	assert.Equal(t, 0, start)
	assert.Equal(t, 1, end, "a fixup row takes its head along")
	start, end = forkExpandToTodoBlocks(forkTodoBlocksInView(commits), 1, 2)
	assert.Equal(t, 0, start)
	assert.Equal(t, 2, end)
}

func TestForkTodoBlocksInViewConflictedRowIsFixed(t *testing.T) {
	hashPool := &utils.StringPool{}
	// The conflicting commit is at the top of the view and is not in the todo file, so it
	// can't move, and nothing can move past it.
	commits := []*models.Commit{
		forkBlockTestCommit(hashPool, "stopped", todo.Pick, models.StatusConflicted),
		forkBlockTestCommit(hashPool, "x", todo.Pick, models.StatusRebasing),
		forkBlockTestCommit(hashPool, "done", models.ActionNone, models.StatusNone),
	}
	blocks := forkTodoBlocksInView(commits)
	assert.Equal(t, []utils.TodoBlock{
		{Start: 0, End: 0, Kind: utils.TodoRowFixed},
		{Start: 1, End: 1, Kind: utils.TodoRowMovable},
	}, blocks)
	_, ok := forkTodoBlockAt(blocks, 2)
	assert.False(t, ok, "a done commit is not a todo block")
}

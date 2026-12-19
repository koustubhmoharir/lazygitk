package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stefanhaller/git-todo-parser/todo"
)

// Fork: the pending todos of the Commits view as blocks, so that a move, a drag and a drop
// act on a commit with its fixups (see utils.MoveTodoBlocks). The view lists the todos newest
// first, which is the reverse of the file, so a block's fixups are above its head. The blocks
// returned here use view indexes: Start is the top row and End the bottom row, the head.

// forkTodoBlocksInView returns the blocks of the pending todos at the top of commits.
func forkTodoBlocksInView(commits []*models.Commit) []utils.TodoBlock {
	count := 0
	for count < len(commits) && commits[count].IsTODO() {
		count++
	}
	// The file lists the todos oldest first, so walk the view backwards.
	kinds := make([]utils.TodoRowKind, count)
	for i := range kinds {
		commit := commits[count-1-i]
		switch {
		case commit.Status == models.StatusConflicted:
			kinds[i] = utils.TodoRowFixed
		case commit.Action == todo.Fixup || commit.Action == todo.Squash:
			kinds[i] = utils.TodoRowFixup
		default:
			kinds[i] = utils.TodoRowMovable
		}
	}
	fileBlocks := utils.ComputeTodoBlocks(kinds)
	viewBlocks := make([]utils.TodoBlock, len(fileBlocks))
	for i, block := range fileBlocks {
		viewBlocks[len(fileBlocks)-1-i] = utils.TodoBlock{
			Start: count - 1 - block.End,
			End:   count - 1 - block.Start,
			Kind:  block.Kind,
		}
	}
	return viewBlocks
}

// forkTodoBlockAt returns the block that holds the view index, if the index is a pending todo.
func forkTodoBlockAt(blocks []utils.TodoBlock, index int) (utils.TodoBlock, bool) {
	return lo.Find(blocks, func(block utils.TodoBlock) bool {
		return index >= block.Start && index <= block.End
	})
}

// forkExpandToTodoBlocks widens the view range [start, end] to whole blocks.
func forkExpandToTodoBlocks(blocks []utils.TodoBlock, start int, end int) (int, int) {
	if block, ok := forkTodoBlockAt(blocks, start); ok {
		start = block.Start
	}
	if block, ok := forkTodoBlockAt(blocks, end); ok {
		end = block.End
	}
	return start, end
}

// forkCommitIsBlockHead reports whether the commit is a commit todo that starts a block, as
// opposed to a fixup, an update-ref or an exec.
func forkCommitIsBlockHead(commit *models.Commit) bool {
	return commit.Action != todo.Fixup && commit.Action != todo.Squash && commit.Action != todo.UpdateRef && commit.Action != todo.Exec
}

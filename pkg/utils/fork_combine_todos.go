package utils

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/samber/lo"
	"github.com/stefanhaller/git-todo-parser/todo"
)

// Fork: a fixup or squash todo belongs to the commit todo above it in the file, the
// block that a combine creates. A block moves, is dropped and is combined as one, so no
// other todo lands inside it. The functions here work on the rows in file order (oldest
// first, the order of git-rebase-todo). The Commits view lists them in reverse, so a
// block's fixups show above its head there.

// TodoRowKind says how a row takes part in moves.
type TodoRowKind int

const (
	// TodoRowMovable starts a block that moves as one: a commit, update-ref or exec.
	TodoRowMovable TodoRowKind = iota
	// TodoRowFixup is a fixup or squash. It joins the block above it.
	TodoRowFixup
	// TodoRowSkipped is not rendered (label, reset, comment, break). Moves pass over it.
	TodoRowSkipped
	// TodoRowFixed cannot move, and nothing passes it: a row that is not part of a block
	// that can move, such as the conflicting commit of a paused rebase.
	TodoRowFixed
)

// TodoBlock is a run of rows, in file order, that moves as one. Start and End are inclusive
// indexes. Kind is the kind of its first row.
type TodoBlock struct {
	Start int
	End   int
	Kind  TodoRowKind
}

// ComputeTodoBlocks groups rows of the given kinds, in file order, into blocks. A fixup
// joins the block above it when that block can move or be passed; a fixup without such a
// block starts a fixed block, so it is never moved next to another commit.
func ComputeTodoBlocks(kinds []TodoRowKind) []TodoBlock {
	blocks := []TodoBlock{}
	for i, kind := range kinds {
		last := len(blocks) - 1
		switch {
		case kind != TodoRowFixup:
			blocks = append(blocks, TodoBlock{Start: i, End: i, Kind: kind})
		case last >= 0:
			blocks[last].End = i
		default:
			blocks = append(blocks, TodoBlock{Start: i, End: i, Kind: TodoRowFixed})
		}
	}
	return blocks
}

// TodoRowKindOf classifies a parsed todo row.
func TodoRowKindOf(t todo.Todo) TodoRowKind {
	switch {
	case t.Command == todo.Fixup || t.Command == todo.Squash:
		return TodoRowFixup
	case t.Commit != "" || t.Command == todo.UpdateRef || t.Command == todo.Exec:
		return TodoRowMovable
	default:
		return TodoRowSkipped
	}
}

func todoRowKinds(todos []todo.Todo) []TodoRowKind {
	return lo.Map(todos, func(t todo.Todo, _ int) TodoRowKind { return TodoRowKindOf(t) })
}

// todoRowMatches reports whether a row is the given todo: by hash for commits, by ref for
// update-ref rows.
func todoRowMatches(t todo.Todo, want Todo) bool {
	return equalHash(t.Commit, want.Hash) && t.Ref == want.Ref && (t.Commit != "" || want.Hash == "")
}

// blockIndexOfRow returns the index in blocks of the block containing row.
func blockIndexOfRow(blocks []TodoBlock, row int) int {
	for i, block := range blocks {
		if row >= block.Start && row <= block.End {
			return i
		}
	}
	return -1
}

// ErrCombineNotPending names the selected commits that are not pending todos.
type ErrCombineNotPending struct {
	Hashes []string
}

func (err *ErrCombineNotPending) Error() string {
	return fmt.Sprintf("not pending todos: %s", strings.Join(err.Hashes, ", "))
}

// ErrCombineRefused is a selection that cannot be combined. Hash names the todo it is about
// when there is one; Command is the todo command that refused, when there is one.
type ErrCombineRefused struct {
	Reason  CombineRefusal
	Hash    string
	Command todo.TodoCommand
}

func (err *ErrCombineRefused) Error() string {
	return fmt.Sprintf("cannot combine these todos (refusal %d)", int(err.Reason))
}

// CombineRefusal says why a selection cannot be combined.
type CombineRefusal int

const (
	// CombineRefusedAction: a selected todo has an action other than pick, fixup or squash.
	CombineRefusedAction CombineRefusal = iota + 1
	// CombineRefusedMerge: a merge commit is selected.
	CombineRefusedMerge
	// CombineRefusedBetween: a label, reset, merge, break or exec line lies between the
	// selected todos.
	CombineRefusedBetween
	// CombineRefusedNotCommit: an update-ref or exec todo is selected, or a block starts
	// with one; only commits combine.
	CombineRefusedNotCommit
	// CombineRefusedFixed: a selected todo is in a block that cannot move, such as a fixup
	// with no commit above it.
	CombineRefusedFixed
)

// TodoCombine is the pure part of a combine: which rows of the todo list combine, oldest
// first, and which update-ref todos will contain the combined changes.
type TodoCombine struct {
	// Rows are the file indexes of the combined rows, oldest first. Rows[0] is the row
	// whose commit is replaced by the combined one.
	Rows []int
	// Hashes are the commits of Rows, oldest first, as the todo file names them.
	Hashes []string
	// UpdateRefs are the refs of the update-ref todos that follow the oldest combined todo
	// before the next commit. After the combine they point at the combined commit.
	UpdateRefs []string
}

// PlanCombineTodos selects the rows of the given hashes for a combine. A selected commit
// takes its block along: selecting a block's head takes its fixups, and selecting a fixup
// selects the block. It refuses what cannot combine, and reports the selected commits that
// are not pending todos before anything else.
func PlanCombineTodos(todos []todo.Todo, hashes []string) (TodoCombine, error) {
	blocks := ComputeTodoBlocks(todoRowKinds(todos))
	var missing []string
	selectedRows := map[int]struct{}{}
	for _, hash := range hashes {
		row := -1
		for i, t := range todos {
			if t.Commit != "" && equalHash(t.Commit, hash) {
				row = i
				break
			}
		}
		if row < 0 {
			missing = append(missing, hash)
			continue
		}
		selectedRows[row] = struct{}{}
	}
	if len(missing) > 0 {
		return TodoCombine{}, &ErrCombineNotPending{Hashes: missing}
	}

	// Expand to the whole block of every selected row.
	blockSet := map[int]struct{}{}
	for row := range selectedRows {
		blockSet[blockIndexOfRow(blocks, row)] = struct{}{}
	}
	rows := []int{}
	for i, block := range blocks {
		if _, ok := blockSet[i]; !ok {
			continue
		}
		if block.Kind == TodoRowFixed {
			return TodoCombine{}, &ErrCombineRefused{Reason: CombineRefusedFixed, Hash: todos[block.Start].Commit}
		}
		if block.Kind != TodoRowMovable || todos[block.Start].Commit == "" {
			return TodoCombine{}, &ErrCombineRefused{Reason: CombineRefusedNotCommit}
		}
		for row := block.Start; row <= block.End; row++ {
			rows = append(rows, row)
		}
	}
	if len(rows) < 2 {
		return TodoCombine{}, errors.New("select at least two commits to combine")
	}
	inSelection := map[int]struct{}{}
	for _, row := range rows {
		inSelection[row] = struct{}{}
	}

	for _, row := range rows {
		t := todos[row]
		switch t.Command {
		case todo.Pick, todo.Fixup, todo.Squash:
		case todo.Merge:
			return TodoCombine{}, &ErrCombineRefused{Reason: CombineRefusedMerge, Hash: t.Commit}
		default:
			return TodoCombine{}, &ErrCombineRefused{Reason: CombineRefusedAction, Hash: t.Commit, Command: t.Command}
		}
	}

	// Nothing that is not a commit (or a comment) may lie between the combined rows.
	first, last := rows[0], rows[len(rows)-1]
	for i := first; i <= last; i++ {
		if _, ok := inSelection[i]; ok {
			continue
		}
		t := todos[i]
		switch {
		case t.Command == todo.UpdateRef, t.Command == todo.Comment:
		case t.Commit != "" && t.Command != todo.Merge:
		default:
			return TodoCombine{}, &ErrCombineRefused{Reason: CombineRefusedBetween, Command: t.Command}
		}
	}

	plan := TodoCombine{Rows: rows}
	for _, row := range rows {
		plan.Hashes = append(plan.Hashes, todos[row].Commit)
	}
	// Update-ref todos after the oldest combined row, before the next commit, will point at
	// the combined commit.
	for i := first + 1; i < len(todos); i++ {
		t := todos[i]
		if t.Commit != "" {
			break
		}
		if t.Command == todo.UpdateRef {
			plan.UpdateRefs = append(plan.UpdateRefs, t.Ref)
		}
	}
	return plan, nil
}

// ApplyCombineTodos returns the todos after the combine: the oldest combined row becomes a
// pick of replacementHash, and the other combined rows follow it as fixups, oldest first.
// Unselected rows keep their order. The input is not changed.
func ApplyCombineTodos(todos []todo.Todo, plan TodoCombine, replacementHash string, summary string) []todo.Todo {
	combined := make(map[int]struct{}, len(plan.Rows))
	for _, row := range plan.Rows {
		combined[row] = struct{}{}
	}
	first := plan.Rows[0]
	result := make([]todo.Todo, 0, len(todos))
	for i := 0; i < first; i++ {
		result = append(result, todos[i])
	}
	head := todos[first]
	head.Command = todo.Pick
	head.Commit = replacementHash
	head.Flag = ""
	head.Msg = summary
	result = append(result, head)
	for _, row := range plan.Rows[1:] {
		fixup := todos[row]
		fixup.Command = todo.Fixup
		fixup.Flag = ""
		result = append(result, fixup)
	}
	for i := first + 1; i < len(todos); i++ {
		if _, ok := combined[i]; ok {
			continue
		}
		result = append(result, todos[i])
	}
	return result
}

// MoveTodoBlocks moves the blocks holding todosToMove by steps blocks. A positive step moves
// toward the start of the file, which is down in the Commits view; a negative one toward its
// end, which is up. A block passes over skipped rows and never over a fixed row. The input
// is not changed.
func MoveTodoBlocks(todos []todo.Todo, todosToMove []Todo, steps int) ([]todo.Todo, error) {
	type movable struct {
		rows     []todo.Todo
		kind     TodoRowKind
		selected bool
	}
	blocks := ComputeTodoBlocks(todoRowKinds(todos))
	list := make([]*movable, len(blocks))
	for i, block := range blocks {
		list[i] = &movable{rows: slices.Clone(todos[block.Start : block.End+1]), kind: block.Kind}
	}
	for _, want := range todosToMove {
		found := false
		for i, block := range blocks {
			for row := block.Start; row <= block.End; row++ {
				if todoRowMatches(todos[row], want) {
					list[i].selected = true
					found = true
				}
			}
		}
		if !found {
			return nil, fmt.Errorf("Todo %s not found in git-rebase-todo", want.Hash+want.Ref)
		}
	}
	index := func(target *movable) int {
		for i, block := range list {
			if block == target {
				return i
			}
		}
		return -1
	}
	outOfRange := errors.New("Destination position for moving todo is out of range")
	toStart := steps > 0
	for range max(steps, -steps) {
		selected := []*movable{}
		for _, block := range list {
			if block.selected {
				selected = append(selected, block)
			}
		}
		// Blocks nearest the direction of travel go first, so that each one passes
		// the blocks it was not moved with.
		if !toStart {
			slices.Reverse(selected)
		}
		for _, block := range selected {
			i := index(block)
			// The destination is found in the list before the block is removed. Moving
			// toward the start, the block lands before the row it passes; moving toward
			// the end, after it. Both are the same index once the block is removed.
			dest := -1
			step := -1
			if !toStart {
				step = 1
			}
			for j := i + step; j >= 0 && j < len(list) && dest < 0; j += step {
				switch list[j].kind {
				case TodoRowSkipped:
				case TodoRowMovable:
					dest = j
				default:
					return nil, outOfRange
				}
			}
			if dest < 0 {
				return nil, outOfRange
			}
			list = slices.Delete(list, i, i+1)
			list = slices.Insert(list, dest, block)
		}
	}
	result := make([]todo.Todo, 0, len(todos))
	for _, block := range list {
		result = append(result, block.rows...)
	}
	return result, nil
}

// MoveTodoBlocksInFile is MoveTodoBlocks on the git-rebase-todo file.
func MoveTodoBlocksInFile(fileName string, todosToMove []Todo, steps int, commentChar byte) error {
	todos, err := ReadRebaseTodoFile(fileName, commentChar)
	if err != nil {
		return err
	}
	rearrangedTodos, err := MoveTodoBlocks(todos, todosToMove, steps)
	if err != nil {
		return err
	}
	return WriteRebaseTodoFile(fileName, rearrangedTodos, commentChar)
}

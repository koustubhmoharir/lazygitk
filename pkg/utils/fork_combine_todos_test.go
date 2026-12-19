package utils

import (
	"errors"
	"testing"

	"github.com/stefanhaller/git-todo-parser/todo"
	"github.com/stretchr/testify/assert"
)

func forkTodoPick(hash string) todo.Todo   { return todo.Todo{Command: todo.Pick, Commit: hash} }
func forkTodoFixup(hash string) todo.Todo  { return todo.Todo{Command: todo.Fixup, Commit: hash} }
func forkTodoSquash(hash string) todo.Todo { return todo.Todo{Command: todo.Squash, Commit: hash} }
func forkTodoEdit(hash string) todo.Todo   { return todo.Todo{Command: todo.Edit, Commit: hash} }
func forkTodoLabel(name string) todo.Todo  { return todo.Todo{Command: todo.Label, Label: name} }
func forkTodoReset(name string) todo.Todo  { return todo.Todo{Command: todo.Reset, Label: name} }
func forkTodoRef(ref string) todo.Todo     { return todo.Todo{Command: todo.UpdateRef, Ref: ref} }
func forkTodoMerge(hash string) todo.Todo  { return todo.Todo{Command: todo.Merge, Commit: hash} }

func TestPlanCombineTodos(t *testing.T) {
	type scenario struct {
		name     string
		todos    []todo.Todo
		selected []string
		expected TodoCombine
		applied  []todo.Todo
	}
	scenarios := []scenario{
		{
			name:     "two non-adjacent commits",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoPick("b"), forkTodoPick("c"), forkTodoPick("d")},
			selected: []string{"a", "c"},
			expected: TodoCombine{Rows: []int{0, 2}, Hashes: []string{"a", "c"}},
			applied:  []todo.Todo{forkTodoPick("NEW"), forkTodoFixup("c"), forkTodoPick("b"), forkTodoPick("d")},
		},
		{
			name:     "three adjacent commits",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoPick("b"), forkTodoPick("c"), forkTodoPick("d")},
			selected: []string{"a", "b", "c"},
			expected: TodoCombine{Rows: []int{0, 1, 2}, Hashes: []string{"a", "b", "c"}},
			applied:  []todo.Todo{forkTodoPick("NEW"), forkTodoFixup("b"), forkTodoFixup("c"), forkTodoPick("d")},
		},
		{
			name:     "reversed selection order gives the same plan",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoPick("b"), forkTodoPick("c"), forkTodoPick("d")},
			selected: []string{"c", "a"},
			expected: TodoCombine{Rows: []int{0, 2}, Hashes: []string{"a", "c"}},
			applied:  []todo.Todo{forkTodoPick("NEW"), forkTodoFixup("c"), forkTodoPick("b"), forkTodoPick("d")},
		},
		{
			name:     "existing group at the top is taken along",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoFixup("a1"), forkTodoPick("b"), forkTodoPick("c")},
			selected: []string{"a", "c"},
			expected: TodoCombine{Rows: []int{0, 1, 3}, Hashes: []string{"a", "a1", "c"}},
			applied:  []todo.Todo{forkTodoPick("NEW"), forkTodoFixup("a1"), forkTodoFixup("c"), forkTodoPick("b")},
		},
		{
			name:     "existing group at the end is taken along",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoPick("b"), forkTodoPick("c"), forkTodoSquash("c1")},
			selected: []string{"a", "c"},
			expected: TodoCombine{Rows: []int{0, 2, 3}, Hashes: []string{"a", "c", "c1"}},
			applied:  []todo.Todo{forkTodoPick("NEW"), forkTodoFixup("c"), forkTodoFixup("c1"), forkTodoPick("b")},
		},
		{
			name:     "a selected fixup selects its group",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoFixup("a1"), forkTodoPick("b")},
			selected: []string{"a1", "b"},
			expected: TodoCombine{Rows: []int{0, 1, 2}, Hashes: []string{"a", "a1", "b"}},
			applied:  []todo.Todo{forkTodoPick("NEW"), forkTodoFixup("a1"), forkTodoFixup("b")},
		},
		{
			name:     "two groups combine into one",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoFixup("a1"), forkTodoPick("b"), forkTodoFixup("b1")},
			selected: []string{"a", "b"},
			expected: TodoCombine{Rows: []int{0, 1, 2, 3}, Hashes: []string{"a", "a1", "b", "b1"}},
			applied:  []todo.Todo{forkTodoPick("NEW"), forkTodoFixup("a1"), forkTodoFixup("b"), forkTodoFixup("b1")},
		},
		{
			name:     "update-ref between the oldest and the next commit is named",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoRef("refs/heads/x"), forkTodoPick("b"), forkTodoPick("c")},
			selected: []string{"a", "c"},
			expected: TodoCombine{Rows: []int{0, 3}, Hashes: []string{"a", "c"}, UpdateRefs: []string{"refs/heads/x"}},
			applied:  []todo.Todo{forkTodoPick("NEW"), forkTodoFixup("c"), forkTodoRef("refs/heads/x"), forkTodoPick("b")},
		},
		{
			name:     "update-ref between two selected commits is named and kept after the group",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoRef("refs/heads/x"), forkTodoPick("b"), forkTodoPick("c")},
			selected: []string{"a", "b"},
			expected: TodoCombine{Rows: []int{0, 2}, Hashes: []string{"a", "b"}, UpdateRefs: []string{"refs/heads/x"}},
			applied:  []todo.Todo{forkTodoPick("NEW"), forkTodoFixup("b"), forkTodoRef("refs/heads/x"), forkTodoPick("c")},
		},
		{
			name:     "update-ref after the last selected commit is not named",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoPick("b"), forkTodoRef("refs/heads/x"), forkTodoPick("c")},
			selected: []string{"a", "b"},
			expected: TodoCombine{Rows: []int{0, 1}, Hashes: []string{"a", "b"}},
			applied:  []todo.Todo{forkTodoPick("NEW"), forkTodoFixup("b"), forkTodoRef("refs/heads/x"), forkTodoPick("c")},
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			plan, err := PlanCombineTodos(s.todos, s.selected)
			assert.NoError(t, err)
			assert.Equal(t, s.expected, plan)
			assert.Equal(t, s.applied, ApplyCombineTodos(s.todos, plan, "NEW", ""))
		})
	}

	t.Run("a single commit cannot combine", func(t *testing.T) {
		_, err := PlanCombineTodos([]todo.Todo{forkTodoPick("a"), forkTodoPick("b")}, []string{"a"})
		assert.Error(t, err)
	})

	refusals := []struct {
		name     string
		todos    []todo.Todo
		selected []string
		expected error
	}{
		{
			name:     "a commit that is not a pending todo",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoPick("b")},
			selected: []string{"a", "z"},
			expected: &ErrCombineNotPending{Hashes: []string{"z"}},
		},
		{
			name:     "an edit todo is selected",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoEdit("b"), forkTodoPick("c")},
			selected: []string{"a", "b"},
			expected: &ErrCombineRefused{Reason: CombineRefusedAction, Hash: "b", Command: todo.Edit},
		},
		{
			name:     "a drop todo is selected",
			todos:    []todo.Todo{forkTodoPick("a"), {Command: todo.Drop, Commit: "b"}},
			selected: []string{"a", "b"},
			expected: &ErrCombineRefused{Reason: CombineRefusedAction, Hash: "b", Command: todo.Drop},
		},
		{
			name:     "a reword todo is selected",
			todos:    []todo.Todo{forkTodoPick("a"), {Command: todo.Reword, Commit: "b"}},
			selected: []string{"a", "b"},
			expected: &ErrCombineRefused{Reason: CombineRefusedAction, Hash: "b", Command: todo.Reword},
		},
		{
			name:     "a merge commit is selected",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoMerge("m")},
			selected: []string{"a", "m"},
			expected: &ErrCombineRefused{Reason: CombineRefusedMerge, Hash: "m"},
		},
		{
			name:     "a merge line lies between the selected todos",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoMerge("m"), forkTodoPick("c")},
			selected: []string{"a", "c"},
			expected: &ErrCombineRefused{Reason: CombineRefusedBetween, Command: todo.Merge},
		},
		{
			name:     "a label lies between the selected todos",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoLabel("onto"), forkTodoPick("c")},
			selected: []string{"a", "c"},
			expected: &ErrCombineRefused{Reason: CombineRefusedBetween, Command: todo.Label},
		},
		{
			name:     "a reset lies between the selected todos",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoReset("x"), forkTodoPick("c")},
			selected: []string{"a", "c"},
			expected: &ErrCombineRefused{Reason: CombineRefusedBetween, Command: todo.Reset},
		},
		{
			name:     "an exec line lies between the selected todos",
			todos:    []todo.Todo{forkTodoPick("a"), {Command: todo.Exec, ExecCommand: "make"}, forkTodoPick("c")},
			selected: []string{"a", "c"},
			expected: &ErrCombineRefused{Reason: CombineRefusedBetween, Command: todo.Exec},
		},
		{
			name:     "a fixup with no commit above it cannot combine",
			todos:    []todo.Todo{forkTodoFixup("x"), forkTodoPick("a")},
			selected: []string{"x", "a"},
			expected: &ErrCombineRefused{Reason: CombineRefusedFixed, Hash: "x"},
		},
	}
	for _, r := range refusals {
		t.Run("refuses "+r.name, func(t *testing.T) {
			_, err := PlanCombineTodos(r.todos, r.selected)
			assert.Equal(t, r.expected, unwrapForkRefusal(err))
		})
	}
}

// unwrapForkRefusal returns the error as a comparable value: pointers to refusal types
// compare by their contents in the assertions above.
func unwrapForkRefusal(err error) error {
	var notPending *ErrCombineNotPending
	if errors.As(err, &notPending) {
		return notPending
	}
	var refused *ErrCombineRefused
	if errors.As(err, &refused) {
		return refused
	}
	return err
}

func TestMoveTodoBlocks(t *testing.T) {
	type scenario struct {
		name     string
		todos    []todo.Todo
		toMove   []Todo
		steps    int
		expected []todo.Todo
		err      bool
	}
	scenarios := []scenario{
		{
			name:     "a commit moves toward the start of the file (down in the view)",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoPick("b"), forkTodoPick("c"), forkTodoPick("d")},
			toMove:   []Todo{{Hash: "c"}},
			steps:    1,
			expected: []todo.Todo{forkTodoPick("a"), forkTodoPick("c"), forkTodoPick("b"), forkTodoPick("d")},
		},
		{
			name:     "a commit moves toward the end of the file (up in the view)",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoPick("b"), forkTodoPick("c"), forkTodoPick("d")},
			toMove:   []Todo{{Hash: "a"}},
			steps:    -1,
			expected: []todo.Todo{forkTodoPick("b"), forkTodoPick("a"), forkTodoPick("c"), forkTodoPick("d")},
		},
		{
			name:     "a group moves as one, past the next commit",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoFixup("a1"), forkTodoPick("b"), forkTodoPick("c")},
			toMove:   []Todo{{Hash: "a"}},
			steps:    -1,
			expected: []todo.Todo{forkTodoPick("b"), forkTodoPick("a"), forkTodoFixup("a1"), forkTodoPick("c")},
		},
		{
			name:     "a fixup row moves its whole group",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoFixup("a1"), forkTodoPick("b"), forkTodoPick("c")},
			toMove:   []Todo{{Hash: "a1"}},
			steps:    -2,
			expected: []todo.Todo{forkTodoPick("b"), forkTodoPick("c"), forkTodoPick("a"), forkTodoFixup("a1")},
		},
		{
			name:     "a commit passes a whole group toward the start",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoFixup("a1"), forkTodoPick("b"), forkTodoPick("c")},
			toMove:   []Todo{{Hash: "c"}},
			steps:    2,
			expected: []todo.Todo{forkTodoPick("c"), forkTodoPick("a"), forkTodoFixup("a1"), forkTodoPick("b")},
		},
		{
			name:     "a commit passes a whole group toward the end",
			todos:    []todo.Todo{forkTodoPick("c"), forkTodoPick("a"), forkTodoFixup("a1")},
			toMove:   []Todo{{Hash: "c"}},
			steps:    -1,
			expected: []todo.Todo{forkTodoPick("a"), forkTodoFixup("a1"), forkTodoPick("c")},
		},
		{
			name:     "two groups swap as wholes",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoFixup("a1"), forkTodoPick("b"), forkTodoFixup("b1")},
			toMove:   []Todo{{Hash: "b"}},
			steps:    1,
			expected: []todo.Todo{forkTodoPick("b"), forkTodoFixup("b1"), forkTodoPick("a"), forkTodoFixup("a1")},
		},
		{
			name:   "a group at the top cannot move toward the start",
			todos:  []todo.Todo{forkTodoPick("a"), forkTodoFixup("a1"), forkTodoPick("b")},
			toMove: []Todo{{Hash: "a"}},
			steps:  1,
			err:    true,
		},
		{
			name:   "a commit at the end cannot move toward the end",
			todos:  []todo.Todo{forkTodoPick("a"), forkTodoPick("b")},
			toMove: []Todo{{Hash: "b"}},
			steps:  -1,
			err:    true,
		},
		{
			name:     "a commit passes a skipped row",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoLabel("x"), forkTodoPick("b")},
			toMove:   []Todo{{Hash: "b"}},
			steps:    1,
			expected: []todo.Todo{forkTodoPick("b"), forkTodoPick("a"), forkTodoLabel("x")},
		},
		{
			name:   "a fixed row is never passed",
			todos:  []todo.Todo{forkTodoFixup("x"), forkTodoPick("a")},
			toMove: []Todo{{Hash: "a"}},
			steps:  1,
			err:    true,
		},
		{
			name:     "an update-ref moves past a group",
			todos:    []todo.Todo{forkTodoPick("a"), forkTodoFixup("a1"), forkTodoRef("refs/heads/x")},
			toMove:   []Todo{{Ref: "refs/heads/x"}},
			steps:    1,
			expected: []todo.Todo{forkTodoRef("refs/heads/x"), forkTodoPick("a"), forkTodoFixup("a1")},
		},
		{
			name:   "an unknown todo is an error",
			todos:  []todo.Todo{forkTodoPick("a"), forkTodoPick("b")},
			toMove: []Todo{{Hash: "z"}},
			steps:  1,
			err:    true,
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			actual, err := MoveTodoBlocks(s.todos, s.toMove, s.steps)
			if s.err {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, s.expected, actual)
		})
	}
}

func TestComputeTodoBlocks(t *testing.T) {
	kinds := []TodoRowKind{TodoRowMovable, TodoRowFixup, TodoRowSkipped, TodoRowMovable, TodoRowFixup, TodoRowFixup, TodoRowFixup}
	assert.Equal(t, []TodoBlock{
		{Start: 0, End: 1, Kind: TodoRowMovable},
		{Start: 2, End: 2, Kind: TodoRowSkipped},
		{Start: 3, End: 6, Kind: TodoRowMovable},
	}, ComputeTodoBlocks(kinds))
	assert.Equal(t, []TodoBlock{{Start: 0, End: 0, Kind: TodoRowFixed}}, ComputeTodoBlocks([]TodoRowKind{TodoRowFixup}))
}

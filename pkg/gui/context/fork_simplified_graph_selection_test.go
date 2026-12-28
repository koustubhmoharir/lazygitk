package context

import (
	"fmt"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/commitrows"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestSimplifiedSpaceTogglesTheWholeRow(t *testing.T) {
	vm, _ := newSimplifiedModel(5)
	vm.SetSelection(1)

	vm.ToggleCommitSelection()
	assert.Equal(t, []string{"h1", "h2", "h3", "h4"}, setHashes(vm))

	vm.ToggleCommitSelection()
	assert.Empty(t, setHashes(vm))
}

func TestSimplifiedCursorOnCollapsedRow(t *testing.T) {
	vm, _ := newSimplifiedModel(5)

	vm.SetSelection(0)
	assert.False(t, vm.CursorOnCollapsedRow())
	assert.False(t, vm.SelectionHidesCommits())
	assert.False(t, vm.AreMultipleItemsSelected())
	assert.Equal(t, "h0", vm.GetSelectedUnlessCollapsed().Hash())

	// A Shift range across the row, with the cursor back on a single commit
	vm.ExpandNonStickyRange(1)
	assert.True(t, vm.SelectionHidesCommits())
	assert.True(t, vm.CursorOnCollapsedRow())
	selected, anchor, mode := vm.GetSelectionRangeAndMode()
	vm.ListViewModel.SetSelectionRangeAndMode(anchor, selected, mode)
	assert.False(t, vm.CursorOnCollapsedRow())
	assert.True(t, vm.SelectionHidesCommits())

	vm.SetSelection(1)
	assert.True(t, vm.CursorOnCollapsedRow())
	assert.True(t, vm.SelectionHidesCommits())
	assert.True(t, vm.AreMultipleItemsSelected())
	assert.Nil(t, vm.GetSelectedUnlessCollapsed())
}

func TestSimplifiedRangeSetByCodeSelectsExactlyItsCommits(t *testing.T) {
	scenarios := []struct {
		name             string
		selected, anchor int
		rows             [][2]int
	}{
		{"ends inside a row", 2, 3, [][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 6}}},
		{"starts inside a row", 3, 0, [][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 6}}},
		{"covers whole rows", 1, 6, [][2]int{{0, 0}, {1, 6}}},
		{"a sticky range of one commit", 3, 3, [][2]int{{0, 0}, {1, 2}, {3, 3}, {4, 6}}},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			vm, _ := newSimplifiedModel(7)
			assert.Len(t, rowsOf(vm), 2)

			vm.SetSelectionRangeAndMode(s.selected, s.anchor, traits.RangeSelectModeSticky)

			assert.Equal(t, spans(s.rows), rowsOf(vm))
			start, end := vm.GetSelectionRange()
			assert.Equal(t, [2]int{min(s.selected, s.anchor), max(s.selected, s.anchor)}, [2]int{start, end})
		})
	}

	vm, _ := newSimplifiedModel(7)
	vm.SetSelectionRangeAndMode(3, 3, traits.RangeSelectModeNone)
	assert.Len(t, rowsOf(vm), 2, "a cursor alone expands nothing")
}

func TestSimplifiedRestoredRangeKeepsItsCommitsWhenTheRowsMerge(t *testing.T) {
	vm, inputs := newSimplifiedModel(7)
	vm.SetSimplifiedGraphLoad(true, []string{"h4"})
	assert.Equal(t, spans([][2]int{{0, 0}, {1, 3}, {4, 4}, {5, 6}}), rowsOf(vm))
	vm.SetSelection(1)
	vm.ToggleStickyRange()
	selected, anchor, mode := vm.GetSelectionRangeAndMode()

	// As in a refresh: the new list is in the model, the selection is restored, and only
	// then is the graph told where the refs point now
	inputs.commits = linearHistory(7)
	vm.SetSelectionRangeAndMode(selected, anchor, mode)
	vm.SetSimplifiedGraphLoad(true, nil)

	assert.Equal(t, spans([][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 6}}), rowsOf(vm))
	assert.Equal(t, []string{"h1", "h2", "h3"}, selectedHashes(vm))
}

func TestSimplifiedRangeKeepsItsCommitsWhenTheyAreRewritten(t *testing.T) {
	rewritten := func(count int) []*models.Commit {
		pool := &utils.StringPool{}
		return lo.Times(count, func(i int) *models.Commit {
			return models.NewCommit(pool, models.NewCommitOpts{
				Hash: fmt.Sprintf("n%d", i), Parents: []string{fmt.Sprintf("n%d", i+1)},
			})
		})
	}

	// Some commits of a row, set by code
	vm, inputs := newSimplifiedModel(7)
	vm.SetSelectionRangeAndMode(2, 3, traits.RangeSelectModeNonSticky)
	assert.Equal(t, []string{"h2", "h3"}, selectedHashes(vm))
	inputs.commits = rewritten(7)
	inputs.marks.headHash = "n0"
	assert.Equal(t, []string{"n2", "n3"}, selectedHashes(vm))

	// A Shift run over whole rows, one of which is part of a longer one afterwards
	vm, inputs = newSimplifiedModel(7)
	vm.SetSimplifiedGraphLoad(true, []string{"h4"})
	vm.SetSelection(0)
	vm.ExpandNonStickyRange(1)
	assert.Equal(t, []string{"h0", "h1", "h2", "h3"}, selectedHashes(vm))
	inputs.commits = rewritten(7)
	inputs.marks.headHash = "n0"
	assert.Equal(t, []string{"n0", "n1", "n2", "n3"}, selectedHashes(vm))
}

func TestSimplifiedDiffOfACollapsedRow(t *testing.T) {
	vm, _ := newSimplifiedModel(6)
	context := &LocalCommitsContext{LocalCommitsViewModel: vm}
	refRange := func() []string {
		result := context.GetSelectedRefRangeForDiffFiles()
		if result == nil {
			return nil
		}
		return []string{result.From.RefName(), result.To.RefName()}
	}

	vm.SetSelection(1)
	assert.Equal(t, []string{"h5", "h1"}, refRange())

	// With a set the diff is of what the cursor is on, not of the set
	vm.SelectCommitHashes([]string{"h0"})
	assert.Equal(t, []string{"h5", "h1"}, refRange())
	vm.SetSelection(0)
	assert.Nil(t, refRange())
}

func TestListRendererCollapsedItems(t *testing.T) {
	rows := rowSpace{rows: spans([][2]int{{0, 0}, {1, 2}}), modelLength: 3}

	assert.Equal(t, []bool{false, true, true, false}, []bool{rows.collapsed(0), rows.collapsed(1), rows.collapsed(2), rows.collapsed(3)})
	assert.False(t, rowSpace{modelLength: 3}.collapsed(1))
}

type urnItem string

func (self urnItem) ID() string  { return string(self) }
func (self urnItem) URN() string { return string(self) }

func TestCollapsedItemsAreNotVisible(t *testing.T) {
	items := []urnItem{"a", "b", "c"}
	view := gocui.NewView("list", 0, 0, 20, 20, gocui.OutputNormal)
	list := &ListContextTrait{
		Context: NewSimpleContext(NewBaseContext(NewBaseContextOpts{View: view})),
		ListRenderer: ListRenderer{
			list:    NewListViewModel(func() []urnItem { return items }),
			getRows: func() []commitrows.Span { return spans([][2]int{{0, 0}, {1, 2}}) },
		},
	}

	assert.Equal(t, []bool{true, false, false},
		lo.Map(items, func(item urnItem, _ int) bool { return list.IsItemVisible(item) }))
}

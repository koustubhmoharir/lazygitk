package context

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// testRef is a row of a ref list in the tests: its name is its full ref name.
type testRef struct {
	name string
}

func (self *testRef) ID() string          { return self.name }
func (self *testRef) FullRefName() string { return self.name }

// newRefTestModel returns a ref list view model over the given names, and the slice that holds the
// list, so that a test can replace it the way a refresh does.
func newRefTestModel(names ...string) (*refListViewModel[*testRef], *[]*testRef) {
	list := &[]*testRef{}
	for _, name := range names {
		*list = append(*list, &testRef{name: name})
	}
	vm := newRefListViewModel(
		func() []*testRef { return *list },
		func(ref *testRef) []string { return []string{ref.name} },
	)
	return vm, list
}

// selectedRefTestNames returns the names of the selected rows in list order, as the controllers
// see them.
func selectedRefTestNames(vm *refListViewModel[*testRef]) []string {
	items, _, _ := vm.GetSelectedItems()
	names := []string{}
	for _, item := range items {
		names = append(names, item.name)
	}
	return names
}

// drawRefTestList renders the list as the view does, so that the drawn state is recorded.
func drawRefTestList(vm *refListViewModel[*testRef]) {
	vm.refSet.syncRun(vm.ListViewModel, vm.allRefs())
}

// filterRefTestList applies a filter the way the search does: the cursor goes to the top first.
func filterRefTestList(vm *refListViewModel[*testRef], filter string) {
	vm.SetSelection(0)
	vm.SetFilter(filter, false)
}

func TestRefSetSpaceAddsCursorAndRemovesIt(t *testing.T) {
	vm, _ := newRefTestModel("refs/heads/a", "refs/heads/b", "refs/heads/c", "refs/heads/d")
	vm.SetSelection(3)
	vm.ToggleRefSelection()
	assert.True(t, vm.MultiSelectActive())
	assert.Equal(t, []string{"refs/heads/d"}, vm.SelectedRefNames())

	vm.ToggleRefSelection()
	assert.False(t, vm.MultiSelectActive())
	assert.Empty(t, vm.SelectedRefNames())
}

func TestRefSetPlainMovesKeepTheSetAndNonAdjacentRowsBetweenAreUntouched(t *testing.T) {
	vm, _ := newRefTestModel("refs/heads/a", "refs/heads/b", "refs/heads/c", "refs/heads/d")
	vm.SetSelection(0)
	vm.ToggleRefSelection()
	vm.MoveSelectedLine(2)
	vm.ToggleRefSelection()

	assert.Equal(t, []string{"refs/heads/a", "refs/heads/c"}, vm.SelectedRefNames())
	assert.Equal(t, []string{"refs/heads/a", "refs/heads/c"}, selectedRefTestNames(vm))
}

func TestRefSetNonStickyRunJoinsOnPlainMove(t *testing.T) {
	vm, _ := newRefTestModel("refs/heads/a", "refs/heads/b", "refs/heads/c", "refs/heads/d")
	vm.SetSelection(1)
	vm.ExpandNonStickyRange(1)
	assert.True(t, vm.IsSelectingRange())
	assert.Equal(t, []string{"refs/heads/b", "refs/heads/c"}, selectedRefTestNames(vm))
	assert.False(t, vm.HasRefSet(), "the run is not in the set until it ends")

	vm.MoveSelectedLine(1)
	assert.False(t, vm.IsSelectingRange())
	assert.True(t, vm.HasRefSet())
	assert.Equal(t, []string{"refs/heads/b", "refs/heads/c"}, vm.SelectedRefNames())
	assert.Equal(t, 3, vm.GetSelectedLineIdx())
}

func TestRefSetStickyRunIsKeptByPlainMoves(t *testing.T) {
	vm, _ := newRefTestModel("refs/heads/a", "refs/heads/b", "refs/heads/c", "refs/heads/d")
	vm.SetSelection(0)
	vm.ToggleStickyRange()
	vm.MoveSelectedLine(1)
	assert.True(t, vm.IsSelectingRange())
	assert.False(t, vm.HasRefSet())

	vm.ToggleStickyRange()
	assert.False(t, vm.IsSelectingRange())
	assert.Equal(t, []string{"refs/heads/a", "refs/heads/b"}, vm.SelectedRefNames())
}

func TestRefSetSpaceDuringRunAddsWholeRunThenRemovesIt(t *testing.T) {
	vm, _ := newRefTestModel("refs/heads/a", "refs/heads/b", "refs/heads/c", "refs/heads/d")
	vm.SetSelection(0)
	vm.ToggleRefSelection()
	vm.ExpandNonStickyRange(2)

	vm.ToggleRefSelection()
	assert.False(t, vm.IsSelectingRange())
	assert.Equal(t, []string{"refs/heads/a", "refs/heads/b", "refs/heads/c"}, vm.SelectedRefNames())

	// The whole run is in the set now, so Space on a run over it removes all of it.
	vm.ExpandNonStickyRange(-2)
	vm.ToggleRefSelection()
	assert.False(t, vm.HasRefSet())
}

func TestRefSetSelectedItemsAreInListOrderWithTheirEnds(t *testing.T) {
	vm, _ := newRefTestModel("refs/heads/a", "refs/heads/b", "refs/heads/c", "refs/heads/d")
	vm.SetSelection(3)
	vm.ToggleRefSelection()
	vm.SetSelection(1)
	vm.ToggleRefSelection()

	items, first, last := vm.GetSelectedItems()
	assert.Equal(t, []int{1, 3}, []int{first, last})
	assert.Equal(t, "refs/heads/b", items[0].name)
	assert.Equal(t, "refs/heads/d", items[1].name)
	ids, _, _ := vm.GetSelectedItemIds()
	assert.Equal(t, []string{"refs/heads/b", "refs/heads/d"}, ids)
	assert.True(t, vm.AreMultipleItemsSelected())
}

func TestRefSetCursorWithoutSetIsUpstreamsSelection(t *testing.T) {
	vm, _ := newRefTestModel("refs/heads/a", "refs/heads/b")
	vm.SetSelection(1)
	assert.False(t, vm.MultiSelectActive())
	assert.False(t, vm.AreMultipleItemsSelected())
	_, first, last := vm.GetSelectedItems()
	assert.Equal(t, []int{1, 1}, []int{first, last})
}

func TestRefSetDetachedHeadRowIsNeverSelected(t *testing.T) {
	vm, _ := newRefTestModel("refs/heads/a", "abc1234 (HEAD detached)", "refs/heads/c")
	vm.SetSelection(1)
	vm.ToggleRefSelection()
	assert.False(t, vm.MultiSelectActive())

	// A run that crosses the detached row joins the set without it.
	vm.SetSelection(0)
	vm.ExpandNonStickyRange(2)
	vm.MoveSelectedLine(1)
	assert.Equal(t, []string{"refs/heads/a", "refs/heads/c"}, vm.SelectedRefNames())
}

func TestRefSetClearEmptiesSetAndDropsRunWithoutJoining(t *testing.T) {
	vm, _ := newRefTestModel("refs/heads/a", "refs/heads/b", "refs/heads/c")
	vm.SetSelection(0)
	vm.ToggleRefSelection()
	vm.SetSelection(2)
	vm.ExpandNonStickyRange(-1)

	vm.ClearRefSelection()
	assert.False(t, vm.IsSelectingRange())
	assert.False(t, vm.HasRefSet())
	assert.Empty(t, vm.SelectedRefNames())
}

func TestRefSetRefreshReplacingTheListFindsTheRunByName(t *testing.T) {
	vm, list := newRefTestModel("refs/heads/a", "refs/heads/b", "refs/heads/c", "refs/heads/d")
	vm.SetSelection(1)
	vm.ExpandNonStickyRange(1)
	drawRefTestList(vm)

	// A refresh puts a new branch first, so the run's indices point one row further down.
	*list = append([]*testRef{{name: "refs/heads/new"}}, *list...)
	vm.MoveSelectedLine(1)
	assert.Equal(t, []string{"refs/heads/b", "refs/heads/c"}, vm.SelectedRefNames())
}

func TestRefSetRefreshDropsMembersTheListNoLongerHas(t *testing.T) {
	vm, list := newRefTestModel("refs/heads/a", "refs/heads/b", "refs/heads/c")
	vm.SetSelection(0)
	vm.ToggleRefSelection()
	vm.SetSelection(2)
	vm.ToggleRefSelection()

	*list = (*list)[1:]
	vm.PruneRefSet()
	assert.Equal(t, []string{"refs/heads/c"}, vm.SelectedRefNames())
}

func TestRefSetFilterHidesMembersAndCountsThem(t *testing.T) {
	vm, _ := newRefTestModel("refs/heads/alpha", "refs/heads/beta", "refs/heads/gamma")
	vm.SetSelection(0)
	vm.ToggleRefSelection()
	vm.SetSelection(2)
	vm.ToggleRefSelection()

	// The filter hides alpha and gamma, which stay in the set; beta is not in it.
	filterRefTestList(vm, "beta")
	items, first, last := vm.GetSelectedItems()
	assert.Len(t, items, 2, "the commands act on the hidden members too")
	assert.Equal(t, []int{-1, -1}, []int{first, last})
	assert.Equal(t, []string{"refs/heads/alpha", "refs/heads/gamma"}, selectedRefTestNames(vm))
	selected, notShown := vm.RefSelectionCounts()
	assert.Equal(t, []int{2, 2}, []int{selected, notShown})
	assert.Equal(t, []string{"refs/heads/alpha", "refs/heads/gamma"}, vm.SelectedRefNames())

	vm.ClearFilter()
	selected, notShown = vm.RefSelectionCounts()
	assert.Equal(t, []int{2, 0}, []int{selected, notShown})
	assert.Equal(t, []string{"refs/heads/alpha", "refs/heads/gamma"}, vm.SelectedRefNames())
}

func TestRefSetClearFilterEndsARunWithTheIndicesOfTheFilteredList(t *testing.T) {
	vm, _ := newRefTestModel("refs/heads/alpha", "refs/heads/beta", "refs/heads/gamma", "refs/heads/delta")
	// The filter holds alpha and delta, and the run is both of them. Had the run ended after the
	// filter was cleared, its indices would name alpha and beta.
	filterRefTestList(vm, "l")
	vm.ExpandNonStickyRange(1)

	vm.ClearFilter()
	assert.False(t, vm.IsSelectingRange())
	assert.Equal(t, []string{"refs/heads/alpha", "refs/heads/delta"}, vm.SelectedRefNames())
	assert.Equal(t, 3, vm.GetSelectedLineIdx(), "the cursor stays on delta")
}

func TestRefSetDropRunKeepsTheSet(t *testing.T) {
	vm, _ := newRefTestModel("refs/heads/a", "refs/heads/b", "refs/heads/c")
	vm.SetSelection(0)
	vm.ToggleRefSelection()
	vm.SetSelection(1)
	vm.ExpandNonStickyRange(1)

	vm.DropRun()
	assert.False(t, vm.IsSelectingRange())
	assert.Equal(t, []string{"refs/heads/a"}, vm.SelectedRefNames())
}

func TestRefSetRefreshAfterDeletingARunSelectsNothingElse(t *testing.T) {
	vm, list := newRefTestModel("refs/tags/a", "refs/tags/b", "refs/tags/c", "refs/tags/d", "refs/tags/e")
	vm.SetSelection(1)
	vm.ExpandNonStickyRange(1)
	drawRefTestList(vm)

	// b and c are deleted, so d and e move to their rows.
	*list = []*testRef{{"refs/tags/a"}, {"refs/tags/d"}, {"refs/tags/e"}}
	vm.PruneRefSet()
	drawRefTestList(vm)
	vm.CollapseRangeSelectionToTop()
	vm.MoveSelectedLine(1)

	assert.False(t, vm.MultiSelectActive())
	assert.Equal(t, 2, vm.GetSelectedLineIdx())
	assert.Equal(t, []string{"refs/tags/e"}, selectedRefTestNames(vm), "only the cursor's row")
}

func TestRefSetRefreshThatReordersARunKeepsItsRefsOnly(t *testing.T) {
	vm, list := newRefTestModel("refs/heads/a", "refs/heads/b", "refs/heads/c")
	vm.ExpandNonStickyRange(1)
	drawRefTestList(vm)

	// c is now between a and b.
	*list = []*testRef{{"refs/heads/a"}, {"refs/heads/c"}, {"refs/heads/b"}}
	drawRefTestList(vm)
	assert.False(t, vm.IsSelectingRange())
	assert.Equal(t, []string{"refs/heads/a", "refs/heads/b"}, vm.SelectedRefNames())
}

func TestRefSetRunGoesOnAfterARefreshWithTheSameRefsAndWhileFiltered(t *testing.T) {
	vm, list := newRefTestModel("refs/heads/alpha", "refs/heads/x", "refs/heads/beta", "refs/heads/gamma")
	filterRefTestList(vm, "a/")
	vm.SetFilter("ta", false)
	vm.SetFilter("a", false)
	drawRefTestList(vm)
	vm.ExpandNonStickyRange(1)
	drawRefTestList(vm)
	assert.True(t, vm.IsSelectingRange())

	*list = []*testRef{{"refs/heads/alpha"}, {"refs/heads/x"}, {"refs/heads/beta"}, {"refs/heads/gamma"}}
	vm.ReApplyFilter(false)
	drawRefTestList(vm)
	assert.True(t, vm.IsSelectingRange())
	vm.ExpandNonStickyRange(1)
	drawRefTestList(vm)
	assert.True(t, vm.IsSelectingRange())
}

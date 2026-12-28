package context

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/commitrows"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// newSimplifiedModel returns a view model with the simplified graph switched on and
// loaded, over a linear history h0, h1, ... of which h0 is HEAD, and the inputs of
// its rows, which a test can change. The oldest commit's parent is not loaded.
func newSimplifiedModel(count int) (*LocalCommitsViewModel, *simplifiedGraphInputs) {
	vm, inputs := newUnloadedSimplifiedModel(count)
	vm.SetSimplifiedGraphLoad(true, nil)
	return vm, inputs
}

func newUnloadedSimplifiedModel(count int) (*LocalCommitsViewModel, *simplifiedGraphInputs) {
	inputs := &simplifiedGraphInputs{
		commits: linearHistory(count),
		marks:   simplifiedGraphMarks{headHash: "h0", bisectInfo: git_commands.NewNullBisectInfo()},
	}
	vm := &LocalCommitsViewModel{
		ListViewModel: NewListViewModel(func() []*models.Commit { return inputs.commits }),
	}
	vm.simplified.inputs = func() simplifiedGraphInputs { return *inputs }
	vm.ToggleSimplifiedGraph()
	vm.SetRowSpans(vm)
	return vm, inputs
}

func linearHistory(count int) []*models.Commit {
	pool := &utils.StringPool{}
	name := func(i int) string { return "h" + string(rune('0'+i)) }
	return lo.Times(count, func(i int) *models.Commit {
		return models.NewCommit(pool, models.NewCommitOpts{Hash: name(i), Parents: []string{name(i + 1)}})
	})
}

func spans(bounds [][2]int) []commitrows.Span {
	return lo.Map(bounds, func(b [2]int, _ int) commitrows.Span {
		return commitrows.Span{Start: b[0], End: b[1]}
	})
}

func rowsOf(vm *LocalCommitsViewModel) []commitrows.Span {
	return vm.simplifiedRows()
}

func TestSimplifiedRowsFollowTheLoadedList(t *testing.T) {
	vm, inputs := newUnloadedSimplifiedModel(5)
	assert.Nil(t, rowsOf(vm), "switched on, but the list is not loaded for it yet")
	assert.Equal(t, inputs.commits, vm.displayCommits())

	vm.SetSimplifiedGraphLoad(true, nil)
	assert.Equal(t, spans([][2]int{{0, 0}, {1, 4}}), rowsOf(vm))

	drawn := vm.displayCommits()
	assert.Len(t, drawn, 2)
	assert.Equal(t, 4, drawn[1].CollapsedCount)
	assert.Equal(t, []string{"h5"}, drawn[1].Parents())
	assert.Same(t, inputs.commits[1].HashPtr(), drawn[1].HashPtr())

	vm.ToggleSimplifiedGraph()
	assert.NotNil(t, rowsOf(vm), "switched off, but the list on screen is still simplified")
	vm.SetSimplifiedGraphLoad(false, nil)
	assert.Nil(t, rowsOf(vm))

	vm.SetSimplifiedGraphLoad(true, nil)
	inputs.filtered = true
	assert.Nil(t, rowsOf(vm))
}

func TestSimplifiedRowsInterestingCommits(t *testing.T) {
	scenarios := []struct {
		name  string
		apply func(vm *LocalCommitsViewModel, inputs *simplifiedGraphInputs)
	}{
		{"ref tip", func(vm *LocalCommitsViewModel, _ *simplifiedGraphInputs) {
			vm.SetSimplifiedGraphLoad(true, []string{"h2"})
		}},
		{"tag", func(_ *LocalCommitsViewModel, inputs *simplifiedGraphInputs) {
			inputs.commits = linearHistory(5)
			inputs.commits[2].Tags = []string{"v1"}
		}},
		{"HEAD", func(_ *LocalCommitsViewModel, inputs *simplifiedGraphInputs) { inputs.marks.headHash = "h2" }},
		{"marked base", func(_ *LocalCommitsViewModel, inputs *simplifiedGraphInputs) { inputs.marks.markedBase = "h2" }},
		{"compared commit", func(_ *LocalCommitsViewModel, inputs *simplifiedGraphInputs) { inputs.marks.diffName = "h2" }},
		{"pending", func(_ *LocalCommitsViewModel, inputs *simplifiedGraphInputs) {
			inputs.commits = linearHistory(5)
			inputs.commits[2].Status = models.StatusConflicted
		}},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			vm, inputs := newSimplifiedModel(5)
			assert.Equal(t, spans([][2]int{{0, 0}, {1, 4}}), rowsOf(vm))

			s.apply(vm, inputs)

			assert.Equal(t, spans([][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 4}}), rowsOf(vm))
		})
	}
}

func TestSimplifiedRowsFollowTheSetsAndTheList(t *testing.T) {
	vm, inputs := newSimplifiedModel(6)
	collapsed := spans([][2]int{{0, 0}, {1, 5}})
	split := spans([][2]int{{0, 0}, {1, 2}, {3, 3}, {4, 5}})
	assert.Equal(t, collapsed, rowsOf(vm))
	drawn := vm.displayCommits()

	vm.expandCommits(nil)
	assert.Equal(t, collapsed, rowsOf(vm))
	assert.Same(t, drawn[1], vm.displayCommits()[1], "the list to draw is kept while the rows are")

	vm.SelectCommitHashes([]string{"h3"})
	assert.Equal(t, split, rowsOf(vm))
	vm.ClearMultiSelection()
	assert.Equal(t, split, rowsOf(vm), "clearing collapses nothing")

	vm.expandCommits([]string{"h3"})
	assert.Equal(t, split, rowsOf(vm))

	// A new list, as a refresh publishes it, before any render
	inputs.commits = linearHistory(3)
	assert.Equal(t, spans([][2]int{{0, 0}, {1, 2}}), rowsOf(vm))
	start, end := vm.RowOf(5)
	assert.Equal(t, []int{5, 5}, []int{start, end})
	inputs.commits = nil
	assert.Empty(t, rowsOf(vm))
	assert.Empty(t, vm.displayCommits())
}

func TestSimplifiedRowsKeepASelectionExpandedWhenSwitchedOn(t *testing.T) {
	vm, _ := newUnloadedSimplifiedModel(9)
	// h3 is in the set, and h5 to h6 are a run in progress
	vm.SelectCommitHashes([]string{"h3"})
	vm.ListViewModel.SetSelection(6)
	vm.ListViewModel.ExpandNonStickyRange(-1)

	vm.SetSimplifiedGraphLoad(true, nil)
	expected := spans([][2]int{{0, 0}, {1, 2}, {3, 3}, {4, 4}, {5, 5}, {6, 6}, {7, 8}})
	assert.Equal(t, expected, rowsOf(vm))

	vm.ClearMultiSelection()
	assert.Equal(t, expected, rowsOf(vm), "clearing the selection expands or collapses nothing")
}

func TestSimplifiedRowsSelectedSequenceCollapsesToOneRow(t *testing.T) {
	vm, _ := newUnloadedSimplifiedModel(5)
	vm.SelectCommitHashes([]string{"h1", "h2", "h3", "h4"})

	vm.SetSimplifiedGraphLoad(true, nil)

	assert.Equal(t, spans([][2]int{{0, 0}, {1, 4}}), rowsOf(vm))
}

func TestSimplifiedRunCoversWholeRows(t *testing.T) {
	vm, inputs := newSimplifiedModel(8)
	inputs.marks.headHash = "h4"
	vm.SetSelection(0)

	vm.ExpandNonStickyRange(1)
	assert.Equal(t, []string{"h0", "h1", "h2", "h3"}, selectedHashes(vm))
	vm.recordDrawn(vm.ListViewModel, inputs.commits)
	// A refresh moves the commits down; the run that ends is the one that was drawn
	added := models.NewCommit(&utils.StringPool{}, models.NewCommitOpts{Hash: "new", Parents: []string{"h0"}})
	inputs.commits = append([]*models.Commit{added}, inputs.commits...)
	vm.MoveSelectedLine(1)
	assert.Equal(t, []string{"h0", "h1", "h2", "h3"}, setHashes(vm))
}

func TestSimplifiedRunIsKeptWhenSwitchedOff(t *testing.T) {
	for _, down := range []bool{true, false} {
		vm, inputs := newSimplifiedModel(8)
		inputs.marks.headHash = "h4"
		// From the row h0 to h3 to the row h5 to h7, or back
		if down {
			vm.SetSelection(0)
			vm.ExpandNonStickyRange(1)
			vm.ExpandNonStickyRange(1)
		} else {
			vm.SetSelection(7)
			vm.ExpandNonStickyRange(-1)
			vm.ExpandNonStickyRange(-1)
		}
		before := selectedHashes(vm)

		// A refresh carries the selection over like this
		selected, anchor, mode := vm.GetSelectionRangeAndMode()
		vm.SetSimplifiedGraphLoad(false, nil)
		vm.SetSelectionRangeAndMode(selected, anchor, mode)

		assert.Equal(t, before, selectedHashes(vm))
	}
}

func TestListRendererWithRows(t *testing.T) {
	// Seven items, drawn as the rows a, b-d, e and f-g
	rows := spans([][2]int{{0, 0}, {1, 3}, {4, 4}, {5, 6}})
	items := []mystring{"a", "b", "c", "d", "e", "f", "g"}
	rowNames := []string{"a", "b-d", "e", "f-g"}
	renderer := &ListRenderer{
		list:    NewListViewModel(func() []mystring { return items }),
		getRows: func() []commitrows.Span { return rows },
		getDisplayStrings: func(startIdx int, endIdx int) [][]string {
			return lo.Map(rowNames[startIdx:endIdx], func(name string, _ int) []string { return []string{name} })
		},
		getNonModelItems: func() []*NonModelItem {
			return []*NonModelItem{{Index: 0, Content: "--- 1"}, {Index: 4, Content: "--- 2"}, {Index: 7, Content: "--- 3"}}
		},
	}

	assert.Equal(t, "--- 1\na\nb-d\n--- 2\ne\nf-g\n--- 3", renderer.renderLines(-1, -1))
	assert.Equal(t, "b-d\n--- 2\ne", renderer.renderLines(2, 5))

	viewIndices := []int{1, 2, 2, 2, 4, 5, 5, 7}
	convert := renderer.modelToViewIndexConverter()
	for modelIndex, viewIndex := range viewIndices {
		assert.Equal(t, viewIndex, renderer.ModelIndexToViewIndex(modelIndex), "model index %d", modelIndex)
		assert.Equal(t, viewIndex, convert(modelIndex), "model index %d", modelIndex)
	}
	for _, row := range rows {
		assert.Equal(t, row.Start, renderer.ViewIndexToModelIndex(renderer.ModelIndexToViewIndex(row.Start)))
	}
	// Headers give the row below them, and the end gives the end of the model
	for viewIndex, modelIndex := range []int{0, 0, 1, 4, 4, 5, 7, 7} {
		assert.Equal(t, modelIndex, renderer.ViewIndexToModelIndex(viewIndex), "view index %d", viewIndex)
	}
	assert.Equal(t, 7, strings.Count(renderer.renderLines(-1, -1), "\n")+1)
}

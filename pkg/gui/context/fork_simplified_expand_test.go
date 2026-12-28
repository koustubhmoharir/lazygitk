package context

import (
	"strconv"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// expandedModel is a model of seven commits whose rows below HEAD are expanded.
func expandedModel(t *testing.T) *LocalCommitsViewModel {
	t.Helper()
	vm, _ := newSimplifiedModel(7)
	vm.SetSelection(1)
	assert.True(t, vm.ExpandCursorRow())
	return vm
}

var (
	allExpanded  = [][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}, {6, 6}}
	allCollapsed = [][2]int{{0, 0}, {1, 6}}
)

func TestSimplifiedRightExpandsTheCursorRow(t *testing.T) {
	vm, _ := newSimplifiedModel(7)
	assert.False(t, vm.ExpandCursorRow(), "HEAD has a row of its own")

	vm.SetSelection(4) // any index of the row
	assert.True(t, vm.ExpandCursorRow())
	assert.Equal(t, spans(allExpanded), rowsOf(vm))
	assert.Equal(t, 1, vm.GetSelectedLineIdx(), "the newest commit of the row")
	assert.False(t, vm.ExpandCursorRow())

	// The set keeps its commits
	vm, _ = newSimplifiedModel(7)
	vm.SetSelection(1)
	vm.ToggleCommitSelection()
	assert.True(t, vm.ExpandCursorRow())
	assert.Equal(t, []string{"h1", "h2", "h3", "h4", "h5", "h6"}, setHashes(vm))
}

func TestSimplifiedRightWithinARun(t *testing.T) {
	scenarios := []struct {
		name         string
		from, change int
		cursor       int
		start, end   int
	}{
		{"moving down onto the row", 0, 1, 4, 0, 4},
		{"moving up onto the row", 5, -1, 1, 1, 5},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			vm, _ := newSimplifiedModel(7)
			vm.SetSimplifiedGraphLoad(true, []string{"h5"})
			vm.SetSelection(s.from)
			vm.ExpandNonStickyRange(s.change)

			assert.True(t, vm.ExpandCursorRow())

			start, end := vm.GetSelectionRange()
			assert.Equal(t, [2]int{s.start, s.end}, [2]int{start, end})
			assert.Equal(t, s.cursor, vm.GetSelectedLineIdx())
			assert.True(t, vm.IsSelectingRange())
			assert.Len(t, rowsOf(vm), 7)
		})
	}
}

func TestSimplifiedLeftCollapsesTheSequence(t *testing.T) {
	vm, _ := newSimplifiedModel(7)
	assert.False(t, vm.CollapseCursorSequence(), "HEAD is in no sequence")
	vm.SetSelection(1)
	assert.False(t, vm.CollapseCursorSequence(), "nothing is expanded")

	vm = expandedModel(t)
	vm.SetSelection(3)
	assert.True(t, vm.CollapseCursorSequence())
	assert.Equal(t, spans(allCollapsed), rowsOf(vm))
	assert.Equal(t, 1, vm.GetSelectedLineIdx())
	assert.False(t, vm.CanCollapseCursorSequence())
}

func TestSimplifiedLeftKeepsSelectedCommits(t *testing.T) {
	partly := [][2]int{{0, 0}, {1, 2}, {3, 3}, {4, 6}}
	for cursor, rowStart := range map[int]int{3: 3, 5: 4} {
		vm := expandedModel(t)
		vm.SelectCommitHashes([]string{"h3"})
		vm.SetSelection(cursor)

		assert.True(t, vm.CollapseCursorSequence())

		assert.Equal(t, spans(partly), rowsOf(vm))
		assert.Equal(t, rowStart, vm.GetSelectedLineIdx())
		assert.Equal(t, []string{"h3"}, setHashes(vm))
		assert.False(t, vm.CollapseCursorSequence(), "only the selected commit is expanded")
	}

	vm := expandedModel(t)
	vm.SetSelection(2)
	vm.ExpandNonStickyRange(1)
	assert.True(t, vm.CollapseCursorSequence())
	assert.Equal(t, spans([][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 6}}), rowsOf(vm))
	start, end := vm.GetSelectionRange()
	assert.Equal(t, [2]int{2, 3}, [2]int{start, end})
	assert.Equal(t, 3, vm.GetSelectedLineIdx())
}

func TestSimplifiedLeftOnAWhollySelectedSequence(t *testing.T) {
	whole := []string{"h1", "h2", "h3", "h4", "h5", "h6"}

	vm := expandedModel(t)
	vm.SelectCommitHashes(whole)
	vm.SetSelection(3)
	assert.True(t, vm.CollapseCursorSequence())
	assert.Equal(t, spans(allCollapsed), rowsOf(vm))
	assert.Equal(t, whole, setHashes(vm))

	// By a run alone
	vm = expandedModel(t)
	vm.SetSelectionRangeAndMode(6, 1, traits.RangeSelectModeSticky)
	assert.True(t, vm.CollapseCursorSequence())
	assert.Equal(t, spans(allCollapsed), rowsOf(vm))
	start, end := vm.GetSelectionRange()
	assert.Equal(t, [2]int{1, 6}, [2]int{start, end})

	// By the set and a run together: the run joins the set, and the sequence is one row
	for name, run := range map[string][2]int{
		"run that ends inside the sequence": {2, 0},
		"run that holds the whole sequence": {6, 1},
		"run of one commit":                 {3, 3},
	} {
		vm = expandedModel(t)
		vm.SelectCommitHashes(whole)
		vm.ListViewModel.SetSelectionRangeAndMode(run[0], run[1], traits.RangeSelectModeSticky)
		assert.True(t, vm.CollapseCursorSequence(), name)
		assert.Equal(t, spans(allCollapsed), rowsOf(vm), name)
		assert.False(t, vm.IsSelectingRange(), name)
		assert.Subset(t, setHashes(vm), whole, name)
	}
}

// Left is offered for a sequence that the set and a run hold between them, whether or
// not its commits were expanded.
func TestSimplifiedLeftWithTheSetAndARunHoldingASequence(t *testing.T) {
	for _, expanded := range []bool{true, false} {
		vm, _ := newSimplifiedModel(7)
		if expanded {
			vm = expandedModel(t)
			vm.SetSelection(1)
			vm.ToggleCommitSelection()
			vm.MoveSelectedLine(1)
		} else {
			rowsOf(vm)
			vm.SelectCommitHashes([]string{"h1"})
			rowsOf(vm)
			vm.SetSelection(2)
		}
		vm.ExpandNonStickyRange(4)
		rowsOf(vm)

		assert.True(t, vm.CollapseCursorSequence(), "expanded: %v", expanded)

		assert.Equal(t, spans(allCollapsed), rowsOf(vm))
		assert.False(t, vm.IsSelectingRange())
		assert.Len(t, setHashes(vm), 6)
	}
}

// Left on a commit of a sequence that the set holds only part of keeps the run.
func TestSimplifiedLeftKeepsARunThatDoesNotCompleteTheSequence(t *testing.T) {
	vm := expandedModel(t)
	vm.SelectCommitHashes([]string{"h1"})
	vm.ListViewModel.SetSelectionRangeAndMode(4, 3, traits.RangeSelectModeSticky)
	assert.True(t, vm.CollapseCursorSequence())
	assert.True(t, vm.IsSelectingRange())
	assert.Equal(t, []string{"h1"}, setHashes(vm))
}

func TestSimplifiedSwitchingOnEndsARunNextToASet(t *testing.T) {
	vm, _ := newUnloadedSimplifiedModel(9)
	vm.ToggleSimplifiedGraph()
	vm.SelectCommitHashes([]string{"h3"})
	vm.ListViewModel.SetSelection(5)
	vm.ListViewModel.ExpandNonStickyRange(1)

	vm.ToggleSimplifiedGraph()

	assert.False(t, vm.IsSelectingRange())
	assert.Equal(t, []string{"h3", "h5", "h6"}, setHashes(vm))
}

// Selecting and clearing don't collapse: the boundary that only the edge of the set made
// stays until Left.
func TestSimplifiedBoundariesStayUntilLeft(t *testing.T) {
	vm, _ := newSimplifiedModel(8)
	vm.SetSimplifiedGraphLoad(true, []string{"h4"})
	vm.SetSelection(1)
	vm.ToggleCommitSelection()
	// The tag that kept h4 on its own row is removed
	vm.SetSimplifiedGraphLoad(true, nil)
	split := spans([][2]int{{0, 0}, {1, 3}, {4, 7}})
	assert.Equal(t, split, rowsOf(vm))

	vm.ToggleCommitSelection()
	assert.Equal(t, split, rowsOf(vm))
	vm.ToggleCommitSelection()
	vm.ClearMultiSelection()
	assert.Equal(t, split, rowsOf(vm))

	assert.True(t, vm.CanCollapseCursorSequence())
	assert.True(t, vm.CollapseCursorSequence())
	assert.Equal(t, spans([][2]int{{0, 0}, {1, 7}}), rowsOf(vm))
	assert.False(t, vm.CanCollapseCursorSequence())
}

func TestSimplifiedSwitchingForgetsBoundaries(t *testing.T) {
	for _, toggles := range []int{1, 2} {
		vm, _ := newSimplifiedModel(8)
		rowsOf(vm) // the graph is on screen before the selection is made
		vm.SelectCommitHashes([]string{"h3"})
		rowsOf(vm)
		vm.ClearMultiSelection()
		assert.Len(t, rowsOf(vm), 4)

		for range toggles {
			vm.ToggleSimplifiedGraph()
		}
		if !vm.GetSimplifiedGraph() {
			assert.Empty(t, vm.simplified.boundaries)
			continue
		}
		vm.SetSimplifiedGraphLoad(true, nil)
		assert.Equal(t, spans([][2]int{{0, 0}, {1, 7}}), rowsOf(vm))
	}
}

// Telling whether Left has something to do takes time in proportion to the sequence.
func TestSimplifiedLeftOnALongSequenceIsQuick(t *testing.T) {
	const count = 100_000
	vm, inputs := newSimplifiedModel(5)
	ids := lo.Times(count, strconv.Itoa)
	inputs.commits = timedHistory(ids...)
	inputs.marks.headHash = "0"
	vm.SetSelection(1)
	vm.ExpandCursorRow()
	vm.ExpandNonStickyRange(count - 3)
	rowsOf(vm)

	start := time.Now()
	vm.CanCollapseCursorSequence()

	// Quadratic in the sequence, this took seconds
	assert.Less(t, time.Since(start), time.Second)
}

// timedHistory is a linear history whose commits have distinct author timestamps.
func timedHistory(hashes ...string) []*models.Commit {
	pool := &utils.StringPool{}
	return lo.Map(hashes, func(hash string, i int) *models.Commit {
		parent := "root"
		if i+1 < len(hashes) {
			parent = hashes[i+1]
		}
		return models.NewCommit(pool, models.NewCommitOpts{
			Hash: hash, Parents: []string{parent}, UnixTimestamp: int64(100 - i),
		})
	})
}

func TestSimplifiedExpansionSurvivesRewriting(t *testing.T) {
	original := []string{"h0", "h1", "h2", "h3", "h4", "h5", "h6"}
	vm, inputs := newSimplifiedModel(7)
	inputs.commits = timedHistory(original...)
	vm.SetSelection(1)
	assert.True(t, vm.ExpandCursorRow())

	// A reword of h3 rewrites it and the commits above it
	rewritten := []string{"n0", "n1", "n2", "n3", "h4", "h5", "h6"}
	inputs.commits = timedHistory(rewritten...)
	inputs.marks.headHash = "n0"
	assert.Equal(t, spans(allExpanded), rowsOf(vm))
	assert.ElementsMatch(t, rewritten[1:], lo.Keys(vm.simplified.expanded))

	// A scoped list leaves commits out for a while
	inputs.commits = timedHistory(rewritten...)[4:]
	assert.Len(t, rowsOf(vm), 3)
	inputs.commits = timedHistory(rewritten...)
	assert.Equal(t, spans(allExpanded), rowsOf(vm))

	// A filtered list has no rows. A rewrite behind it is found when it is removed.
	inputs.commits = timedHistory(rewritten...)[2:4]
	inputs.filtered = true
	assert.Nil(t, rowsOf(vm))
	inputs.filtered = false
	inputs.commits = timedHistory("m0", "m1", "m2", "n3", "h4", "h5", "h6")
	inputs.marks.headHash = "m0"
	assert.Equal(t, spans(allExpanded), rowsOf(vm))

	// A new commit with no expanded commit's timestamp is collapsed as usual
	vm, inputs = newSimplifiedModel(7)
	inputs.commits = timedHistory(original...)
	assert.Equal(t, spans(allCollapsed), rowsOf(vm))
	inputs.commits = timedHistory("n0", "n1", "n2", "n3", "h4", "h5", "h6")
	inputs.marks.headHash = "n0"
	assert.Equal(t, spans(allCollapsed), rowsOf(vm))
	assert.Empty(t, vm.simplified.expanded)
}

func TestSimplifiedGoingToAHiddenCommit(t *testing.T) {
	vm, _ := newSimplifiedModel(7)
	context := &LocalCommitsContext{LocalCommitsViewModel: vm}

	assert.True(t, context.RestoreCursorByHash("h4"))
	assert.Equal(t, spans(allCollapsed), rowsOf(vm))
	assert.Equal(t, 1, vm.GetSelectedLineIdx())

	assert.True(t, context.SelectCommitByHash("h4"))
	assert.Equal(t, spans(allExpanded), rowsOf(vm))
	assert.Equal(t, 4, vm.GetSelectedLineIdx())
	assert.False(t, context.SelectCommitByHash("absent"))
}

func TestSimplifiedSearchMatchesHiddenCommits(t *testing.T) {
	vm, inputs := newSimplifiedModel(7)
	vm.SetSimplifiedGraphLoad(true, []string{"h4"})
	inputs.commits = linearHistory(7)
	for _, i := range []int{1, 3, 5} {
		inputs.commits[i].Name = "match"
	}
	context := &LocalCommitsContext{LocalCommitsViewModel: vm}
	context.ListContextTrait = &ListContextTrait{ListRenderer: ListRenderer{
		list: vm, getRows: vm.simplifiedRows, columnPositions: []int{0, 2, 11},
	}}
	position := func(y int, hidden bool) gocui.SearchPosition {
		return gocui.SearchPosition{XStart: 2, XEnd: 10, Y: y, Hidden: hidden}
	}

	// Rows {0}, {1..3}, {4}, {5..6}
	assert.Equal(t,
		[]gocui.SearchPosition{position(1, true), position(1, true), position(3, true)},
		context.ModelSearchResults("match", false))
	assert.Len(t, rowsOf(vm), 4, "searching expands nothing")

	// Going to the second match expands its row only, and the matches keep their order
	vm.selectCommitExpanded(3)
	assert.Equal(t,
		[]gocui.SearchPosition{position(1, false), position(3, false), position(5, true)},
		context.ModelSearchResults("match", false))
	assert.Len(t, rowsOf(vm), 6)
}

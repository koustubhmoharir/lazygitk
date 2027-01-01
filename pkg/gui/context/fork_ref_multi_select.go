package context

import (
	"maps"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/samber/lo"
)

// Fork: multi-select mode in Branches, Remote branches and Tags. As in Commits
// (fork_commit_multi_select.go), Space builds an explicit set, a Shift run joins it when
// the cursor next moves, and the cursor moves without changing the set. Unlike the commit
// set, the ref set is kept by full ref name, and it has none of the commit lists' parts:
// no pending rebase rows, notices or simplified graph. Space and Escape are in
// controllers/fork_ref_multi_select.go, and the set is drawn by syncRefSet below.
//
// Each list's view model is a refListViewModel, which is passed to the list renderer, so
// that the cursor entry points the controllers use are the set's. A detached HEAD row has
// no ref name, so it never joins the set.

// refItem is a row of a ref list. Its full ref name keys the set.
type refItem interface {
	HasID
	FullRefName() string
}

// refSet is the explicit set of a ref list and the run in progress, and what the view last
// drew of the list. The methods take the list's cursor, so that the view model decides which
// one to pass.
type refSet[T refItem] struct {
	// names holds the full ref names of the set. A name stays until the user removes it or a
	// refresh finds that the list no longer has it (see pruneTo).
	names map[string]bool
	// drawn is the whole unfiltered list that the view last synchronised with, and drawnRun the
	// names of the run at that time. When a refresh has replaced the list since, the run is the
	// one with these names, whatever rows its indices cover now; see syncRun.
	drawn    []T
	drawnRun []string
	// subtitleBase is the view's own subtitle, which the count replaces while the set is held.
	subtitleBase string
	subtitled    bool
}

// hasRefSet reports whether the explicit set holds any ref. A run alone does not make a set.
func (self *refSet[T]) hasRefSet() bool {
	return len(self.names) > 0
}

// multiSelectActive reports whether the list is in multi-select mode: a set is held, or a run is
// in progress.
func (self *refSet[T]) multiSelectActive(list *ListViewModel[T]) bool {
	return self.hasRefSet() || (list != nil && list.IsSelectingRange())
}

// areMultipleItemsSelected overrides the cursor's answer, which knows only about a run, so that
// single-item checks refuse a set rather than act on the cursor's row.
func (self *refSet[T]) areMultipleItemsSelected(list *ListViewModel[T]) bool {
	return self.hasRefSet() || (list != nil && list.AreMultipleItemsSelected())
}

// selectedNames returns the names that the selection covers: the set, including the members the
// list does not show, and the run in progress. Each name is in the result once.
func (self *refSet[T]) selectedNames(list *ListViewModel[T]) map[string]bool {
	names := map[string]bool{}
	if !self.multiSelectActive(list) {
		return names
	}
	maps.Copy(names, self.names)
	for _, item := range self.runItems(list) {
		names[item.FullRefName()] = true
	}
	return names
}

// selectedRefNames returns the names of selectedNames, sorted.
func (self *refSet[T]) selectedRefNames(list *ListViewModel[T]) []string {
	return slices.Sorted(maps.Keys(self.selectedNames(list)))
}

// refSelectionCounts returns how many refs the selection covers, and how many of them the list
// does not show. Both are zero in single-select mode.
func (self *refSet[T]) refSelectionCounts(list *ListViewModel[T]) (selected int, notShown int) {
	var items []T
	if list != nil {
		items = list.GetItems()
	}
	return len(self.selectedNames(list)), len(self.namesNotIn(items))
}

// namesNotIn returns the names of the set that items do not include, sorted.
func (self *refSet[T]) namesNotIn(items []T) []string {
	present := make(map[string]bool, len(items))
	for _, item := range items {
		present[item.FullRefName()] = true
	}
	absent := []string{}
	for name := range self.names {
		if !present[name] {
			absent = append(absent, name)
		}
	}
	slices.Sort(absent)
	return absent
}

// pruneTo drops the names that items, the whole unfiltered list, no longer has: the user deleted
// or renamed them, or a fetch pruned them. Nothing else changes, and the drop is silent.
func (self *refSet[T]) pruneTo(items []T) {
	for _, name := range self.namesNotIn(items) {
		delete(self.names, name)
	}
}

// clearRefSet empties the set and cancels the run in progress without adding the run to the set.
// This is what Escape does, and t c.
func (self *refSet[T]) clearRefSet(list *ListViewModel[T]) {
	self.names = nil
	if list != nil {
		list.CancelRangeSelect()
	}
}

// toggleRefSelection is Space. With a run in progress it toggles the whole run and ends it;
// otherwise it toggles the cursor's row.
func (self *refSet[T]) toggleRefSelection(list *ListViewModel[T]) {
	if list == nil {
		return
	}
	if list.IsSelectingRange() {
		self.toggleItems(self.runItems(list))
		list.CancelRangeSelect()
		return
	}
	items, _, _ := list.GetSelectedItems()
	self.toggleItems(items)
}

// toggleItems removes the items from the set when all of them are in it already, and adds them
// otherwise.
func (self *refSet[T]) toggleItems(items []T) {
	items = selectableRefs(items)
	if len(items) == 0 {
		return
	}
	if lo.EveryBy(items, func(item T) bool { return self.names[item.FullRefName()] }) {
		for _, item := range items {
			delete(self.names, item.FullRefName())
		}
		return
	}
	self.addToSet(items)
}

// addToSet adds the items that can be in the set to it.
func (self *refSet[T]) addToSet(items []T) {
	for _, item := range selectableRefs(items) {
		if self.names == nil {
			self.names = map[string]bool{}
		}
		self.names[item.FullRefName()] = true
	}
}

// IsRefFullName reports whether name is a full ref name. A detached HEAD row is named by its
// commit, not by a ref, so it is not.
func IsRefFullName(name string) bool {
	return strings.HasPrefix(name, "refs/")
}

// selectableRefs returns the items that name a ref: all of them but a detached HEAD.
func selectableRefs[T refItem](items []T) []T {
	return lo.Filter(items, func(item T, _ int) bool { return IsRefFullName(item.FullRefName()) })
}

// endRun ends the run in progress, if there is one, and its items join the set. When all, the
// whole unfiltered list, was replaced after the run was last drawn, the items that were drawn
// join, and not the ones that a refresh moved to their rows. Names that are gone are left out.
func (self *refSet[T]) endRun(list *ListViewModel[T], all []T) {
	if list == nil || !list.IsSelectingRange() {
		return
	}
	if self.drawn == nil || sameRefList(all, self.drawn) {
		self.addToSet(self.runItems(list))
	} else {
		self.addToSet(lo.Filter(all, func(item T, _ int) bool {
			return slices.Contains(self.drawnRun, item.FullRefName())
		}))
	}
	list.CancelRangeSelect()
}

// runItems returns the items of the run in progress, in list order, by the current indices of
// the run. It returns nil when no run is in progress.
func (self *refSet[T]) runItems(list *ListViewModel[T]) []T {
	if list == nil || !list.IsSelectingRange() {
		return nil
	}
	items := list.GetItems()
	start, end := list.GetSelectionRange()
	if start < 0 || start >= len(items) {
		return nil
	}
	end = min(end, len(items)-1)
	return items[start : end+1]
}

// syncRun keeps the run in progress on the refs the user selected when a refresh has replaced
// all, the whole unfiltered list. A run whose rows still show the same refs goes on. Otherwise,
// as after deleting its refs, it ends: those of its refs that still exist join the set, and the
// cursor goes to the run's first row unless it is still on one of those refs. It runs on the UI thread, from syncRefSet, after the filter was
// applied to the new list, and then remembers the list and the run as the view draws them.
func (self *refSet[T]) syncRun(list *ListViewModel[T], all []T) {
	if list.IsSelectingRange() && self.drawn != nil && !sameRefList(all, self.drawn) &&
		!slices.Equal(refNames(self.runItems(list)), self.drawnRun) {
		start, _ := list.GetSelectionRange()
		cursor := list.GetSelectedLineIdx()
		if items := list.GetItems(); cursor >= 0 && cursor < len(items) &&
			slices.Contains(self.drawnRun, items[cursor].FullRefName()) {
			start = cursor
		}
		self.endRun(list, all)
		list.SetSelection(start)
	}
	self.drawn = all
	self.drawnRun = refNames(self.runItems(list))
}

// getSelectedItems returns the items that the selection covers. In multi-select mode that is the
// set and the run, in the order of all, the whole unfiltered list, so that a command acts on the
// members a filter hides too. The indices are of the first and the last selected row that the
// list shows, or -1 when it shows none. Otherwise it is the list's own selection.
func (self *refSet[T]) getSelectedItems(list *ListViewModel[T], all []T) ([]T, int, int) {
	if list == nil {
		return nil, -1, -1
	}
	if !self.multiSelectActive(list) {
		return list.GetSelectedItems()
	}
	names := self.selectedNames(list)
	selected := lo.Filter(all, func(item T, _ int) bool { return names[item.FullRefName()] })
	first, last := -1, -1
	for i, item := range list.GetItems() {
		if names[item.FullRefName()] {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	return selected, first, last
}

// The methods below are the entry points that end a run. A move within a sticky range keeps it,
// as upstream does, so only a non-sticky run ends on a plain move.

func (self *refSet[T]) moveSelectedLine(list *ListViewModel[T], all []T, change int) {
	if list == nil {
		return
	}
	if _, _, mode := list.GetSelectionRangeAndMode(); mode == traits.RangeSelectModeNonSticky {
		self.endRun(list, all)
	}
	list.MoveSelectedLine(change)
}

func (self *refSet[T]) setSelection(list *ListViewModel[T], all []T, value int) {
	if list == nil {
		return
	}
	self.endRun(list, all)
	list.SetSelection(value)
}

func (self *refSet[T]) collapseRangeSelectionToTop(list *ListViewModel[T], all []T) {
	if list == nil {
		return
	}
	start, _ := list.GetSelectionRange()
	self.setSelection(list, all, start)
}

// toggleStickyRange ends a run when one is in progress, as upstream does, and starts a sticky
// range otherwise. Turning it off adds the range to the set.
func (self *refSet[T]) toggleStickyRange(list *ListViewModel[T], all []T) {
	if list == nil {
		return
	}
	if list.IsSelectingRange() {
		self.endRun(list, all)
		return
	}
	list.ToggleStickyRange()
}

// refListViewModel is the view model of a ref list: the filtered list with the explicit set. It
// embeds the list's own view model, so the set's entry points shadow the cursor's, and the list
// renderer is given this view model, so that GetList gives them.
type refListViewModel[T refItem] struct {
	*FilteredListViewModel[T]
	refSet[T]
}

func newRefListViewModel[T refItem](getList func() []T, getFilterFields func(T) []string) *refListViewModel[T] {
	return &refListViewModel[T]{FilteredListViewModel: NewFilteredListViewModel(getList, getFilterFields)}
}

// allRefs returns the whole unfiltered list.
func (self *refListViewModel[T]) allRefs() []T {
	return self.FilteredList.getList()
}

func (self *refListViewModel[T]) GetSelectedItems() ([]T, int, int) {
	return self.refSet.getSelectedItems(self.ListViewModel, self.allRefs())
}

func (self *refListViewModel[T]) GetSelectedItemIds() ([]string, int, int) {
	items, first, last := self.GetSelectedItems()
	ids := lo.Map(items, func(item T, _ int) string { return item.ID() })
	return ids, first, last
}

func (self *refListViewModel[T]) AreMultipleItemsSelected() bool {
	return self.refSet.areMultipleItemsSelected(self.ListViewModel)
}

func (self *refListViewModel[T]) MultiSelectActive() bool {
	return self.refSet.multiSelectActive(self.ListViewModel)
}

// HasRefSet reports whether the explicit set holds any ref; see RefSetHolder.
func (self *refListViewModel[T]) HasRefSet() bool {
	return self.refSet.hasRefSet()
}

// SelectedRefNames returns the full names of the selection, sorted; see RefSetHolder.
func (self *refListViewModel[T]) SelectedRefNames() []string {
	return self.refSet.selectedRefNames(self.ListViewModel)
}

// RefSelectionCounts returns how many refs the selection covers, and how many the list does not
// show; see RefSetHolder.
func (self *refListViewModel[T]) RefSelectionCounts() (int, int) {
	return self.refSet.refSelectionCounts(self.ListViewModel)
}

// ToggleRefSelection is Space; see RefSetHolder.
func (self *refListViewModel[T]) ToggleRefSelection() {
	self.refSet.toggleRefSelection(self.ListViewModel)
}

// ClearRefSelection is t c and Escape; see RefSetHolder.
func (self *refListViewModel[T]) ClearRefSelection() {
	self.refSet.clearRefSet(self.ListViewModel)
}

// PruneRefSet drops the set's names that the unfiltered list no longer has; see RefSetHolder.
func (self *refListViewModel[T]) PruneRefSet() {
	self.refSet.pruneTo(self.allRefs())
}

// DropRun cancels the run in progress without adding it to the set; see RefSetHolder.
func (self *refListViewModel[T]) DropRun() {
	self.ListViewModel.CancelRangeSelect()
}

// ClearFilter ends a run before the filter is removed. The run's indices are into the filtered
// list, which the clearing changes, so the run must join the set while they still hold.
func (self *refListViewModel[T]) ClearFilter() {
	self.refSet.endRun(self.ListViewModel, self.allRefs())
	self.FilteredListViewModel.ClearFilter()
}

func (self *refListViewModel[T]) MoveSelectedLine(change int) {
	self.refSet.moveSelectedLine(self.ListViewModel, self.allRefs(), change)
}

func (self *refListViewModel[T]) SetSelection(value int) {
	self.refSet.setSelection(self.ListViewModel, self.allRefs(), value)
}

func (self *refListViewModel[T]) CancelRangeSelect() {
	self.refSet.endRun(self.ListViewModel, self.allRefs())
}

func (self *refListViewModel[T]) CollapseRangeSelectionToTop() {
	self.refSet.collapseRangeSelectionToTop(self.ListViewModel, self.allRefs())
}

func (self *refListViewModel[T]) ToggleStickyRange() {
	self.refSet.toggleStickyRange(self.ListViewModel, self.allRefs())
}

// refSetState returns the set, the cursor of the list and the whole unfiltered list, for
// syncRefSet.
func (self *refListViewModel[T]) refSetState() (*refSet[T], *ListViewModel[T], []T) {
	return &self.refSet, self.ListViewModel, self.allRefs()
}

// RefSetHolder is a ref list that can hold a multi-select set. The controllers reach the set
// through it, so that Branches, Remote branches and Tags share their checks.
type RefSetHolder interface {
	HasRefSet() bool
	MultiSelectActive() bool
	SelectedRefNames() []string
	RefSelectionCounts() (selected int, notShown int)
	ToggleRefSelection()
	ClearRefSelection()
	PruneRefSet()
	DropRun()
	IsSelectingRange() bool
	IsFiltering() bool
}

// refSetView is a ref list context that draws its set.
type refSetView[T refItem] interface {
	GetView() *gocui.View
	GetItems() []T
	TotalContentHeight() int
	modelToViewIndexConverter() func(int) int
	ColumnPositions() []int
	refSetState() (*refSet[T], *ListViewModel[T], []T)
	// nameColumn is the column of the list's rows that holds the name; see the presentation's
	// name column functions.
	nameColumn() int
}

// syncRefSet brings the view of a ref list in line with its set: the blocks of the rows that are
// selected, which leave the highlight to the cursor's row, and the subtitle. It runs whenever the
// list is focused, moved or rendered, including when only the visible lines are rendered again
// (afterViewportRefresh), since the name's column comes from the last render.
func syncRefSet[T refItem](ctx refSetView[T], tr *i18n.TranslationSet) {
	set, list, all := ctx.refSetState()
	set.syncRun(list, all)
	items := ctx.GetItems()
	view := ctx.GetView()
	set.syncSubtitle(view, list, tr)
	if !set.multiSelectActive(list) || len(items) == 0 {
		view.HighlightCursorOnly = false
		view.SetLineBlocks(nil, gocui.ColumnRange{})
		return
	}

	convert := ctx.modelToViewIndexConverter()
	lines := make([]bool, ctx.TotalContentHeight())
	selected := set.selectedNames(list)
	for i, item := range items {
		if selected[item.FullRefName()] {
			lines[convert(i)] = true
		}
	}
	view.HighlightCursorOnly = true
	view.SetLineBlocks(lines, columnBlock(ctx.ColumnPositions(), ctx.nameColumn()))
}

// syncSubtitle shows the set's count while the set is held, and the view's own subtitle
// otherwise. The view's own subtitle is kept, so that the count does not lose it.
func (self *refSet[T]) syncSubtitle(view *gocui.View, list *ListViewModel[T], tr *i18n.TranslationSet) {
	if !self.hasRefSet() {
		if self.subtitled {
			view.Subtitle = self.subtitleBase
			self.subtitled = false
		}
		return
	}
	if !self.subtitled {
		self.subtitleBase = view.Subtitle
		self.subtitled = true
	}
	selected, notShown := self.refSelectionCounts(list)
	view.Subtitle = selectionSubtitle(selected, notShown, tr)
}

// sameRefList reports whether a and b are the same list, not merely equal lists: a refresh
// replaces the list with a new one.
func sameRefList[T any](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	return len(a) == 0 || &a[0] == &b[0]
}

// refNames returns the full ref names of the items, in their order.
func refNames[T refItem](items []T) []string {
	return lo.Map(items, func(item T, _ int) string { return item.FullRefName() })
}

package context

import (
	"slices"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/commitrows"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
)

// Fork: the simplified commit graph of the Commits pane shows each sequence of
// uninteresting commits as one row. The commit model and every cursor and selection
// index stay model indexes; only the view's lines and the cursor's steps skip the
// hidden commits (see fork_list_rows.go and traits/fork_row_spans.go).
//
// The rows are worked out lazily and cached, on the UI thread. They depend on the
// commit list, on what is interesting, on the expanded commits, on the boundaries that
// an earlier selection left, and on the explicit set, which a row never holds only part
// of. They never depend on the run in progress, which covers whole rows because of them.

// simplifiedGraphInputs is what the rows depend on outside the view model.
type simplifiedGraphInputs struct {
	commits []*models.Commit
	marks   simplifiedGraphMarks
	// filtered is set for a path or author filter, whose log has no graph
	filtered bool
}

// simplifiedGraphMarks is what makes commits interesting without a new list being
// loaded. It is compared to tell whether that changed; a refresh replaces bisectInfo.
type simplifiedGraphMarks struct {
	headHash   string
	bisectInfo *git_commands.BisectInfo
	markedBase string
	diffName   string
}

type simplifiedGraph struct {
	inputs func() simplifiedGraphInputs

	// enabled says whether the next load is for the simplified graph
	enabled bool
	// loaded says whether the list on screen was loaded for it. The rows follow this,
	// not enabled, so that they always match the list that is shown.
	loaded bool
	// loadedInteresting holds what the load found to be interesting: where the branches
	// and tags pointed, and the commit that was compared.
	loadedInteresting map[string]bool
	// expanded holds the commits that have rows of their own although they are part of
	// a sequence, by hash, so that it lasts across refreshes.
	expanded map[string]bool
	// boundaries holds the commits that started a row where only the edge of the set
	// separated it from the one above, by hash. They stay when the set changes, so that
	// selecting and clearing don't collapse anything; Left forgets them.
	boundaries map[string]bool
	// expandSelection is set from switching on until the rows are first worked out,
	// which is when the selected commits join expanded.
	expandSelection bool

	// The cache, and what it was worked out from
	stale       bool
	commits     []*models.Commit
	sequences   []commitrows.Span
	setVersion  int
	marks       simplifiedGraphMarks
	rows        []commitrows.Span
	rowCommits  []*models.Commit
	generation  int
	renderedGen int
}

func (self *LocalCommitsViewModel) initSimplifiedGraph(c *ContextCommon) {
	self.simplified = simplifiedGraph{
		inputs: func() simplifiedGraphInputs {
			model := c.Model()
			modes := c.Modes()
			return simplifiedGraphInputs{
				commits: model.Commits,
				marks: simplifiedGraphMarks{
					headHash:   model.HeadCommitHash,
					bisectInfo: model.BisectInfo,
					markedBase: modes.MarkedBaseCommit.GetHash(),
					diffName:   modes.Diffing.Ref,
				},
				filtered: model.CommitsWereFilteredAtLastRefresh,
			}
		},
	}
	if c.UserConfig().Git.Log.SimplifiedGraph {
		self.ToggleSimplifiedGraph()
	}
	self.ListViewModel.SetRowSpans(self)
}

func (self *LocalCommitsViewModel) GetSimplifiedGraph() bool {
	return self.simplified.enabled
}

// ToggleSimplifiedGraph switches the simplified graph for the next load of the commits.
func (self *LocalCommitsViewModel) ToggleSimplifiedGraph() {
	self.simplified.enabled = !self.simplified.enabled
	self.simplified.boundaries = nil
	if self.simplified.enabled {
		// The new list has another order, so a run next to a set joins it while its
		// commits are still the ones shown
		if self.HasCommitSet() {
			self.endRun(self.ListViewModel)
		}
		self.simplified.expanded = nil
		self.simplified.expandSelection = true
	}
}

// SetSimplifiedGraphLoad says how the commit list that was just published was loaded,
// and which commits the load found to be interesting.
func (self *LocalCommitsViewModel) SetSimplifiedGraphLoad(simplified bool, interesting []string) {
	graph := &self.simplified
	graph.loaded = simplified
	graph.loadedInteresting = make(map[string]bool, len(interesting))
	for _, hash := range interesting {
		graph.loadedInteresting[hash] = true
	}
	graph.stale = true
}

func (self *LocalCommitsViewModel) expandCommits(hashes []string) {
	if self.simplified.expanded == nil {
		self.simplified.expanded = map[string]bool{}
	}
	for _, hash := range hashes {
		self.simplified.expanded[hash] = true
	}
	self.simplified.stale = true
}

// RowOf implements traits.RowSpans.
func (self *LocalCommitsViewModel) RowOf(index int) (int, int) {
	rows := self.simplifiedRows()
	if rows == nil || index < 0 || index >= len(self.simplified.commits) {
		return index, index
	}

	row := rows[commitrows.RowAt(rows, index)]
	return row.Start, row.End
}

// displayCommits returns the commits to draw, one for each line of the list.
func (self *LocalCommitsViewModel) displayCommits() []*models.Commit {
	if self.simplifiedRows() == nil {
		return self.getModel()
	}
	return self.simplified.rowCommits
}

// simplifiedRows returns the rows of the current commit list, or nil when the list is
// shown with a line for each commit.
func (self *LocalCommitsViewModel) simplifiedRows() []commitrows.Span {
	graph := &self.simplified
	if graph.inputs == nil || !graph.loaded {
		return nil
	}
	inputs := graph.inputs()
	if inputs.filtered {
		return nil
	}

	commits := inputs.commits
	sameList := graph.commits != nil && sameCommitList(graph.commits, commits)
	if !sameList {
		// graph.commits is the last list that had rows, which a filtered list never replaces
		self.carryExpandedOver(graph.commits, commits)
	}
	recompute := false
	if graph.stale || !sameList || graph.marks != inputs.marks {
		graph.sequences = commitrows.FindSequences(commits, self.interestingCommit(inputs.marks))
		recompute = true
	}
	if graph.expandSelection && len(commits) > 0 {
		graph.expandSelection = false
		self.expandSelectedCommits(commits)
		recompute = true
	}

	if !recompute && graph.setVersion == self.version {
		return graph.rows
	}

	graph.stale = false
	graph.commits = commits
	graph.setVersion = self.version
	graph.marks = inputs.marks

	workOutRows := func() []commitrows.Span {
		return commitrows.Rows(len(commits), graph.sequences,
			func(i int) bool { return self.multiSelect.hashes[commits[i].Hash()] },
			func(i int) bool { return graph.expanded[commits[i].Hash()] },
			func(i int) bool { return graph.boundaries[commits[i].Hash()] })
	}
	rows := workOutRows()
	if len(commits) > 0 && self.expandPartlyRangedRows(rows, commits) {
		// expandCommits marked the rows as stale, but they are worked out here
		graph.stale = false
		rows = workOutRows()
	}

	for _, i := range commitrows.Boundaries(rows, graph.sequences,
		func(i int) bool { return graph.expanded[commits[i].Hash()] }) {
		if graph.boundaries == nil {
			graph.boundaries = map[string]bool{}
		}
		graph.boundaries[commits[i].Hash()] = true
	}

	// The graph's pipes are cached by the identity of the list they are for, so the
	// commits to draw are only replaced when they differ
	if !sameList || graph.rows == nil || !slices.Equal(rows, graph.rows) {
		graph.rows = rows
		graph.rowCommits = make([]*models.Commit, len(rows))
		for i, row := range rows {
			commit := commits[row.Start]
			if row.End > row.Start {
				commit = commit.Collapsed(commits[row.End], row.End-row.Start+1)
			}
			graph.rowCommits[i] = commit
		}
		graph.generation++
	}

	return graph.rows
}

// interestingCommit reports the commits that always have rows of their own, besides
// those that commitrows finds from the history itself.
func (self *LocalCommitsViewModel) interestingCommit(marks simplifiedGraphMarks) func(*models.Commit) bool {
	return func(commit *models.Commit) bool {
		hash := commit.Hash()
		switch commit.Status {
		case models.StatusRebasing, models.StatusCherryPickingOrReverting, models.StatusConflicted:
			return true
		default:
		}

		if self.simplified.loadedInteresting[hash] || len(commit.Tags) > 0 ||
			hash == marks.headHash || hash == marks.markedBase || hash == marks.diffName {
			return true
		}

		bisect := marks.bisectInfo
		if bisect == nil || !bisect.Started() {
			return false
		}
		_, marked := bisect.Status(hash)
		return marked || hash == bisect.GetCurrentHash()
	}
}

// expandSelectedCommits gives the commits that are selected as the graph is switched
// on rows of their own, except in a sequence that is selected as a whole.
func (self *LocalCommitsViewModel) expandSelectedCommits(commits []*models.Commit) {
	runStart, runEnd := -1, -1
	if self.IsSelectingRange() {
		runStart, runEnd = self.RawSelectionRange()
	}
	selected := func(i int) bool {
		return (i >= runStart && i <= runEnd) || self.multiSelect.hashes[commits[i].Hash()]
	}

	var hashes []string
	for _, sequence := range self.simplified.sequences {
		for _, i := range commitrows.IndexesToKeepExpanded(sequence, selected) {
			hashes = append(hashes, commits[i].Hash())
		}
	}
	self.expandCommits(hashes)
}

// SetSelectionRangeAndMode is how code, rather than the user, sets a range: t l s, and a
// refresh restoring one. The user's own ranges cover whole rows; this one means exactly
// its commits, so the rows are worked out again, which expands those it only partly
// covers. That is not done here: during a refresh the new list is in the model before the
// graph has been told how it was loaded.
func (self *LocalCommitsViewModel) SetSelectionRangeAndMode(selectedIdx, rangeStartIdx int, mode traits.RangeSelectMode) {
	self.ListViewModel.SetSelectionRangeAndMode(selectedIdx, rangeStartIdx, mode)
	self.simplified.stale = true
}

// expandPartlyRangedRows gives the commits of the range rows of their own in a sequence
// where a row holds commits both in and outside the range, as can happen when code sets
// the range or when a refresh brings other rows. It reports whether it did.
func (self *LocalCommitsViewModel) expandPartlyRangedRows(rows []commitrows.Span, commits []*models.Commit) bool {
	if !self.IsSelectingRange() {
		return false
	}
	self.ClampSelection()
	start, end := self.RawSelectionRange()
	inRange := func(i int) bool { return i >= start && i <= end }

	var hashes []string
	for _, rangeEnd := range []int{start, end} {
		row := rows[commitrows.RowAt(rows, rangeEnd)]
		if row.Start >= start && row.End <= end {
			continue
		}
		// Only the commits of a sequence share a row
		sequence, _ := commitrows.SequenceAt(self.simplified.sequences, rangeEnd)
		for _, i := range commitrows.IndexesToKeepExpanded(sequence, inRange) {
			hashes = append(hashes, commits[i].Hash())
		}
	}
	if len(hashes) == 0 {
		return false
	}
	self.expandCommits(hashes)
	return true
}

// CursorOnCollapsedRow reports whether the cursor is on a row of several commits. A command
// for one commit must then not act on GetSelected, which is only the newest of them.
func (self *LocalCommitsViewModel) CursorOnCollapsedRow() bool {
	start, end := self.RowOf(self.GetSelectedLineIdx())
	return start < end
}

// GetSelectedUnlessCollapsed is GetSelected for what needs the one commit that the cursor
// shows: it is nil on a collapsed row.
func (self *LocalCommitsViewModel) GetSelectedUnlessCollapsed() *models.Commit {
	if self.CursorOnCollapsedRow() {
		return nil
	}
	return self.GetSelected()
}

// SelectionHidesCommits reports whether the cursor or the run covers a collapsed row, so
// that it holds commits that the list doesn't show one by one.
func (self *LocalCommitsViewModel) SelectionHidesCommits() bool {
	start, end := self.ListViewModel.GetSelectionRange()
	for i := max(start, 0); i <= end; i++ {
		if rowStart, rowEnd := self.RowOf(i); rowStart < rowEnd {
			return true
		}
	}
	return false
}

// render draws the list, and notes which rows are on screen.
func (self *LocalCommitsContext) render() {
	self.ListContextTrait.HandleRender()
	if self.simplified.renderedGen != self.simplified.generation {
		self.simplified.renderedGen = self.simplified.generation
		self.moveSearchMatches()
	}
}

// renderChangedRows draws the whole list again when its rows have changed since the
// last render, as they can when a cursor move ends a run. Focusing draws only the
// visible lines, and would leave the view's height and the lines past them stale.
func (self *LocalCommitsContext) renderChangedRows() {
	if self.simplifiedRows() != nil && self.simplified.renderedGen != self.simplified.generation {
		self.render()
	}
}

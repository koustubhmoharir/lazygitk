package context

import (
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/commitrows"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: search in Commits matches commits, not lines: a commit that a collapsed row of
// the simplified graph hides is a match too, and going to it expands the row. The view
// counts one match per commit (gocui's SearchCountsModelResults), with the graph on or
// off, so that the count doesn't depend on which rows are expanded.

// searchCommits returns a position for each commit that matches, and notes the commits.
func (self *LocalCommitsContext) searchCommits(searchStr string, caseSensitive bool) []gocui.SearchPosition {
	commits := self.GetCommits()
	positions := searchModelCommits(
		caseSensitive, commits, self.ColumnPositions(), self.modelToViewIndexConverter(), searchStr)

	self.searchMatches = nil
	if len(positions) == 0 {
		// No match, or nothing has been rendered yet
		return positions
	}
	matches := commitSearchMatcher(caseSensitive, searchStr)
	rows := self.simplifiedRows()
	for index, commit := range commits {
		if !matches(commit) {
			continue
		}
		if rows != nil {
			// A collapsed row shows none of its commits, not even the newest
			row := rows[commitrows.RowAt(rows, index)]
			positions[len(self.searchMatches)].Hidden = row.Start < row.End
		}
		self.searchMatches = append(self.searchMatches, commit)
	}
	return positions
}

// matchedCommit returns the index of the commit of the view's current match, or -1.
func (self *LocalCommitsContext) matchedCommit() int {
	match, _ := self.GetView().GetSearchStatus()
	if match < 0 || match >= len(self.searchMatches) {
		return -1
	}
	// A refresh may have replaced the list since the search
	return slices.Index(self.GetCommits(), self.searchMatches[match])
}

// OnSearchSelect goes to the current match. The view only knows the match's line, which
// a collapsed row shares between several commits.
func (self *LocalCommitsContext) OnSearchSelect(selectedLineIdx int) {
	if index := self.matchedCommit(); index >= 0 {
		self.selectCommitExpanded(index)
		self.renderChangedRows()
		selectedLineIdx = self.ModelIndexToViewIndex(index)
	}
	self.ListContextTrait.OnSearchSelect(selectedLineIdx)
	syncCommitSet(self, self.ListContextTrait.c.Tr)
}

// moveSearchMatches tells the view where the matches of a running search are after the
// rows have changed.
func (self *LocalCommitsContext) moveSearchMatches() {
	view := self.GetView()
	if !view.IsSearching() {
		return
	}
	// As SearchHelper does: an upper case letter makes the search case-sensitive
	searchStr := self.GetSearchString()
	caseSensitive := utils.ContainsUppercase(searchStr)
	if !caseSensitive {
		searchStr = strings.ToLower(searchStr)
	}
	view.UpdateSearchResultPositions(self.ModelSearchResults(searchStr, caseSensitive))
}

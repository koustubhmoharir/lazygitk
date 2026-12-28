package context

import (
	"fmt"
	"log"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/graph"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

type LocalCommitsContext struct {
	*LocalCommitsViewModel
	*ListContextTrait
	*SearchTrait

	dropIndicator *commitDropIndicator
	// Fork: the commits that the last search matched, one for each match
	searchMatches []*models.Commit
}

type commitDropIndicator struct {
	insertionIndex int
	moving         bool
}

var (
	_ types.IListContext           = (*LocalCommitsContext)(nil)
	_ types.DiffableContext        = (*LocalCommitsContext)(nil)
	_ types.ISearchableContext     = (*LocalCommitsContext)(nil)
	_ types.DiffMainViewContext    = (*LocalCommitsContext)(nil)
	_ types.PullRequestDiffContext = (*LocalCommitsContext)(nil)
)

func (self *LocalCommitsContext) GetDiffMainViewType() types.DiffMainViewType {
	return types.DiffMainViewTypePatchBuilding
}

// This panel shows the commits of the checked-out branch, and of the branches below it
// in a stack. PullRequestDiff looks for their pull request among those branches.
func (self *LocalCommitsContext) PullRequestDiff() types.PullRequestDiff {
	// Fork: the commits that the diff is of are not the selection with an explicit set.
	_, selectionStart, selectionEnd := self.diffedCommits()
	startIdx, endIdx := commitRangeShownInDiff(
		selectionStart, selectionEnd, self.GetSelectedLineIdx(), self.GetSelectedRefRangeForDiffFiles())
	model := self.ListContextTrait.c.Model()
	return pullRequestDiff(
		self.GetCommits(), startIdx, endIdx, model.CheckedOutBranch, model.Branches, model.PullRequestsMap)
}

// commitRangeShownInDiff returns the indices of the newest and the oldest of the commits
// whose combined diff a panel listing a branch's commits renders into the main view: the
// selected range where it has a range to diff, and the commit at the cursor otherwise.
// The panel hands the same selection to DiffHelper.GetUpdateTaskForRenderingCommitsDiff,
// so anything acting on the diff on screen acts on the commits that diff is of.
func commitRangeShownInDiff(
	selectionStart int, selectionEnd int, cursor int, refRange *types.RefRange,
) (int, int) {
	if refRange != nil {
		return selectionStart, selectionEnd
	}
	return cursor, cursor
}

// pullRequestDiff works out which branch's pull request would show the diff of the
// commits from startIdx to endIdx of a panel listing the commits of listedBranch, and
// which commit that diff starts after.
//
// That commit is the parent of the oldest of the commits. A pull request holds only the
// commits of its branch that are pushed, so a parent that isn't pushed is none of its
// own. A parent on the branch below in a stack isn't either, because the pull request
// was opened against that branch. The diff then starts where the pull request itself
// does, and an empty BaseHash says so.
func pullRequestDiff(
	allCommits []*models.Commit,
	startIdx int,
	endIdx int,
	listedBranch string,
	branches []*models.Branch,
	pullRequests map[string]*models.GithubPullRequest,
) types.PullRequestDiff {
	if listedBranch == "" || startIdx < 0 || endIdx >= len(allCommits) {
		return types.PullRequestDiff{}
	}

	links := newPullRequestLinks(allCommits, branches, pullRequests, listedBranch)
	branchAt := links.branchAt

	branch := branchAt(startIdx)
	diff := types.PullRequestDiff{
		Branch:        branch,
		SpansBranches: branchAt(endIdx) != branch,
		Commits:       allCommits[startIdx : endIdx+1],
	}

	oldest := allCommits[endIdx]
	if oldest.IsFirstCommit() {
		return diff
	}
	parentHash := oldest.Parents()[0]
	_, parentIdx, found := lo.FindIndexOf(allCommits, func(commit *models.Commit) bool {
		return commit.Hash() == parentHash
	})
	if found && allCommits[parentIdx].Status == models.StatusPushed && branchAt(parentIdx) == branch {
		diff.BaseHash = parentHash
	}
	return diff
}

// pullRequestLinks finds, for the loaded commits, the branch whose pull request holds a
// commit. It follows the parent links of the loaded commits, which are Git's facts; the row
// order is not used.
type pullRequestLinks struct {
	commits      []*models.Commit
	byHash       map[string]*models.Commit
	branches     []*models.Branch
	pullRequests map[string]*models.GithubPullRequest
	listedBranch string
}

func newPullRequestLinks(
	commits []*models.Commit,
	branches []*models.Branch,
	pullRequests map[string]*models.GithubPullRequest,
	listedBranch string,
) *pullRequestLinks {
	byHash := make(map[string]*models.Commit, len(commits))
	for _, commit := range commits {
		byHash[commit.Hash()] = commit
	}
	return &pullRequestLinks{
		commits:      commits,
		byHash:       byHash,
		branches:     branches,
		pullRequests: pullRequests,
		listedBranch: listedBranch,
	}
}

// branchAt returns the branch whose pull request holds the commit at idx. A commit that a
// main branch reaches is in no pull request. Otherwise the candidates are the branches with
// a pull request whose head is not merged and reaches the commit through parent links: the
// one with the fewest commits between its head and the commit holds it, and the first in the
// list wins a tie, so the checked-out branch wins over the others. Without a candidate, the
// listed branch holds the commit if it reaches it the same way; otherwise nothing does, and
// the result is "".
func (self *pullRequestLinks) branchAt(idx int) string {
	if idx < 0 || idx >= len(self.commits) {
		return ""
	}
	target := self.commits[idx]
	if target.Status == models.StatusMerged {
		return ""
	}

	best, bestDepth := "", -1
	for _, branch := range self.branches {
		if _, hasPullRequest := self.pullRequests[branch.Name]; !hasPullRequest || branch.CommitHash == "" {
			continue
		}
		if head, loaded := self.byHash[branch.CommitHash]; !loaded || head.Status == models.StatusMerged {
			continue
		}
		depth, reached := commitsBetween(self.byHash, branch.CommitHash, target.Hash())
		if reached && (bestDepth < 0 || depth < bestDepth) {
			best, bestDepth = branch.Name, depth
		}
	}
	if best != "" {
		return best
	}

	if self.listedBranch == "" {
		return ""
	}
	for _, branch := range self.branches {
		if branch.Name == self.listedBranch {
			if _, reached := commitsBetween(self.byHash, branch.CommitHash, target.Hash()); reached {
				return self.listedBranch
			}
			break
		}
	}
	return ""
}

// commitsBetween returns the number of parent links from head down to target, following
// only the loaded commits, and whether target is reached.
func commitsBetween(commits map[string]*models.Commit, head string, target string) (int, bool) {
	type visit struct {
		hash  string
		depth int
	}
	seen := map[string]bool{head: true}
	queue := []visit{{hash: head}}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if current.hash == target {
			return current.depth, true
		}
		commit, loaded := commits[current.hash]
		if !loaded {
			continue
		}
		for _, parent := range commit.Parents() {
			if !seen[parent] {
				seen[parent] = true
				queue = append(queue, visit{hash: parent, depth: current.depth + 1})
			}
		}
	}
	return 0, false
}

func NewLocalCommitsContext(c *ContextCommon) *LocalCommitsContext {
	dropIndicator := &commitDropIndicator{insertionIndex: -1}
	viewModel := NewLocalCommitsViewModel(
		func() []*models.Commit { return c.Model().Commits },
		c,
	)

	getDisplayStrings := func(startIdx int, endIdx int) [][]string {
		var selectedCommitHashPtr *string

		if c.Context().Current().GetKey() == LOCAL_COMMITS_CONTEXT_KEY {
			selectedCommit := viewModel.GetSelected()
			if selectedCommit != nil {
				selectedCommitHashPtr = selectedCommit.HashPtr()
			}
		}

		hasRebaseUpdateRefsConfig := c.Git().Config.GetRebaseUpdateRefs()

		return presentation.GetCommitListDisplayStrings(
			c.Common,
			// Fork: one commit per row, where the simplified graph collapses some
			viewModel.displayCommits(),
			c.Model().Branches,
			c.Model().CheckedOutBranch,
			hasRebaseUpdateRefsConfig,
			c.State().GetRepoState().GetScreenMode() != types.SCREEN_NORMAL,
			c.Modes().CherryPicking.SelectedHashSet(),
			c.Modes().Diffing.Ref,
			c.Modes().MarkedBaseCommit.GetHash(),
			c.UserConfig().Gui.TimeFormat,
			c.UserConfig().Gui.ShortTimeFormat,
			time.Now(),
			c.UserConfig().Git.ParseEmoji,
			selectedCommitHashPtr,
			startIdx,
			endIdx,
			shouldShowGraph(c),
			commitGraphSymbolSet(c),
			c.Model().BisectInfo,
		)
	}

	getNonModelItems := func() []*NonModelItem {
		result := []*NonModelItem{}
		if c.Model().WorkingTreeStateAtLastCommitRefresh.CanShowTodos() {
			if c.Model().WorkingTreeStateAtLastCommitRefresh.Rebasing {
				result = append(result, &NonModelItem{
					Index:   0,
					Content: formatListSectionHeader(c.Tr.PendingRebaseTodosSectionHeader),
				})
			}

			if c.Model().WorkingTreeStateAtLastCommitRefresh.CherryPicking ||
				c.Model().WorkingTreeStateAtLastCommitRefresh.Reverting {
				_, firstCherryPickOrRevertTodo, found := lo.FindIndexOf(
					c.Model().Commits, func(c *models.Commit) bool {
						return c.Status == models.StatusCherryPickingOrReverting ||
							c.Status == models.StatusConflicted
					})
				if !found {
					firstCherryPickOrRevertTodo = 0
				}
				label := lo.Ternary(c.Model().WorkingTreeStateAtLastCommitRefresh.CherryPicking,
					c.Tr.PendingCherryPicksSectionHeader,
					c.Tr.PendingRevertsSectionHeader)
				result = append(result, &NonModelItem{
					Index:   firstCherryPickOrRevertTodo,
					Content: formatListSectionHeader(label),
				})
			}

			result = addCommitDropIndicator(
				result,
				dropIndicator,
				c.Tr.MoveCommitsHere,
				c.Tr.MovingCommitsHere,
				c.UserConfig().Gui.Spinner,
				time.Now(),
			)

			_, firstRealCommit, found := lo.FindIndexOf(
				c.Model().Commits, func(c *models.Commit) bool {
					return !c.IsTODO()
				})
			if !found {
				firstRealCommit = 0
			}
			result = append(result, &NonModelItem{
				Index:   firstRealCommit,
				Content: formatListSectionHeader(c.Tr.CommitsSectionHeader),
			})
		} else {
			result = addCommitDropIndicator(
				result,
				dropIndicator,
				c.Tr.MoveCommitsHere,
				c.Tr.MovingCommitsHere,
				c.UserConfig().Gui.Spinner,
				time.Now(),
			)
		}

		return result
	}

	ctx := &LocalCommitsContext{
		LocalCommitsViewModel: viewModel,
		SearchTrait:           NewSearchTrait(c),
		dropIndicator:         dropIndicator,
		ListContextTrait: &ListContextTrait{
			Context: NewSimpleContext(NewBaseContext(NewBaseContextOpts{
				View:                        c.Views().Commits,
				WindowName:                  "commits",
				Key:                         LOCAL_COMMITS_CONTEXT_KEY,
				Kind:                        types.SIDE_CONTEXT,
				Focusable:                   true,
				NeedsRerenderOnWidthChange:  types.NEEDS_RERENDER_ON_WIDTH_CHANGE_WHEN_SCREEN_MODE_CHANGES,
				NeedsRerenderOnHeightChange: true,
			})),
			ListRenderer: ListRenderer{
				list:              viewModel,
				getDisplayStrings: getDisplayStrings,
				getNonModelItems:  getNonModelItems,
				getRows:           viewModel.simplifiedRows,
			},
			c:                       c,
			refreshViewportOnChange: true,
			renderOnlyVisibleLines:  true,
		},
	}
	// Fork: see fork_simplified_search.go.
	if view := c.Views().Commits; view != nil {
		view.SearchCountsModelResults = true
	}
	// Fork: the hash blocks of the multi-select mode follow the columns of each render.
	ctx.afterViewportRefresh = func() { syncCommitSet(ctx, c.Tr) }

	return ctx
}

func addCommitDropIndicator(
	items []*NonModelItem,
	indicator *commitDropIndicator,
	dropLabel string,
	movingLabel string,
	spinnerConfig config.SpinnerConfig,
	now time.Time,
) []*NonModelItem {
	if indicator.insertionIndex < 0 {
		return items
	}
	label := dropLabel
	if indicator.moving {
		label = fmt.Sprintf("%s %s", movingLabel, presentation.Loader(now, spinnerConfig))
	}

	insertAt := len(items)
	for i, item := range items {
		if item.Index > indicator.insertionIndex {
			insertAt = i
			break
		}
	}

	return slices.Insert(items, insertAt, &NonModelItem{
		Index:   indicator.insertionIndex,
		Content: style.FgCyan.SetBold().Sprintf("━━━━━━ %s ━━━━━━", label),
		Column:  6, // align with the commit subject
	})
}

func (self *LocalCommitsContext) SetDropInsertionIndex(index int) {
	self.dropIndicator.insertionIndex = index
	self.dropIndicator.moving = false
}

func (self *LocalCommitsContext) SetMovingCommitsInsertionIndex(index int) {
	self.dropIndicator.insertionIndex = index
	self.dropIndicator.moving = true
}

func (self *LocalCommitsContext) ClearDropInsertionIndex() {
	self.dropIndicator.insertionIndex = -1
	self.dropIndicator.moving = false
}

type LocalCommitsViewModel struct {
	*ListViewModel[*models.Commit]

	// If this is true we limit the amount of commits we load, for the sake of keeping things fast.
	// If the user attempts to scroll past the end of the list, we will load more commits.
	// Atomic because a checkout or reset sets it from a worker goroutine while the
	// commits refresh reads it on the UI thread to decide how many commits to load.
	limitCommits atomic.Bool

	// If this is true we'll use git log --all when fetching the commits.
	showWholeGitGraph bool

	// Fork: the explicit set and run of multi-select mode, shared with Sub-commits and
	// Reflog (see fork_commit_multi_select.go).
	forkCommitSet

	// Fork: the rows of the simplified graph (see fork_simplified_graph.go).
	simplified simplifiedGraph
}

func NewLocalCommitsViewModel(getModel func() []*models.Commit, c *ContextCommon) *LocalCommitsViewModel {
	self := &LocalCommitsViewModel{
		ListViewModel:     NewListViewModel(getModel),
		showWholeGitGraph: c.UserConfig().Git.Log.ShowWholeGraph,
	}
	self.limitCommits.Store(true)
	// Fork
	self.initSimplifiedGraph(c)

	return self
}

func (self *LocalCommitsContext) CanRebase() bool {
	return true
}

func (self *LocalCommitsContext) GetSelectedRef() models.Ref {
	commit := self.GetSelected()
	if commit == nil {
		return nil
	}
	return commit
}

func (self *LocalCommitsContext) GetSelectedRefRangeForDiffFiles() *types.RefRange {
	// Fork: see diffedCommits.
	commits, startIdx, endIdx := self.diffedCommits()
	if commits == nil || startIdx == endIdx {
		return nil
	}
	from := commits[len(commits)-1]
	to := commits[0]
	if from.IsTODO() || to.IsTODO() {
		return nil
	}
	return &types.RefRange{From: from, To: to}
}

// Fork: diffedCommits returns the commits whose diff the main view shows, and their
// indices: the selection, except that with an explicit set it is the cursor's row, which is
// the cursor commit unless the simplified graph collapses several there.
func (self *LocalCommitsContext) diffedCommits() ([]*models.Commit, int, int) {
	if !self.HasCommitSet() {
		return self.GetSelectedItems()
	}
	cursor := self.GetSelectedLineIdx()
	if cursor < 0 || cursor >= len(self.GetCommits()) {
		return nil, -1, -1
	}
	start, end := self.RowOf(cursor)
	return self.GetCommits()[start : end+1], start, end
}

// Returns the commit hash of the selected commit, or an empty string if no
// commit is selected
func (self *LocalCommitsContext) GetSelectedCommitHash() string {
	commit := self.GetSelected()
	if commit == nil {
		return ""
	}
	return commit.Hash()
}

func (self *LocalCommitsContext) SelectCommitByHash(hash string) bool {
	if hash == "" {
		return false
	}

	if _, idx, found := lo.FindIndexOf(self.GetItems(), func(c *models.Commit) bool { return c.Hash() == hash }); found {
		// Fork: going to a commit that a collapsed row hides expands the row; see also
		// RestoreCursorByHash.
		self.selectCommitExpanded(idx)
		return true
	}

	return false
}

func (self *LocalCommitsContext) GetDiffTerminals() []string {
	itemId := self.GetSelectedItemId()

	return []string{itemId}
}

func (self *LocalCommitsContext) RefForAdjustingLineNumberInDiff() string {
	// Fork: with an explicit set the diff is the cursor commit's; see GetSelectedRefRangeForDiffFiles.
	if self.HasCommitSet() {
		return self.GetSelectedCommitHash()
	}
	commits, _, _ := self.GetSelectedItems()
	if commits == nil {
		return ""
	}
	return commits[0].Hash()
}

func (self *LocalCommitsContext) ModelSearchResults(searchStr string, caseSensitive bool) []gocui.SearchPosition {
	// Fork: also notes the matched commits and the hidden ones; see fork_simplified_search.go.
	return self.searchCommits(searchStr, caseSensitive)
}

func (self *LocalCommitsViewModel) SetLimitCommits(value bool) {
	self.limitCommits.Store(value)
}

func (self *LocalCommitsViewModel) GetLimitCommits() bool {
	return self.limitCommits.Load()
}

func (self *LocalCommitsViewModel) SetShowWholeGitGraph(value bool) {
	self.showWholeGitGraph = value
}

func (self *LocalCommitsViewModel) GetShowWholeGitGraph() bool {
	return self.showWholeGitGraph
}

func (self *LocalCommitsViewModel) GetCommits() []*models.Commit {
	return self.getModel()
}

func shouldShowGraph(c *ContextCommon) bool {
	// Whether we can draw a graph is a property of the commit list we have
	// loaded, not of the filtering mode: turning filtering on or off only
	// reaches the screen when the reloaded list does, and until then the graph
	// has to keep matching the list that is still on display. Drawing one for a
	// filtered list is also ruinously slow, because none of the commits in it
	// are connected to each other, so no pipe ever terminates.
	if c.Model().CommitsWereFilteredAtLastRefresh {
		return false
	}

	value := c.UserConfig().Git.Log.ShowGraph

	switch value {
	case "always":
		return true
	case "never":
		return false
	case "when-maximised":
		return c.State().GetRepoState().GetScreenMode() != types.SCREEN_NORMAL
	}

	log.Fatalf("Unknown value for git.log.showGraph: %s. Expected one of: 'always', 'never', 'when-maximised'", value)
	return false
}

func commitGraphSymbolSet(c *ContextCommon) graph.SymbolSet {
	switch c.UserConfig().Gui.CommitGraphStyle {
	case "detailed":
		return graph.BranchDrawingSymbols
	case "auto":
		if graph.TerminalDrawsBranchDrawingSymbols(c.GocuiGui().Terminal()) {
			return graph.BranchDrawingSymbols
		}
	}
	return graph.BoxDrawingSymbols
}

func searchModelCommits(caseSensitive bool, commits []*models.Commit, columnPositions []int,
	modelToViewIndex func(int) int, searchStr string,
) []gocui.SearchPosition {
	if columnPositions == nil {
		// This should never happen. We are being called at a time where our
		// entire view content is scrolled out of view, so that we didn't draw
		// anything the last time we rendered. If we run into a scenario where
		// this happens, we should fix it, but until we found them all, at least
		// make sure we don't crash.
		return []gocui.SearchPosition{}
	}

	// Fork: the match is shared with Commits' own search
	matches := commitSearchMatcher(caseSensitive, searchStr)
	return lo.FilterMap(commits, func(commit *models.Commit, idx int) (gocui.SearchPosition, bool) {
		// The XStart and XEnd values are only used if the search string can't
		// be found in the view. This can really only happen if the user is
		// searching for a commit hash that is longer than the truncated hash
		// that we render. So we just set the XStart and XEnd values to the
		// start and end of the commit hash column, which is the second one.
		result := gocui.SearchPosition{XStart: columnPositions[1], XEnd: columnPositions[2] - 1, Y: modelToViewIndex(idx)}
		return result, matches(commit)
	})
}

func commitSearchMatcher(caseSensitive bool, searchStr string) func(*models.Commit) bool {
	normalize := lo.Ternary(caseSensitive, func(s string) string { return s }, strings.ToLower)
	return func(commit *models.Commit) bool {
		return strings.Contains(normalize(commit.Hash()), searchStr) ||
			strings.Contains(normalize(commit.Name), searchStr) ||
			strings.Contains(normalize(commit.ExtraInfo), searchStr) // allow searching for tags
	}
}

func (self *LocalCommitsContext) IndexForGotoBottom() int {
	commits := self.GetCommits()
	selectedIdx := self.GetSelectedLineIdx()
	// Fork: the last commit of the cursor's row, so that a step from a row that ends
	// the unmerged commits goes on to the bottom.
	if selectedIdx >= 0 {
		_, selectedIdx = self.RowOf(selectedIdx)
	}
	if selectedIdx >= 0 && selectedIdx < len(commits)-1 {
		if commits[selectedIdx+1].Status != models.StatusMerged {
			_, idx, found := lo.FindIndexOf(commits, func(c *models.Commit) bool {
				return c.Status == models.StatusMerged
			})
			if found {
				return idx - 1
			}
		}
	}

	return self.list.Len() - 1
}

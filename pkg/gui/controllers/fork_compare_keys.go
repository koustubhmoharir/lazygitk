package controllers

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: the comparison keys of Commits, Sub-commits and Reflog, and of Branches,
// Remote branches and Tags. Under d they are w (the selected item against the
// working files), b (what the item changed since it split from the current
// branch), c (against a typed commit, branch, tag or revision), and d (the two
// selected items, chosen with Space or a Shift range). The commit lists also
// have p, in historical_diff_actions.go. The endpoints are resolved when the key
// is pressed (git_commands/fork_compare_revisions.go). In a comparison the
// descendant is on the right, and a diverged pair is previewed with `s` to swap.

// comparisonName is what a comparison calls one of its commits: the name of the
// ref that named it, or else its short hash.
func comparisonName(commit git_commands.HistoricalDiffCommit) string {
	if commit.Ref != "" {
		return git_commands.RefShortName(commit.Ref)
	}
	return utils.ShortHash(commit.OID)
}

// comparisonBetween is the comparison of left and right over paths. directory
// selects a folder's comparison rather than one file's.
func comparisonBetween(left, right git_commands.HistoricalDiffCommit, paths []string, directory bool) git_commands.RevisionComparison {
	return git_commands.RevisionComparison{
		Left: left.OID, Right: right.OID, LeftRef: left.Ref, RightRef: right.Ref,
		Paths: paths, Single: !directory,
	}
}

// resolveComparison runs resolve on a worker, as Git may walk a long history to relate two
// commits, and then opens what it returns on the UI thread, unless the repository was
// switched meanwhile.
func resolveComparison(c *ControllerCommon, resolve func(diff *git_commands.DiffCommands) (open func() error, err error)) error {
	git, generation := c.Git(), c.State().GetRepoGeneration()
	return c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: c.Tr.ComparisonComparingRevisions}, func(gocui.Task) error {
		open, err := resolve(git.Diff)
		if err != nil {
			return err
		}
		c.OnUIThread(func() error {
			if err := checkHistoricalRepository(c, git, generation); err != nil {
				return err
			}
			return open()
		})
		return nil
	})
}

// orderComparison returns the sides of a comparison of a and b. When one contains
// the other, the older one is on the left and related is true, so that the
// comparison can open at once. Otherwise a stays on the left.
func orderComparison(diff *git_commands.DiffCommands, tr *i18n.TranslationSet, a, b git_commands.HistoricalDiffCommit) (left, right git_commands.HistoricalDiffCommit, related bool, err error) {
	if a.OID == b.OID {
		return a, b, false, fmt.Errorf(tr.CompareSameCommit, comparisonName(a), comparisonName(b))
	}
	aIsAncestor, err := diff.CommitIsAncestor(a.OID, b.OID)
	if err != nil {
		return a, b, false, err
	}
	if aIsAncestor {
		return a, b, true, nil
	}
	bIsAncestor, err := diff.CommitIsAncestor(b.OID, a.OID)
	if err != nil {
		return a, b, false, err
	}
	if bIsAncestor {
		return b, a, true, nil
	}
	return a, b, false, nil
}

// comparePair is d d for two commits: related ones open at once, and diverged
// ones are previewed with left on the left. Which one is left is the caller's
// rule for diverged pairs.
func comparePair(c *ControllerCommon, left, right git_commands.HistoricalDiffCommit, paths []string, directory bool) error {
	target, err := newHistoricalCommitComparisonTarget(c, left, paths, directory)
	if err != nil {
		return err
	}
	return resolveComparison(c, func(diff *git_commands.DiffCommands) (func() error, error) {
		left, right, related, err := orderComparison(diff, c.Tr, left, right)
		if err != nil {
			return nil, err
		}
		if related {
			return func() error { return target.compare(left, right, false) }, nil
		}
		return func() error { return target.preview(left, right, false, func() {}) }, nil
	})
}

// sinceSplit is d b: it opens the comparison of sinceSplitComparison.
func sinceSplit(c *ControllerCommon, item git_commands.HistoricalDiffCommit) error {
	return resolveComparison(c, func(diff *git_commands.DiffCommands) (func() error, error) {
		comparison, err := sinceSplitComparison(diff, c.Tr, item)
		if err != nil {
			return nil, err
		}
		return func() error { return openRevisionComparison(c, comparison) }, nil
	})
}

// sinceSplitComparison returns the changes that item made since it split from the checked-out
// branch: from their common base to item. Nothing is asked. It is refused when
// item is the current branch, when the current branch already contains item, and
// when the two have no common history.
func sinceSplitComparison(diff *git_commands.DiffCommands, tr *i18n.TranslationSet, item git_commands.HistoricalDiffCommit) (git_commands.RevisionComparison, error) {
	var none git_commands.RevisionComparison
	head, err := diff.ReadHead()
	if err != nil {
		return none, err
	}
	name := comparisonName(item)
	headName := "HEAD"
	if head.Ref != "" {
		headName = git_commands.RefShortName(head.Ref)
	}
	if item.Ref != "" && item.Ref == head.Ref {
		return none, fmt.Errorf(tr.CompareIsCurrentBranch, name)
	}
	noHistory := func() error {
		if head.Ref == "" {
			return fmt.Errorf(tr.CompareNoHistoryWithHead, name)
		}
		return fmt.Errorf(tr.CompareNoHistoryWithBranch, name, headName)
	}
	if head.OID == "" {
		return none, noHistory()
	}
	contained, err := diff.CommitIsAncestor(item.OID, head.OID)
	if err != nil {
		return none, err
	}
	if contained {
		if head.Ref == "" {
			return none, fmt.Errorf(tr.CompareContainedByHead, name)
		}
		return none, fmt.Errorf(tr.CompareContainedByBranch, headName, name)
	}
	base, err := diff.MergeBase(head.OID, item.OID)
	if err != nil {
		return none, err
	}
	if base == "" {
		return none, noHistory()
	}
	return git_commands.RevisionComparison{
		Left: base, Right: item.OID, RightRef: item.Ref, Paths: []string{"."},
		Caption: fmt.Sprintf(tr.CompareSinceSplitTitle, name, headName),
	}, nil
}

// pairTexts are the texts of d d for one kind of item.
type pairTexts struct {
	title, selectTwo, count string
}

// pairReason is why d d has no two items to compare, when it has n of them.
func pairReason(texts pairTexts, n int) *types.DisabledReason {
	if n > 2 {
		return &types.DisabledReason{Text: fmt.Sprintf(texts.count, n)}
	}
	return &types.DisabledReason{Text: texts.selectTwo}
}

// commitCompareBindings are the comparison keys of the commit lists that
// historicalDiffBindings does not have: d b and d d.
func (self *BasicCommitsController) commitCompareBindings() []*types.Binding {
	return []*types.Binding{
		{
			CommandID: "diff.commit.since-split", Verb: "since-split",
			Handler: self.sinceSplitCommit,
			GetDisabledReason: self.require(func() *types.DisabledReason {
				return self.canHistoricalDiffCommit(false)
			}),
			Description: self.c.Tr.CompareSinceSplit,
		},
		{
			CommandID: "diff.commit.pair", Verb: "compare-pair",
			Handler: self.comparePairCommits,
			GetDisabledReason: func() *types.DisabledReason {
				_, reason := self.commitPairHashes()
				return reason
			},
			Description: self.c.Tr.ComparePairCommits, OpensMenu: true,
		},
	}
}

func (self *BasicCommitsController) commitPairTexts() pairTexts {
	return pairTexts{self.c.Tr.ComparePairCommits, self.c.Tr.ComparePairSelectCommits, self.c.Tr.ComparePairCountCommits}
}

func (self *BasicCommitsController) sinceSplitCommit() error {
	commit, reason := self.historicalCommitSelection(false)
	if reason != nil {
		return disabledReasonError(reason)
	}
	left, err := self.c.Git().Diff.ResolveHistoricalDiffCommit(commit.Hash())
	if err != nil {
		return err
	}
	return sinceSplit(self.c, left)
}

// commitPairHashes returns the two commits that d d compares, the higher in the
// list first, or the reason there are not two. A set of commits is used whole,
// including the commits that the list does not show.
func (self *BasicCommitsController) commitPairHashes() ([]string, *types.DisabledReason) {
	texts := self.commitPairTexts()
	var hashes []string
	set, _ := self.context.(context.CommitSetHolder)
	if set != nil && set.HasCommitSet() {
		hashes = inListOrder(set.SelectedCommitHashes(), self.context.GetCommits())
		if len(hashes) != 2 {
			return nil, pairReason(texts, len(hashes))
		}
	} else {
		items, _, _ := self.context.GetSelectedItems()
		if len(items) < 2 {
			return nil, pairReason(texts, len(items))
		}
		for _, item := range []*models.Commit{items[0], items[len(items)-1]} {
			if item == nil {
				return nil, &types.DisabledReason{Text: self.c.Tr.HistoricalDiffMissingSelection}
			}
			hashes = append(hashes, item.Hash())
		}
	}
	for _, hash := range hashes {
		if !isFullSelectedCommitOID(hash) {
			return nil, &types.DisabledReason{Text: self.c.Tr.HistoricalDiffMissingSelection}
		}
	}
	return hashes, nil
}

// inListOrder sorts hashes by their rows in commits, the list top first. A commit
// that the list does not show is older than the rows it shows, so it comes last.
func inListOrder(hashes []string, commits []*models.Commit) []string {
	row := make(map[string]int, len(commits))
	for i := len(commits) - 1; i >= 0; i-- {
		row[commits[i].Hash()] = i
	}
	rank := func(hash string) int {
		if i, ok := row[hash]; ok {
			return i
		}
		return len(commits)
	}
	sorted := slices.Clone(hashes)
	slices.SortFunc(sorted, func(a, b string) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), strings.Compare(a, b))
	})
	return sorted
}

// comparePairCommits is d d for commits. The older commit, lower in the list, is
// on the left when they have diverged.
func (self *BasicCommitsController) comparePairCommits() error {
	hashes, reason := self.commitPairHashes()
	if reason != nil {
		return disabledReasonError(reason)
	}
	git := self.c.Git().Diff
	top, err := git.ResolveHistoricalDiffCommit(hashes[0])
	if err != nil {
		return err
	}
	bottom, err := git.ResolveHistoricalDiffCommit(hashes[1])
	if err != nil {
		return err
	}
	return comparePair(self.c, bottom, top, []string{"."}, true)
}

// refCompareBindings are the comparison keys of a ref list, which refListBindings
// adds to the list's bindings. All but d d compare the ref under the cursor.
func refCompareBindings[T refNamed](c *ControllerCommon, list refScopeList[T]) []*types.Binding {
	texts := refPairTexts(c, list)
	return []*types.Binding{
		{
			CommandID: "diff.ref.worktree", Verb: "diff-worktree",
			Handler: refComparisonHandler(c, list, func(commit git_commands.HistoricalDiffCommit) error {
				return openRevisionComparison(c, git_commands.RevisionComparison{
					Left: commit.OID, LeftRef: commit.Ref, Paths: []string{"."},
				})
			}),
			GetDisabledReason: singleRefReason(c, list),
			Description:       c.Tr.DiffWithWorkingTree, DisplayOnScreen: true,
		},
		{
			CommandID: "diff.ref.since-split", Verb: "since-split",
			Handler: refComparisonHandler(c, list, func(commit git_commands.HistoricalDiffCommit) error {
				return sinceSplit(c, commit)
			}),
			GetDisabledReason: singleRefReason(c, list),
			Description:       c.Tr.CompareSinceSplit,
		},
		{
			CommandID: "diff.ref.other", Verb: "diff-commit",
			Handler: refComparisonHandler(c, list, func(commit git_commands.HistoricalDiffCommit) error {
				return promptHistoricalComparisonFrom(c, commit, []string{"."}, true, false)
			}),
			GetDisabledReason: singleRefReason(c, list),
			Description:       c.Tr.DiffWithSelectedCommit, OpensMenu: true,
		},
		{
			CommandID: "diff.ref.pair", Verb: "compare-pair",
			Handler: func() error { return comparePairRefs(c, list, texts) },
			GetDisabledReason: func() *types.DisabledReason {
				_, reason := refPairSelection(list, texts)
				return reason
			},
			Description: texts.title, OpensMenu: true,
		},
	}
}

func refPairTexts[T refNamed](c *ControllerCommon, list refScopeList[T]) pairTexts {
	if list.GetKey() == context.TAGS_CONTEXT_KEY {
		return pairTexts{c.Tr.ComparePairTags, c.Tr.ComparePairSelectTags, c.Tr.ComparePairCountTags}
	}
	return pairTexts{c.Tr.ComparePairBranches, c.Tr.ComparePairSelectBranches, c.Tr.ComparePairCountBranches}
}

// singleRefReason is why a command on the ref under the cursor can't run: the list
// is empty or the selection is a range.
func singleRefReason[T refNamed](c *ControllerCommon, list refScopeList[T]) func() *types.DisabledReason {
	return func() *types.DisabledReason {
		items, _, _ := list.GetSelectedItems()
		switch {
		case len(items) == 0:
			return &types.DisabledReason{Text: c.Tr.NoItemSelected, Inapplicable: true}
		case len(items) > 1:
			return &types.DisabledReason{Text: c.Tr.RangeSelectNotSupported, Inapplicable: true}
		}
		return nil
	}
}

// refComparisonHandler runs a comparison on the commit of the ref under the cursor,
// which is resolved when the key is pressed.
func refComparisonHandler[T refNamed](c *ControllerCommon, list refScopeList[T], run func(git_commands.HistoricalDiffCommit) error) func() error {
	return func() error {
		commit, err := resolveRow(c, list.GetSelected())
		if err != nil {
			return err
		}
		return run(commit)
	}
}

// resolveRow resolves the commit of a row of a ref list. The row of a detached HEAD names no
// ref, so it is HEAD's commit.
func resolveRow(c *ControllerCommon, row interface{ FullRefName() string }) (git_commands.HistoricalDiffCommit, error) {
	name := row.FullRefName()
	if !context.IsRefFullName(name) {
		name = "HEAD"
	}
	return c.Git().Diff.ResolveComparisonRef(name)
}

// refPairSelection returns the two refs that d d compares, the higher in the list
// first, or the reason there are not two. A set is used whole, including the refs
// that the list does not show.
func refPairSelection[T refNamed](list refScopeList[T], texts pairTexts) ([]T, *types.DisabledReason) {
	items, _, _ := list.GetSelectedItems()
	if (list.HasRefSet() && len(items) != 2) || len(items) < 2 {
		return nil, pairReason(texts, len(items))
	}
	return []T{items[0], items[len(items)-1]}, nil
}

// comparePairRefs is d d for two refs. The checked-out branch is on the left when
// they have diverged, and otherwise the higher of the two in the list is.
func comparePairRefs[T refNamed](c *ControllerCommon, list refScopeList[T], texts pairTexts) error {
	pair, reason := refPairSelection(list, texts)
	if reason != nil {
		return disabledReasonError(reason)
	}
	top, err := resolveRow(c, pair[0])
	if err != nil {
		return err
	}
	bottom, err := resolveRow(c, pair[1])
	if err != nil {
		return err
	}
	head, err := c.Git().Diff.ReadHead()
	if err != nil {
		return err
	}
	if head.Ref != "" && bottom.Ref == head.Ref {
		return comparePair(c, bottom, top, []string{"."}, true)
	}
	return comparePair(c, top, bottom, []string{"."}, true)
}

package context

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/icons"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

type CommitFilesContext struct {
	Comparison *Comparison
	*filetree.CommitFileTreeViewModel
	*ListContextTrait
	*DynamicTitleBuilder

	// Fork: the title formats of the changed-files and full listings. See
	// SetFullListingMode in commit_files_listing.go.
	changedTitleFormat  string
	allFilesTitleFormat string

	// Fork: see SetGlobAside.
	asideGlob *filetree.Glob
}

var (
	_ types.IListContext           = (*CommitFilesContext)(nil)
	_ types.DiffableContext        = (*CommitFilesContext)(nil)
	_ types.IFilterableContext     = (*CommitFilesContext)(nil)
	_ types.DiffMainViewContext    = (*CommitFilesContext)(nil)
	_ types.PullRequestDiffContext = (*CommitFilesContext)(nil)
	_ types.BranchDiffContext      = (*CommitFilesContext)(nil)
)

func (self *CommitFilesContext) GetDiffMainViewType() types.DiffMainViewType {
	// Fork: a file shown as its content, a folder listing or a submodule in the full
	// listing is no diff (see fork_commit_file_content.go).
	if self.Comparison != nil && self.Comparison.Merge != nil || self.ShowsNoDiff() {
		return types.DiffMainViewTypeNone
	}
	return types.DiffMainViewTypePatchBuilding
}

// PullRequestDiff asks the panel this one was entered from. The files listed here are
// those of the commits selected there, and that panel knows which branch's pull request
// those commits are in.
func (self *CommitFilesContext) PullRequestDiff() types.PullRequestDiff {
	if parent, ok := self.GetParentContext().(types.PullRequestDiffContext); ok {
		return parent.PullRequestDiff()
	}
	return types.PullRequestDiff{}
}

// BranchOfDiff asks the panel this one was entered from, since the files listed here
// are those of the commits selected there.
func (self *CommitFilesContext) BranchOfDiff() *models.Branch {
	if parent, ok := self.GetParentContext().(types.BranchDiffContext); ok {
		return parent.BranchOfDiff()
	}
	return nil
}

func NewCommitFilesContext(c *ContextCommon) *CommitFilesContext {
	viewModel := filetree.NewCommitFileTreeViewModel(
		func() []*models.CommitFile { return c.Model().CommitFiles },
		c.Common,
		c.UserConfig().Gui.ShowFileTree,
	)

	getDisplayStrings := func(_ int, _ int) [][]string {
		if viewModel.Glob() != nil && viewModel.MatchCount() == 0 {
			return [][]string{{"No matching files"}}
		}
		if viewModel.Len() == 0 {
			return [][]string{{style.FgRed.Sprint("(none)")}}
		}

		showFileIcons := icons.IsIconEnabled() && c.UserConfig().Gui.ShowFileIcons
		lines := presentation.RenderCommitFileTree(viewModel, c.Git().Patch.PatchBuilder, c.Model().Submodules, showFileIcons, &c.UserConfig().Gui.CustomIcons)
		return lo.Map(lines, func(line string, _ int) []string {
			return []string{line}
		})
	}

	ctx := &CommitFilesContext{
		CommitFileTreeViewModel: viewModel,
		DynamicTitleBuilder:     NewDynamicTitleBuilder(c.Tr.CommitFilesDynamicTitle),
		changedTitleFormat:      c.Tr.CommitFilesDynamicTitle,
		allFilesTitleFormat:     c.Tr.AllFilesDynamicTitle,
		ListContextTrait: &ListContextTrait{
			Context: NewSimpleContext(
				NewBaseContext(NewBaseContextOpts{
					View:       c.Views().CommitFiles,
					WindowName: "commits",
					Key:        COMMIT_FILES_CONTEXT_KEY,
					Kind:       types.SIDE_CONTEXT,
					Focusable:  true,
					Transient:  true,
					// Fork: the rows of a merge review are cut to the width of the view.
					NeedsRerenderOnWidthChange: types.NEEDS_RERENDER_ON_WIDTH_CHANGE_WHEN_WIDTH_CHANGES,
				}),
			),
			ListRenderer: ListRenderer{
				list:              viewModel,
				getDisplayStrings: getDisplayStrings,
			},
			c: c,
		},
	}

	// Fork: the rows above a merge review's files (fork_merge_review_rows.go).
	ctx.getNonModelItems = func() []*NonModelItem {
		if ctx.Comparison == nil || ctx.Comparison.Merge == nil {
			return nil
		}
		return mergeReviewRows(ctx.Comparison, c.Tr, c.Views().CommitFiles.InnerWidth())
	}

	return ctx
}

func (self *CommitFilesContext) RefForAdjustingLineNumberInDiff() string {
	if refs := self.GetRefRange(); refs != nil {
		return refs.To.RefName()
	}
	return self.GetRef().RefName()
}

func (self *CommitFilesContext) GetFromAndToForDiff() (string, string) {
	if r := self.Comparison; r != nil {
		return r.Left, r.Right
	}
	return FromAndToForDiff(self.GetRef(), self.GetRefRange())
}

// FromAndToForDiff gives the two ends to diff for a ref, or for a range of them: a
// range runs from the parent of its first ref to its last, a single ref from its own
// parent to itself.
func FromAndToForDiff(ref models.Ref, refRange *types.RefRange) (string, string) {
	if refRange != nil {
		return refRange.From.ParentRefName(), refRange.To.RefName()
	}
	return ref.ParentRefName(), ref.RefName()
}

func (self *CommitFilesContext) ReInit(ref models.Ref, refRange *types.RefRange) {
	self.SetRef(ref)
	self.SetRefRange(refRange)
	if refRange != nil {
		self.SetTitleRef(fmt.Sprintf("%s-%s", refRange.From.ShortRefName(), refRange.To.ShortRefName()))
	} else {
		self.SetTitleRef(ref.Description())
	}
	self.GetView().Title = self.Title()
}

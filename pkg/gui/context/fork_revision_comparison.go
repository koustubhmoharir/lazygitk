package context

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeview"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Comparison borrows Commit files while preserving its original navigation state.
type Comparison struct {
	git_commands.RevisionComparison
	Origin                    types.Context
	Saved                     *CommitFilesState
	Files                     []*models.CommitFile
	OriginY                   int
	SavedGlob                 *filetree.Glob
	Merge                     *mergegit.ReviewSet
	MergeFilter               MergeFilter
	GlobNewer                 bool
	FilterLayout, FilterMulti mergeview.Layout
}

func (self *CommitFilesContext) Title() string {
	if self.Comparison != nil && self.Comparison.Merge != nil {
		title := "Merge review"
		if f := self.Comparison.MergeFilter; f != MergeAll {
			title = f.String()
		}
		return globTitle(title, self)
	}
	if self.Comparison != nil {
		return globTitle(self.Comparison.Label(), self)
	}
	return globTitle(self.DynamicTitleBuilder.Title(), self)
}

// Comparison implements models.Ref for the temporary listing. It is not a
// commit, in particular when comparing the index to the working tree.
func (r *Comparison) RefName() string {
	if r.Right != "" {
		return r.Right
	}
	return r.Left
}
func (r *Comparison) FullRefName() string   { return r.RefName() }
func (r *Comparison) ShortRefName() string  { return r.Label() }
func (r *Comparison) Description() string   { return r.Label() }
func (r *Comparison) ParentRefName() string { return r.Left }

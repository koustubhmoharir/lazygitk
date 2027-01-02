package context

import (
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/mergeview"
)

// MergeFilter is independent of the glob and text filters on Commit files.
type MergeFilter int

const (
	MergeAll MergeFilter = iota
	MergeVsJ
	MergeVsK
	MergeBoth
	MergeNeither
	MergeRemerge
	MergeSince
)

func (f MergeFilter) String() string {
	return [...]string{
		"All files",
		"Final differs from J",
		"Final differs from K",
		"J and K both differ from the base",
		"Final differs from both J and K",
		"The merge commit differs from Git's automatic merge",
		"Final differs from the merge commit",
	}[f]
}

func (f MergeFilter) Matches(e mergegit.Entry) bool {
	switch f {
	case MergeVsJ:
		return e.DiffJ
	case MergeVsK:
		return e.DiffK
	case MergeBoth:
		return e.Both
	case MergeNeither:
		return e.Novel
	case MergeRemerge:
		return e.Remerge
	case MergeSince:
		return e.Since
	default:
		return true
	}
}

// A category owns its temporary layout. Clearing it drops the override
// and exposes the multi-pane preference in effect before filtering.
func (r *Comparison) SetMergeFilter(f MergeFilter) {
	if f == r.MergeFilter {
		return
	}
	r.GlobNewer = false
	r.MergeFilter = f
	switch f {
	case MergeVsJ:
		r.FilterLayout = '5'
	case MergeVsK:
		r.FilterLayout = '6'
	case MergeSince:
		r.FilterLayout = '7'
	case MergeAll:
		r.FilterLayout, r.FilterMulti = 0, 0
	default:
		r.FilterLayout = r.FilterMulti
	}
}

func (r *Comparison) RememberLayout(l mergeview.Layout) {
	r.FilterLayout = l
	if l >= 'A' {
		r.FilterMulti = l
	}
}

func (c *CommitFilesContext) ClearCategoryFirst() bool {
	r := c.Comparison
	return r != nil && r.Merge != nil && r.MergeFilter != MergeAll && (!r.GlobNewer || c.Glob() == nil)
}

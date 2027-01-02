package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Open the same workspace from Files, a commit, or one file of a commit.
func (c *ControllerCommon) openMergeWorkspace(merge, path string) error {
	ui, ok := c.IGetHelpers.(interface{ OpenMergeWorkspace(string, string) error })
	if !ok {
		return utils.BugError("merge editor unavailable")
	}
	return ui.OpenMergeWorkspace(merge, path)
}

// mergeParentsReason is why a commit with that many parents is not reviewed as a merge, or nil when it
// is one. The review itself says the same (see gui/fork_merge_messages.go).
func mergeParentsReason(tr *i18n.TranslationSet, parents int) *types.DisabledReason {
	switch {
	case parents < 2:
		return &types.DisabledReason{Text: tr.MergeNotMerge}
	case parents > 2:
		return &types.DisabledReason{Text: fmt.Sprintf(tr.MergeTooManyParents, parents)}
	}
	return nil
}

func reviewBinding(c *ControllerCommon, kind string, selection func() (string, string, *types.DisabledReason)) *types.Binding {
	return &types.Binding{
		CommandID: "diff." + kind + ".review-merge", Verb: "review-merge", Description: c.Tr.ReviewMergeDescription, OpensMenu: true,
		GetDisabledReason: func() *types.DisabledReason { _, _, reason := selection(); return reason },
		Handler: func() error {
			oid, path, reason := selection()
			if reason != nil {
				return disabledReasonError(reason)
			}
			return c.openMergeWorkspace(oid, path)
		},
	}
}

func (self *BasicCommitsController) reviewMergeBinding() *types.Binding {
	return reviewBinding(self.c, "commit", func() (string, string, *types.DisabledReason) {
		commit, reason := self.historicalCommitSelection(false)
		if reason != nil {
			return "", "", reason
		}
		if reason := mergeParentsReason(self.c.Tr, len(commit.Parents())); reason != nil {
			return "", "", reason
		}
		return commit.Hash(), "", nil
	})
}

func (self *CommitFilesController) reviewMergeBinding() *types.Binding {
	return reviewBinding(self.c, "history-file", func() (string, string, *types.DisabledReason) {
		if self.context().GetRef() == nil {
			return "", "", &types.DisabledReason{Inapplicable: true}
		}
		s, reason := self.captureHistoricalFileSelection()
		if reason != nil {
			return "", "", reason
		}
		if !s.isFile {
			return "", "", &types.DisabledReason{Text: self.c.Tr.MergeSelectFile}
		}
		if reason := mergeParentsReason(self.c.Tr, len(s.parents)); reason != nil {
			return "", "", reason
		}
		return s.oid, s.path, nil
	})
}

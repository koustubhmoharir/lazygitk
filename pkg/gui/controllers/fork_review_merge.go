package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Open the same workspace from Files, a commit, or one file of a commit.
func (c *ControllerCommon) openMergeWorkspace(merge, path string) error {
	ui, ok := c.IGetHelpers.(interface{ OpenMergeWorkspace(string, string) error })
	if !ok {
		return fmt.Errorf("merge editor unavailable")
	}
	return ui.OpenMergeWorkspace(merge, path)
}

func reviewBinding(c *ControllerCommon, kind string, selection func() (string, string, *types.DisabledReason)) *types.Binding {
	return &types.Binding{
		CommandID: "diff." + kind + ".review-merge", Verb: "review-merge", Description: "Review a two-parent merge", OpensMenu: true,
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
		if len(commit.Parents()) != 2 {
			return "", "", &types.DisabledReason{Text: "Select a two-parent merge"}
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
		if !s.isFile || len(s.parents) != 2 {
			return "", "", &types.DisabledReason{Text: "Select a file from a two-parent merge"}
		}
		return s.oid, s.path, nil
	})
}

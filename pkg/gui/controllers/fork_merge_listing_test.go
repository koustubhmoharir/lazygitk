package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

func TestMergeListFilters(t *testing.T) {
	set := &mergegit.ReviewSet{Files: []mergegit.Entry{
		{Path: "both", Status: "MM-", Both: true},
		{Path: "novel", Status: "--M", Novel: true},
		{Path: "since", Status: "M--", Since: true},
		{Path: "remerge", Status: "-M-", Remerge: true},
		{Path: "several", Status: "MMM", Both: true, Novel: true, Since: true, Remerge: true},
	}}
	for _, tc := range []struct {
		filter int
		paths  []string
	}{
		{0, []string{"both", "novel", "since", "remerge", "several"}},
		{1, []string{"both", "several"}},
		{2, []string{"novel", "several"}},
		{3, []string{"since", "several"}},
		{4, []string{"remerge", "several"}},
	} {
		files := mergeReviewFiles(set, tc.filter)
		var paths []string
		for _, f := range files {
			paths = append(paths, f.Path)
		}
		assert.Equal(t, tc.paths, paths)
	}
	assert.Equal(t, "MM-", set.Files[0].Status)
}

func TestMergeListActionGates(t *testing.T) {
	controller, _ := historicalTestFileController(t, nil, nil, false)
	ctx := controller.context()
	ctx.Comparison = &context.Comparison{Merge: &mergegit.ReviewSet{}}
	const disabledID = "history-file.checkout"
	original := &types.DisabledReason{Text: "original"}
	bindings := controller.comparisonBindings([]*types.Binding{
		{CommandID: disabledID},
		{CommandID: "file.filter-glob"},
		{CommandID: "navigation.tree.expand"},
		{CommandID: "navigation.open-history-file-diff"},
		{CommandID: "ui.file-tree.toggle", GetDisabledReason: func() *types.DisabledReason { return original }},
	})
	for _, b := range bindings {
		switch b.CommandID {
		case disabledID, "diff.comparison.reverse", "diff.comparison.take-files":
			assert.NotNil(t, b.GetDisabledReason(), b.CommandID)
		case "file.filter-glob", "navigation.tree.expand", "navigation.open-history-file-diff", "merge.review.filter":
			if b.GetDisabledReason != nil {
				assert.Nil(t, b.GetDisabledReason(), b.CommandID)
			}
		case "ui.file-tree.toggle":
			assert.Equal(t, original, b.GetDisabledReason())
		}
	}
	assert.Equal(t, types.DiffMainViewTypeNone, ctx.GetDiffMainViewType())
	ctx.Comparison = nil
	assert.Nil(t, bindings[0].GetDisabledReason())
}

func TestMergeListFilterMenuDefault(t *testing.T) {
	controller, _ := historicalTestFileController(t, nil, nil, false)
	controller.context().Comparison = &context.Comparison{Merge: &mergegit.ReviewSet{}}
	ui := &historicalComparisonUI{}
	controller.c.HelperCommon.IGuiCommon = ui
	binding := controller.mergeFilterBinding()
	assert.NoError(t, binding.Handler())
	if !assert.Len(t, ui.menus, 1) {
		return
	}
	menu := ui.menus[0]
	assert.Equal(t, "Current: All", menu.Prompt)
	if assert.Len(t, menu.Items, 5) {
		for i, label := range []string{"All", "Both", "Novel", "Since", "Remerge"} {
			assert.Equal(t, label, menu.Items[i].Label)
			assert.Equal(t, types.MakeMenuRadioButton(i == 0), menu.Items[i].Widget)
		}
	}
	controller.context().Comparison.MergeFilter = 3
	assert.NoError(t, binding.Handler())
	assert.Equal(t, "Current: Since", ui.menus[1].Prompt)
}

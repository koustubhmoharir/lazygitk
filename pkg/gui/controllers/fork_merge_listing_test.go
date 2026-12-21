package controllers

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

func TestMergeListFilters(t *testing.T) {
	set := &mergegit.ReviewSet{Files: []mergegit.Entry{
		{Path: "both", Status: "MM-", DiffJ: true, Both: true},
		{Path: "novel", Status: "--M", DiffJ: true, DiffK: true, Novel: true},
		{Path: "since", Status: "M--", Since: true},
		{Path: "remerge", Status: "-M-", Remerge: true},
		{Path: "several", Status: "MMM", DiffK: true, DiffJ: true, Both: true, Novel: true, Since: true, Remerge: true},
	}}
	for _, tc := range []struct {
		filter context.MergeFilter
		paths  []string
	}{
		{0, []string{"both", "novel", "since", "remerge", "several"}},
		{context.MergeVsJ, []string{"both", "novel", "several"}},
		{context.MergeVsK, []string{"novel", "several"}},
		{context.MergeBoth, []string{"both", "several"}},
		{context.MergeNeither, []string{"novel", "several"}},
		{context.MergeSince, []string{"since", "several"}},
		{context.MergeRemerge, []string{"remerge", "several"}},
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

func TestMergeListFilterMenuParentSubjectsFitWidth(t *testing.T) {
	controller, _ := historicalTestFileController(t, nil, nil, false)
	set := &mergegit.ReviewSet{}
	set.Versions[1] = mergegit.Version{Hash: "123456789abcdef0", Branch: "main", Details: "123456789abcdef0\nShort subject\nAuthor: First Author"}
	wide := strings.Repeat("界", 20)
	set.Versions[2] = mergegit.Version{Hash: "abcdef0123456789", Details: "abcdef0123456789\nWide subject " + wide + "\nAuthor: Second Author"}
	controller.context().Comparison = &context.Comparison{Merge: set}
	ui := &historicalComparisonUI{}
	controller.c.HelperCommon.IGuiCommon = ui
	if !assert.NoError(t, controller.mergeFilterBinding().Handler()) {
		return
	}
	if !assert.Len(t, ui.menus, 1) {
		return
	}
	if !assert.NotNil(t, ui.menus[0].PromptForWidth) {
		return
	}

	for _, width := range []int{36, 100} {
		lines := strings.Split(promptmark.Strip(ui.menus[0].PromptForWidth(width)), "\n")
		if !assert.Len(t, lines, 2) {
			return
		}
		for _, line := range lines {
			assert.LessOrEqual(t, utils.StringWidth(line), width)
			assert.NotContains(t, line, "Author:")
		}
		assert.Contains(t, lines[0], "12345678")
		assert.Contains(t, lines[0], "main")
		assert.Contains(t, lines[0], "Short subject")
		assert.Contains(t, lines[1], "abcdef01")
		assert.Contains(t, lines[1], "Wide subject")
		if width == 36 {
			assert.True(t, strings.HasSuffix(lines[1], "…"))
		} else {
			assert.Contains(t, lines[1], wide)
		}
	}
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
	assert.Equal(t, 0, menu.InitialIndex)
	if assert.Len(t, menu.Items, 6) {
		for i, item := range menu.Items {
			assert.Equal(t, context.MergeFilter(i).String(), item.LabelColumns[0])
			assert.Equal(t, types.MakeMenuRadioButton(i == 0), item.Widget)
			assert.NotNil(t, item.DisabledReason)
		}
	}
	r := controller.context().Comparison
	r.Merge.Versions[3].Hash = "Work"
	r.Merge.Files = []mergegit.Entry{{Path: "file", DiffJ: true, Since: true}}
	r.SetMergeFilter(context.MergeSince)
	assert.NoError(t, binding.Handler())
	menu = ui.menus[1]
	assert.Equal(t, 6, menu.InitialIndex)
	if assert.Len(t, menu.Items, 7) {
		assert.Nil(t, menu.Items[1].DisabledReason)
		assert.NotNil(t, menu.Items[2].DisabledReason)
		assert.Equal(t, "    1", menu.Items[6].LabelColumns[1])
	}
}

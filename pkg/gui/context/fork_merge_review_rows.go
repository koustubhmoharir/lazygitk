package context

import (
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// mergeReviewRows are the rows above the files of a merge review: the parents J and K, and Final
// unless it is the merge commit itself. They are not files, so they can't be selected. Each is cut
// to width, the width of the view.
func mergeReviewRows(r *Comparison, tr *i18n.TranslationSet, width int) []*NonModelItem {
	if r == nil || r.Merge == nil {
		return nil
	}
	rows := []string{
		presentation.MergePromptRow("J  ", r.Merge.Versions[1], width),
		presentation.MergePromptRow("K  ", r.Merge.Versions[2], width),
	}
	switch final := r.Merge.Versions[3]; {
	case final.Hash == "Work":
		const role = "F  "
		text := utils.TruncateWithEllipsis(tr.MergeChoiceWorkingTree, max(0, width-utils.StringWidth(role)))
		rows = append(rows, promptmark.Label(role)+text)
	case final.Hash != r.Merge.Merge.Hash:
		rows = append(rows, presentation.MergePromptRow("F  ", final, width))
	}
	items := make([]*NonModelItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, &NonModelItem{Index: 0, Content: theme.ResolvePromptMarks(row)})
	}
	return items
}

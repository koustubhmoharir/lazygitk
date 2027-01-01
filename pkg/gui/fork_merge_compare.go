package gui

import (
	"strings"
	"sync/atomic"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// The suggestions of "Compare the merge with commit:" (see applyMergeChoice) are the commits made
// after the merge. They are listed on a worker when the prompt opens, and matched each time its
// text changes, so a long history never blocks typing.

// compareSuggestionLimit is how many matching commits are suggested.
const compareSuggestionLimit = 300

// compareSuggestionHashWidth is the width of the short hash of a suggestion's label.
const compareSuggestionHashWidth = 8

type compareCommit struct {
	hash, subject string
	// The lower-case forms are matched, so that the case of the text typed does not matter.
	lowerHash, lowerSubject string
}

// compareCommitSuggestions starts listing the commits made after merge. Until they are listed,
// there are no suggestions; then the prompt is asked again for them.
func (gui *Gui) compareCommitSuggestions(merge string) func(string) []*types.Suggestion {
	var commits atomic.Pointer[[]compareCommit]
	gui.c.OnWorker(func(gocui.Task) error {
		list, err := mergegit.CommitsAfter(merge)
		all := make([]compareCommit, 0, len(list))
		for _, c := range list {
			all = append(all, compareCommit{
				hash: c.Hash, subject: presentation.MergeSafe(c.Subject),
				lowerHash: strings.ToLower(c.Hash), lowerSubject: strings.ToLower(presentation.MergeSafe(c.Subject)),
			})
		}
		commits.Store(&all)
		gui.c.OnUIThread(func() error {
			if err != nil {
				gui.c.ErrorToast(mergeMessage(gui.c.Tr, err))
			}
			gui.c.Contexts().Suggestions.RefreshSuggestions()
			return nil
		})
		return nil
	})

	// The label is the short hash, two spaces and the subject. The colours and the width of the
	// view are read when it is drawn, on the UI thread.
	view := gui.c.Views().Suggestions
	styleLabel := func(label string) string {
		hash, subject, _ := strings.Cut(label, "  ")
		width := max(0, view.InnerWidth()-utils.StringWidth(hash)-2)
		return theme.ResolvePromptMarks(promptmark.Hash(hash)) + "  " + utils.TruncateWithEllipsis(subject, width)
	}

	return func(input string) []*types.Suggestion {
		list := commits.Load()
		if list == nil {
			return nil
		}
		needle := strings.ToLower(input)
		var result []*types.Suggestion
		for _, c := range *list {
			if !strings.Contains(c.lowerHash, needle) && !strings.Contains(c.lowerSubject, needle) {
				continue
			}
			hash := c.hash[:min(compareSuggestionHashWidth, len(c.hash))]
			result = append(result, &types.Suggestion{
				Value:      c.hash,
				Label:      hash + "  " + c.subject,
				StyleLabel: styleLabel,
			})
			if len(result) == compareSuggestionLimit {
				break
			}
		}
		return result
	}
}

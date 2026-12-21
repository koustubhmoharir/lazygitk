package presentation

import (
	"strings"
	"unicode"

	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

func MergeSafe(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '�'
		}
		return r
	}, s)
}

// MergePromptRow keeps the role and short hash visible as the menu shrinks.
// Measure plain text before adding the theme markers.
func MergePromptRow(role string, v mergegit.Version, width int) string {
	role = utils.TruncateWithEllipsis(role, max(0, width))
	remaining := width - utils.StringWidth(role)
	hash := utils.TruncateWithEllipsis(v.Hash[:min(8, len(v.Hash))], max(0, remaining))
	row := promptmark.Label(role) + promptmark.Hash(hash)
	remaining -= utils.StringWidth(hash)
	if v.Branch != "" && remaining > 1 {
		branch := utils.TruncateWithEllipsis(MergeSafe(v.Branch), remaining-1)
		row += " " + promptmark.Branch(branch)
		remaining -= 1 + utils.StringWidth(branch)
	}
	// mergegit.version puts the subject between the hash and author lines.
	_, rest, _ := strings.Cut(v.Details, "\n")
	subject, _, _ := strings.Cut(rest, "\n")
	if remaining > 2 && subject != "" {
		row += "  " + utils.TruncateWithEllipsis(MergeSafe(subject), remaining-2)
	}
	return row
}

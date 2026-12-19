package helpers

import (
	"strings"
	"unicode"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// UpdateSubtitle follows the selected line using metadata already read by blame.
func (self *BlameHelper) UpdateSubtitle() {
	view := self.c.Views().Blame
	_, line, ok := self.SelectedLine()
	if !ok {
		view.Subtitle = ""
		return
	}
	if line.CommitHash == "" {
		view.Subtitle = self.c.Tr.BlameNotCommitted
		return
	}
	commit := self.context().Result().Commits[line.CommitHash]
	view.Subtitle = utils.ShortHash(line.CommitHash) + " " + strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '�'
		}
		return r
	}, commit.Summary)
}

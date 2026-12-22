package components

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// ClickHint clicks the displayed text of an options bar command.
func (self *TestDriver) ClickHint(text string) {
	options := self.Views().Options().Content(Contains(text))
	for y, line := range strings.Split(utils.Decolorise(options.getView().Buffer()), "\n") {
		before, _, found := strings.Cut(line, text)
		if found {
			options.Click(utils.StringWidth(before), y)
			return
		}
	}
	self.Fail(fmt.Sprintf("Options hint %q not found", text))
}

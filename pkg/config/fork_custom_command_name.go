package config

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// CustomCommandName names a custom command in a message: its description, else
// its command, else its key. It is one line, and shortened.
func CustomCommandName(customCommand CustomCommand) string {
	for _, text := range []string{customCommand.Description, customCommand.Command, customCommand.Key.String()} {
		if name := strings.Join(strings.Fields(text), " "); name != "" {
			return utils.TruncateWithEllipsis(name, 60)
		}
	}
	return "(unnamed)"
}

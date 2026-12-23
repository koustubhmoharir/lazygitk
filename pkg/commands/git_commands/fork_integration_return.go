package git_commands

import "github.com/jesseduffield/lazygit/pkg/commands/oscommands"

// ReturnToAppOnConflict marks a merge or rebase terminal command so that it
// returns to the app without the press-enter prompt on success and on conflicts.
// The app presents conflicts itself. Hook and signing failures leave output
// worth reading, so they keep the prompt. A failed conflict query is not
// treated as a handled conflict.
func (self *RebaseCommands) ReturnToAppOnConflict(cmd *oscommands.CmdObj) *oscommands.CmdObj {
	return cmd.ReturnWithoutPrompt(func() bool {
		unmerged, err := self.HasUnmergedFiles()
		return err == nil && unmerged
	})
}

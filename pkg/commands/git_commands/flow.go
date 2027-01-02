package git_commands

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
)

type FlowCommands struct {
	*GitCommon
}

func NewFlowCommands(
	gitCommon *GitCommon,
) *FlowCommands {
	return &FlowCommands{
		GitCommon: gitCommon,
	}
}

func (self *FlowCommands) GitFlowEnabled() bool {
	return len(self.config.GetGitFlowPrefixMap()) > 0
}

// FinishCmdObj refuses a branch that is not a git-flow one with a message that names it. Fork: upstream's
// text takes no name (NotAGitFlowBranch), so the fork's NotGitFlowBranchNamed replaces it.
func (self *FlowCommands) FinishCmdObj(branchName string) (*oscommands.CmdObj, error) {
	prefixMap := self.config.GetGitFlowPrefixMap()

	prefixPart, suffix, ok := strings.Cut(branchName, "/")
	if !ok || prefixPart == "" || suffix == "" {
		return nil, fmt.Errorf(self.Tr.NotGitFlowBranchNamed, branchName)
	}
	prefix := prefixPart + "/"

	branchType := prefixMap[prefix]
	if branchType == "" {
		return nil, fmt.Errorf(self.Tr.NotGitFlowBranchNamed, branchName)
	}

	cmdArgs := NewGitCmd("flow").Arg(branchType, "finish", suffix).ToArgv()

	return self.cmd.New(cmdArgs), nil
}

func (self *FlowCommands) StartCmdObj(branchType string, name string) *oscommands.CmdObj {
	cmdArgs := NewGitCmd("flow").Arg(branchType, "start", name).ToArgv()

	return self.cmd.New(cmdArgs)
}

package git_commands

import (
	"fmt"
	"strconv"
	"strings"
)

// ForkUpdateComparison describes the exact commits displayed by the update menu.
type ForkUpdateComparison struct {
	Ahead, Behind                   int
	CurrentSubject, TrackingSubject string
}

func (self *SyncCommands) InspectForkUpdateComparison(current, tracking string) (ForkUpdateComparison, error) {
	var result ForkUpdateComparison
	for _, oid := range []string{current, tracking} {
		if err := validateObjectID(oid); err != nil {
			return result, err
		}
	}
	run := func(args ...string) (string, error) {
		out, _, err := self.cmd.New(NewGitCmd(args[0]).Arg(args[1:]...).ToArgv()).SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutputs()
		return strings.TrimSpace(out), err
	}
	counts, err := run("rev-list", "--left-right", "--count", current+"..."+tracking)
	if err != nil {
		return result, err
	}
	fields := strings.Fields(counts)
	if len(fields) != 2 {
		return result, fmt.Errorf("invalid divergence counts")
	}
	result.Ahead, err = strconv.Atoi(fields[0])
	if err != nil {
		return result, err
	}
	result.Behind, err = strconv.Atoi(fields[1])
	if err != nil {
		return result, err
	}
	result.CurrentSubject, err = run("show", "-s", "--format=%s", current)
	if err != nil {
		return result, err
	}
	result.TrackingSubject, err = run("show", "-s", "--format=%s", tracking)
	return result, err
}

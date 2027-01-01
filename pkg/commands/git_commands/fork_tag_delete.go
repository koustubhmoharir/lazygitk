package git_commands

import (
	"strings"

	"github.com/samber/lo"
)

// CountTagDeleteUnreachable counts the commits that would be reachable from no
// branch or tag once the tags are deleted here. The tags start the walk, as
// their objects: a tag of a commit counts that commit's history, and a tag of a
// blob or a tree counts nothing. Every other branch and tag keeps its commits,
// and the deleted tags are named by their full names, so a branch with the same
// name as a tag does not take its place.
func (self *TagCommands) CountTagDeleteUnreachable(tagNames []string) (int, error) {
	output, _, err := self.cmd.New(NewGitCmd("for-each-ref").Arg("--format=%(refname)%00%(objectname)", "refs/tags").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutputs()
	if err != nil {
		return 0, err
	}
	tagObjects := map[string]string{}
	for _, record := range strings.Split(trimTerminalLineEnding(output), "\n") {
		if name, oid, ok := strings.Cut(record, "\x00"); ok {
			tagObjects[name] = oid
		}
	}
	// A name that is not a tag has no object to start from: the deletion reports it.
	var starts []string
	deleted := lo.Map(tagNames, func(name string, _ int) string { return "refs/tags/" + name })
	for _, ref := range deleted {
		if oid, ok := tagObjects[ref]; ok {
			starts = append(starts, oid)
		}
	}
	return countUnreachableCommitsInRefs(self.GitCommon, []string{"refs/heads", "refs/remotes", "refs/tags"}, starts, deleted)
}

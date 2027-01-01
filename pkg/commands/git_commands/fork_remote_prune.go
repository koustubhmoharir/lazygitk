package git_commands

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/samber/lo"
)

// Fork: prune (g p in Remotes and Remote branches). The server is asked which
// remote-tracking branches it no longer has, with git remote prune --dry-run,
// which changes nothing. The branches it names are resolved to their refs and
// commits, and only those are deleted, each still at the commit that was listed.
// The controller is controllers/fork_remote_prune.go.

// RemotePruneCandidate is a remote-tracking branch that its remote no longer has,
// with the commit it pointed to when the server was asked.
type RemotePruneCandidate struct {
	Ref string // the full name, refs/remotes/<remote>/<branch>
	OID string
}

// remotePruneWouldPrefix starts each line of the dry run that names a branch.
// The other lines are the header and the URL, and any credential prompts.
const remotePruneWouldPrefix = " * [would prune] "

// RemotePruneCandidates asks the remote which of its remote-tracking branches
// are gone. Credentials are requested as for a fetch. The names are resolved to
// refs that exist, and names that resolve to no ref are left out.
func (self *RemoteCommands) RemotePruneCandidates(task gocui.Task, remote string) ([]RemotePruneCandidate, error) {
	// LC_ALL=C is set by the credential path, which is what parses the output.
	cmdArgs := NewGitCmd("remote").Arg("prune", "--dry-run", "--", remote).ToArgv()
	cmdObj := self.cmd.New(cmdArgs).SetWd(self.repoPaths.WorktreePath()).PromptOnCredentialRequest(task).CaptureStdout()
	if err := cmdObj.Run(); err != nil {
		return nil, err
	}
	names := parseRemotePruneDryRun(cmdObj.CapturedStdout())
	if len(names) == 0 {
		return nil, nil
	}
	return self.resolveRemotePruneNames(remote, names)
}

// parseRemotePruneDryRun returns the branch names of the lines that name a
// branch to prune, as Git writes them, such as origin/feature/a.
func parseRemotePruneDryRun(output string) []string {
	var names []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if name, ok := strings.CutPrefix(line, remotePruneWouldPrefix); ok {
			if name = strings.TrimSpace(name); name != "" {
				names = append(names, name)
			}
		}
	}
	return names
}

// resolveRemotePruneNames maps each name to the ref of the remote that it names.
// Git shortens a ref name until it is unambiguous, so a name may be the short
// form, or start with refs/ or remotes/.
func (self *RemoteCommands) resolveRemotePruneNames(remote string, names []string) ([]RemotePruneCandidate, error) {
	prefix := "refs/remotes/" + remote + "/"
	cmdArgs := NewGitCmd("for-each-ref").Arg("--format=%(refname)%00%(objectname)", prefix).ToArgv()
	output, err := self.cmd.New(cmdArgs).SetWd(self.repoPaths.WorktreePath()).DontLog().RunForStdout()
	if err != nil {
		return nil, err
	}
	objects := map[string]string{}
	for _, record := range strings.Split(trimTerminalLineEnding(output), "\n") {
		if ref, oid, ok := strings.Cut(record, "\x00"); ok {
			objects[ref] = oid
		}
	}

	var candidates []RemotePruneCandidate
	for _, name := range names {
		for _, ref := range []string{"refs/remotes/" + name, "refs/" + name, name} {
			oid, exists := objects[ref]
			if !exists || !strings.HasPrefix(ref, prefix) {
				continue
			}
			if !lo.ContainsBy(candidates, func(c RemotePruneCandidate) bool { return c.Ref == ref }) {
				candidates = append(candidates, RemotePruneCandidate{Ref: ref, OID: oid})
			}
			break
		}
	}
	slices.SortFunc(candidates, func(a, b RemotePruneCandidate) int { return strings.Compare(a.Ref, b.Ref) })
	return candidates, nil
}

// CountRemotePruneUnreachable counts the commits that would be reachable from no
// branch once the candidates are deleted. Tags keep their commits, as they do
// for the other deletions; see countUnreachableCommitsInRefs.
func (self *RemoteCommands) CountRemotePruneUnreachable(candidates []RemotePruneCandidate) (int, error) {
	starts := lo.Map(candidates, func(c RemotePruneCandidate, _ int) string { return c.OID })
	deleted := lo.Map(candidates, func(c RemotePruneCandidate, _ int) string { return c.Ref })
	return countUnreachableCommitsInRefs(self.GitCommon, []string{"refs/heads", "refs/remotes"}, starts, deleted)
}

// DeleteRemotePruneCandidates deletes the candidates' refs in one transaction.
// Each is deleted only if it still points at the commit that was listed, so if
// any ref moved, none is deleted.
func (self *RemoteCommands) DeleteRemotePruneCandidates(candidates []RemotePruneCandidate) error {
	if len(candidates) == 0 {
		return nil
	}
	var input strings.Builder
	for _, candidate := range candidates {
		fmt.Fprintf(&input, "delete %s %s\n", candidate.Ref, candidate.OID)
	}
	cmdArgs := NewGitCmd("update-ref").Arg("--stdin").ToArgv()
	return self.cmd.New(cmdArgs).SetWd(self.repoPaths.WorktreePath()).SetStdin(input.String()).Run()
}

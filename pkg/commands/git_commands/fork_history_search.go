package git_commands

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
)

// Fork: the message and text filters of Commits (see fork_search.go in modes/filtering).
// A message filter is a `git log --grep`, which ignores case; a text filter is a
// `git log -S`, which is case-sensitive. Both are literal. Their arguments come from
// historyFilterArgs, which getLogCmd adds to every log of Commits.
//
// A text filter without a path walks the whole history, which can take minutes, so it
// is a history search of its own (see HistorySearchArgs and StreamHistorySearch). Its
// tips are resolved by HistorySearchTips, and a search only walks the tips it is given
// and not those it has covered already, as the search session asks for them on stdin.
//
// Integration points: getLogCmd takes its message and text arguments from
// historyFilterArgs, and GetCommits skips the rebase rows of a message or text filter.

// historyFilterArgs returns the git log arguments of the message and text filters of
// opts, or none when neither is set.
func historyFilterArgs(opts GetCommitsOptions) []string {
	args := []string{}
	if opts.FilterMessage != "" {
		args = append(args, "--basic-regexp", "--grep="+messageGrepPattern(opts.FilterMessage))
	}
	if opts.FilterText != "" {
		// -S is literal and case-sensitive, and it does not look at merge commits.
		args = append(args, "-S"+opts.FilterText, "--no-textconv")
	}
	return args
}

// messageGrepPattern turns a message into a basic regular expression that matches the
// message literally and ignores its case. `git log -i` is not used: it would make -S
// and --author ignore case too. Each letter with two cases is spelled out, as `[rR]`
// for an ASCII letter and as `\(é\|É\)` for another one, since a bracket does not take
// a multi-byte letter in every locale. Each special character of a basic regular
// expression is either in brackets of its own or escaped, and everything else is
// literal as it is.
func messageGrepPattern(message string) string {
	var b strings.Builder
	for _, r := range message {
		switch r {
		case '.', '*', '[', ']', '$':
			b.WriteString("[" + string(r) + "]")
		case '^':
			b.WriteString(`\^`)
		case '\\':
			b.WriteString(`\\`)
		default:
			lower, upper := unicode.ToLower(r), unicode.ToUpper(r)
			switch {
			case lower == upper:
				b.WriteRune(r)
			case r < utf8.RuneSelf:
				b.WriteString("[" + string(lower) + string(upper) + "]")
			default:
				b.WriteString(`\(` + string(lower) + `\|` + string(upper) + `\)`)
			}
		}
	}
	return b.String()
}

// HistorySearchArgs returns the git command of a history search for opts, without its
// revisions, which come on stdin. It is the command that the search session stops, so
// its arguments do not depend on the tips.
func HistorySearchArgs(opts GetCommitsOptions) []string {
	return NewGitCmd("log").
		Arg("--stdin", "--ignore-missing").
		Arg("--oneline").
		Arg(prettyFormat).
		Arg("--abbrev=40").
		ArgIf(opts.FilterAuthor != "", "--author="+opts.FilterAuthor).
		Arg(historyFilterArgs(opts)...).
		Arg("--no-show-signature").
		Arg("--").
		ToArgv()
}

// HistorySearchTips returns the commits that a history search of the log walks from:
// the commit of refName, or, when all is set, the commits of every ref and HEAD, as
// `git log --all` shows them. The hashes are sorted and unique. HEAD may be unborn,
// and then it has no commit to add.
func (self *CommitLoader) HistorySearchTips(refName string, all bool) ([]string, error) {
	var output string
	var err error
	if all {
		output, err = self.cmd.New(NewGitCmd("for-each-ref").Arg("--format=%(objectname)").ToArgv()).DontLog().RunWithOutput()
		if err != nil {
			return nil, err
		}
		if head, headErr := self.cmd.New(NewGitCmd("rev-parse").Arg("--verify", "--quiet", "HEAD^{commit}").ToArgv()).DontLog().RunWithOutput(); headErr == nil {
			output += "\n" + head
		}
	} else {
		// A ref without a commit, such as an unborn HEAD, has no tips.
		output, err = self.cmd.New(NewGitCmd("rev-parse").Arg("--verify", "--quiet", refName+"^{commit}").ToArgv()).DontLog().RunWithOutput()
		if err != nil {
			return []string{}, nil
		}
	}
	return uniqueSortedHashes(strings.Fields(output)), nil
}

// uniqueSortedHashes returns hashes sorted, without duplicates.
func uniqueSortedHashes(hashes []string) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, hash := range hashes {
		if !seen[hash] {
			seen[hash] = true
			result = append(result, hash)
		}
	}
	sort.Strings(result)
	return result
}

// existingCommits returns the hashes, of those given, whose objects exist.
func (self *CommitLoader) existingCommits(hashes []string) ([]string, error) {
	if len(hashes) == 0 {
		return hashes, nil
	}
	output, err := self.cmd.New(NewGitCmd("cat-file").Arg("--batch-check=%(objectname)").ToArgv()).
		SetStdin(strings.Join(hashes, "\n") + "\n").DontLog().RunWithOutput()
	if err != nil {
		return nil, err
	}
	// A missing object is reported as "<hash> missing".
	existing := []string{}
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		if fields := strings.Fields(line); len(fields) == 1 {
			existing = append(existing, fields[0])
		}
	}
	return existing, nil
}

// StreamHistorySearch runs the history search of opts from the tips, and not from the
// commits reachable from covered, and calls onCommit for each commit it finds, in the
// order of git log. It returns when the search ends, or when onCommit returns true to
// stop it. A stopped command returns an error that matches oscommands.ErrCommandStopped, and
// one that fails returns what Git said.
// Without tips it runs nothing.
func (self *CommitLoader) StreamHistorySearch(opts GetCommitsOptions, tips []string, covered []string, onCommit func(*models.Commit) bool) error {
	if len(tips) == 0 {
		return nil
	}
	// --ignore-missing does not skip a negative revision that is missing, which git then
	// fails on, so the covered tips that were garbage collected are left out.
	covered, err := self.existingCommits(covered)
	if err != nil {
		return err
	}
	lines := make([]string, 0, len(tips)+len(covered))
	lines = append(lines, tips...)
	for _, hash := range covered {
		lines = append(lines, "^"+hash)
	}
	cmdObj := self.cmd.New(HistorySearchArgs(opts)).SetStdin(strings.Join(lines, "\n") + "\n").DontLog().ReportExitError()
	return cmdObj.RunAndProcessLines(func(line string) (bool, error) {
		if line == "" || line[0] != '+' {
			return false, nil
		}
		commit := self.extractCommitFromLine(opts.HashPool, line[1:], false)
		if commit == nil {
			return false, nil
		}
		return onCommit(commit), nil
	})
}

// hasMessageOrText reports whether the message or the text filter is set.
func (opts GetCommitsOptions) hasMessageOrText() bool {
	return opts.FilterMessage != "" || opts.FilterText != ""
}

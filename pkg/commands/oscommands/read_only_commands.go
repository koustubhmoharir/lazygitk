package oscommands

import (
	"strings"

	"github.com/samber/lo"
)

// Fork: which git commands only read. A command that only reads can be
// stopped at once, and need not wait for output that another process holds
// open. Anything not listed here is not read-only.

// readOnlySubcommands are git subcommands that never write.
var readOnlySubcommands = []string{
	"blame", "cat-file", "check-ref-format", "diff", "diff-files",
	"diff-index", "diff-tree", "for-each-ref", "grep", "log",
	"ls-files", "ls-remote", "ls-tree", "merge-base", "merge-tree", "name-rev",
	"rev-list", "rev-parse", "shortlog", "show", "show-ref", "status", "var",
	"version",
}

// Options of git itself that come before the subcommand. Those that take a
// value are listed separately; the value is the next argument, or follows
// an '=' in the same argument.
var (
	gitGlobalOptionsWithValue = []string{"-c", "-C", "--git-dir", "--work-tree", "--namespace", "--super-prefix", "--config-env"}
	gitGlobalFlags            = []string{
		"-p", "-P", "--paginate", "--no-pager", "--no-replace-objects", "--bare",
		"--no-optional-locks", "--literal-pathspecs", "--glob-pathspecs",
		"--noglob-pathspecs", "--icase-pathspecs", "--no-advice",
	}
)

// gitSubcommand returns the subcommand of a git command line and the arguments
// after it. ok is false if args is not a git command, or if it has a global
// option that is not known here.
func gitSubcommand(args []string) (name string, rest []string, ok bool) {
	if len(args) == 0 || args[0] != "git" {
		return "", nil, false
	}
	i := 1
	for i < len(args) {
		arg := args[i]
		if lo.Contains(gitGlobalOptionsWithValue, arg) {
			i += 2
			continue
		}
		if hasValueInArg(arg, gitGlobalOptionsWithValue) {
			i++
			continue
		}
		if lo.Contains(gitGlobalFlags, arg) {
			i++
			continue
		}
		if strings.HasPrefix(arg, "-") {
			return "", nil, false
		}
		return arg, args[i+1:], true
	}
	return "", nil, false
}

// hasValueInArg reports whether arg is one of options written with its value,
// as in --git-dir=path.
func hasValueInArg(arg string, options []string) bool {
	for _, option := range options {
		if strings.HasPrefix(arg, option+"=") {
			return true
		}
	}
	return false
}

// ReadsOnly reports whether the command line is a git command that only reads.
func ReadsOnly(args []string) bool {
	name, rest, ok := gitSubcommand(args)
	if !ok {
		return false
	}
	switch {
	case lo.Contains(readOnlySubcommands, name):
		return true
	case name == "config":
		return configReadsOnly(rest)
	case name == "symbolic-ref":
		return symbolicRefReadsOnly(rest)
	case name == "stash":
		return len(rest) > 0 && (rest[0] == "list" || rest[0] == "show")
	case name == "worktree":
		return len(rest) > 0 && rest[0] == "list"
	case name == "reflog":
		return len(rest) > 0 && rest[0] == "show"
	}
	return false
}

// Subcommand returns the git subcommand of a command line, or "" if it is not
// a git command.
func Subcommand(args []string) string {
	name, _, _ := gitSubcommand(args)
	return name
}

// StopsWithoutAsking reports whether lazygitk may stop the command at once.
// That is so for commands that only read, and for fetch, push and clone. A
// clone writes only into the folder it creates, so stopping it cannot leave a
// repository half-changed, and Git removes that folder when it stops.
func StopsWithoutAsking(args []string) bool {
	if ReadsOnly(args) {
		return true
	}
	name, _, ok := gitSubcommand(args)
	return ok && (name == "fetch" || name == "push" || name == "clone")
}

var (
	configReadOptions  = []string{"--get", "--get-all", "--get-regexp", "--get-urlmatch", "--get-color", "--get-colorbool", "--list", "-l"}
	configWriteOptions = []string{"--add", "--replace-all", "--unset", "--unset-all", "--rename-section", "--remove-section", "--edit", "-e"}
)

// configReadsOnly reports whether the arguments of git config ask for a read.
// A listing takes no key; a get takes one key, so a key and a value together,
// which would set the key, are never read-only.
func configReadsOnly(args []string) bool {
	reads, list := false, false
	positional := 0
	for _, arg := range args {
		switch {
		case lo.Contains(configWriteOptions, arg):
			return false
		case arg == "--list" || arg == "-l":
			reads, list = true, true
		case lo.Contains(configReadOptions, arg):
			reads = true
		case !strings.HasPrefix(arg, "-"):
			positional++
		}
	}
	if list {
		return positional == 0
	}
	return reads && positional <= 1
}

// symbolicRefReadsOnly reports whether git symbolic-ref is given only a ref,
// and no new target. Options it does not know are not read-only.
func symbolicRefReadsOnly(args []string) bool {
	positional := 0
	for _, arg := range args {
		switch arg {
		case "-q", "--quiet", "--short", "--no-recurse":
		default:
			if strings.HasPrefix(arg, "-") {
				return false
			}
			positional++
		}
	}
	return positional == 1
}

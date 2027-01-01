package git_commands

import (
	"strconv"
	"strings"
)

// Fork: the All files list reads the ignored entries of the working tree here. The tracked ones come
// from AllRepoFiles, and the changed ones from the status (see filetree/fork_all_files.go).

// IgnoredRepoPaths returns the ignored entries of the working tree, as git ls-files reports them with
// --directory: a folder that holds no tracked file is one entry with a trailing "/", and the other
// ignored files are listed one by one. The paths are relative to the repo root.
func (self *WorkingTreeCommands) IgnoredRepoPaths() ([]string, error) {
	cmdArgs := NewGitCmd("ls-files").Arg("-z", "-o", "-i", "--exclude-standard", "--directory").ToArgv()
	output, err := self.cmd.New(cmdArgs).DontLog().RunForStdout()
	if err != nil {
		return nil, err
	}
	if output == "" {
		return []string{}, nil
	}
	return strings.Split(strings.TrimRight(output, "\x00"), "\x00"), nil
}

// IgnoreRule is the rule that ignores a path, as git check-ignore reports it.
type IgnoreRule struct {
	// Source is the file the rule is in, relative to the repo root, or an absolute path for a rule
	// of the user's global excludes file.
	Source  string
	Line    int
	Pattern string
}

// IgnoreRuleFor returns the rule that ignores the path, and whether there is one. A negated rule
// (one that starts with "!") keeps the path, so it counts as none.
func (self *WorkingTreeCommands) IgnoreRuleFor(path string) (IgnoreRule, bool, error) {
	cmdArgs := NewGitCmd("check-ignore").Arg("-v", "-z", "--stdin").ToArgv()
	// The "./" keeps a name that starts with ":" from being read as pathspec magic; the command
	// doesn't support literal pathspecs.
	stdout, stderr, err := self.cmd.New(cmdArgs).SetStdin("./" + path + "\x00").DontLog().RunWithOutputs()
	if strings.TrimSpace(stdout) == "" {
		// git check-ignore exits with 1 when no rule matches, and says nothing.
		if err != nil && strings.TrimSpace(stderr) != "" {
			return IgnoreRule{}, false, err
		}
		return IgnoreRule{}, false, nil
	}
	fields := strings.Split(strings.TrimSuffix(stdout, "\x00"), "\x00")
	if len(fields) < 4 {
		return IgnoreRule{}, false, nil
	}
	line, err := strconv.Atoi(fields[1])
	if err != nil {
		return IgnoreRule{}, false, err
	}
	rule := IgnoreRule{Source: fields[0], Line: line, Pattern: fields[2]}
	return rule, !strings.HasPrefix(rule.Pattern, "!"), nil
}

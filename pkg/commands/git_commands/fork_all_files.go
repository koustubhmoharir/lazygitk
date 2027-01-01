package git_commands

import (
	"path"
	"path/filepath"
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

// IgnoredUnder is what is ignored under a path, as git ls-files lists it without --directory.
type IgnoredUnder struct {
	// Files are the ignored files. Each is relative to the repo root, and may be a link.
	Files []string
	// Repositories are the nested repositories and linked worktrees under the path, without their
	// trailing "/". They are not files of the repository, so they are never removed or staged.
	Repositories []string
}

// IgnoredFilesUnder lists what is ignored under the path, which is read literally. Git lists an ignored
// folder's files one by one, and a nested repository or linked worktree as one entry ending in "/".
func (self *WorkingTreeCommands) IgnoredFilesUnder(path string) (IgnoredUnder, error) {
	cmdArgs := NewGitCmd("ls-files").Arg("-z", "-o", "-i", "--exclude-standard", "--", path).ToArgv()
	output, err := self.cmd.New(cmdArgs).AddEnvVars(literalPathspecsEnv).DontLog().RunForStdout()
	if err != nil {
		return IgnoredUnder{}, err
	}
	return self.separateRepositories(nulPaths([]byte(output))), nil
}

// separateRepositories splits what git ls-files lists into files and repositories. Git doesn't recognise
// a linked worktree whose repository was moved or deleted, and lists its files as if they were the
// folder's own; nothing else may have them, so every folder with a .git entry counts as a repository.
func (self *WorkingTreeCommands) separateRepositories(entries []string) IgnoredUnder {
	var listed IgnoredUnder
	named := map[string]bool{}
	addRepository := func(path string) {
		if !named[path] {
			named[path] = true
			listed.Repositories = append(listed.Repositories, path)
		}
	}

	// repositoryOf returns the topmost repository that a folder is in, or "".
	known := map[string]string{".": ""}
	var repositoryOf func(folder string) string
	repositoryOf = func(folder string) string {
		repository, ok := known[folder]
		if !ok {
			repository = repositoryOf(path.Dir(folder))
			if repository == "" && hasGitEntry(filepath.Join(self.repoPaths.WorktreePath(), filepath.FromSlash(folder))) {
				repository = folder
			}
			known[folder] = repository
		}
		return repository
	}

	for _, entry := range entries {
		if repository, ok := strings.CutSuffix(entry, "/"); ok {
			addRepository(repository)
		} else if repository := repositoryOf(path.Dir(entry)); repository != "" {
			addRepository(repository)
		} else {
			listed.Files = append(listed.Files, entry)
		}
	}
	return listed
}

// TrackedFilesUnder returns the paths in the index under the given path, read literally. A file
// that is staged as new is in the index, so it is among them.
func (self *WorkingTreeCommands) TrackedFilesUnder(path string) ([]string, error) {
	cmdArgs := NewGitCmd("ls-files").Arg("-z", "-c", "--", path).ToArgv()
	output, err := self.cmd.New(cmdArgs).AddEnvVars(literalPathspecsEnv).DontLog().RunForStdout()
	if err != nil {
		return nil, err
	}
	return nulPaths([]byte(output)), nil
}

// StageIgnoredFiles adds the ignored files to the index with git add -f, so that Git tracks them. The
// paths are literal, and are sent on stdin as NUL-separated pathspecs, so that a name is never read as a
// pattern or an option.
func (self *WorkingTreeCommands) StageIgnoredFiles(paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	var stdin strings.Builder
	for _, path := range paths {
		stdin.WriteString(path)
		stdin.WriteByte(0)
	}
	cmdArgs := NewGitCmd("add").
		Arg("-f", "--pathspec-from-file=-", "--pathspec-file-nul").
		ToArgv()

	return self.cmd.New(cmdArgs).AddEnvVars(literalPathspecsEnv).SetStdin(stdin.String()).Run()
}

// IgnoreRule is the rule that ignores a path, as git check-ignore reports it.
type IgnoreRule struct {
	// Source is the file the rule is in, relative to the repo root, or an absolute path for a rule
	// of the user's global excludes file.
	Source  string
	Line    int
	Pattern string
}

// IsNegated reports whether the rule starts with "!", which keeps the paths it matches from being ignored.
func (rule IgnoreRule) IsNegated() bool {
	return strings.HasPrefix(rule.Pattern, "!")
}

// IgnoreRuleFor returns the rule that ignores the path, and whether there is one. A negated rule
// (one that starts with "!") keeps the path, so it counts as none.
func (self *WorkingTreeCommands) IgnoreRuleFor(path string) (IgnoreRule, bool, error) {
	rules, err := self.IgnoreRulesFor([]string{path})
	if err != nil {
		return IgnoreRule{}, false, err
	}
	rule, ok := rules[path]
	if !ok {
		return IgnoreRule{}, false, nil
	}
	return rule, !rule.IsNegated(), nil
}

// IgnoreRulesFor returns, by path, the last rule that git check-ignore reports for each of the paths.
// A negated rule is returned too, as it is the last one that matches. A path that no rule matches is
// left out. The rules are matched against tracked files, and folders that hold some, as well (--no-index).
func (self *WorkingTreeCommands) IgnoreRulesFor(paths []string) (map[string]IgnoreRule, error) {
	cmdArgs := NewGitCmd("check-ignore").Arg("-v", "-z", "--stdin", "--no-index").ToArgv()
	var stdin strings.Builder
	for _, path := range paths {
		// The "./" keeps a name that starts with ":" from being read as pathspec magic; the command
		// doesn't support literal pathspecs. The output repeats the path with the same prefix.
		stdin.WriteString("./" + path + "\x00")
	}
	stdout, stderr, err := self.cmd.New(cmdArgs).SetStdin(stdin.String()).DontLog().RunWithOutputs()
	rules := map[string]IgnoreRule{}
	if strings.TrimSpace(stdout) == "" {
		// git check-ignore exits with 1 when no rule matches, and says nothing.
		if err != nil && strings.TrimSpace(stderr) != "" {
			return nil, err
		}
		return rules, nil
	}
	// Each match is four fields: source, line, pattern and path.
	fields := strings.Split(strings.TrimSuffix(stdout, "\x00"), "\x00")
	for i := 0; i+3 < len(fields); i += 4 {
		line, err := strconv.Atoi(fields[i+1])
		if err != nil {
			return nil, err
		}
		path := strings.TrimPrefix(fields[i+3], "./")
		rules[path] = IgnoreRule{Source: fields[i], Line: line, Pattern: fields[i+2]}
	}
	return rules, nil
}

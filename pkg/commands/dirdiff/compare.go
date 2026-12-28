package dirdiff

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The candidates of each directory are the files git lists for it, so that ignored files are
// left out by git's own rules. A directory in a work tree is listed by its repository. Any
// other, and one that its repository ignores or that git refuses, is listed with its
// .gitignore files alone, against a repository made for the purpose outside both directories.

// Entry is a path that differs, relative to both directories and separated by slashes.
type Entry struct {
	Path   string
	Status string
}

// Result is the paths that differ, sorted, with the number of files and directories that could
// not be read and why the first of them could not.
type Result struct {
	Entries    []Entry
	Unreadable int
	Reason     string
}

// Compare lists the files that differ between the two directories. A path is left out only when
// every directory that has it ignores it.
func Compare(ctx context.Context, left string, right string) (Result, error) {
	lister := &lister{ctx: ctx, roots: []string{left, right}}
	defer lister.close()

	candidates := map[string]bool{}
	for _, root := range lister.roots {
		lister.root = root
		if err := lister.list("", lister.usesRepository(root)); err != nil {
			return Result{}, cmpFirst(ctx.Err(), err)
		}
		for _, path := range lister.files {
			candidates[path] = true
		}
		lister.files = nil
	}

	result := Result{}
	for _, path := range slices.Sorted(maps.Keys(candidates)) {
		status, err := EntryStatus(ctx, left, right, path)
		if ctx.Err() != nil {
			return Result{}, ctx.Err()
		}
		if err != nil && !lister.underUnreadable(path) {
			lister.unreadableFiles++
			lister.note(err.Error())
		}
		if status != Same {
			result.Entries = append(result.Entries, Entry{Path: path, Status: status})
		}
	}
	result.Unreadable = lister.unreadableFiles + len(lister.unreadableDirs)
	result.Reason = lister.reason
	return result, nil
}

type lister struct {
	ctx   context.Context
	roots []string
	// root is the compared directory that is being listed, and files are its candidates.
	root  string
	files []string
	// emptyRepo is the repository that directories without one are listed against, made when
	// first needed.
	emptyRepo string

	unreadableDirs  []string
	unreadableFiles int
	reason          string
}

func (self *lister) close() {
	if self.emptyRepo != "" {
		_ = os.RemoveAll(self.emptyRepo)
	}
}

func (self *lister) note(reason string) {
	if self.reason == "" {
		self.reason = reason
	}
}

func (self *lister) underUnreadable(path string) bool {
	return slices.ContainsFunc(self.unreadableDirs, func(dir string) bool { return strings.HasPrefix(path, dir+"/") })
}

// git runs git in dir, with nothing inherited that would point it at another repository.
func (self *lister) git(dir string, args ...string) (string, string, error) {
	cmd := exec.CommandContext(self.ctx, "git", append([]string{"-c", "core.fsmonitor=false"}, args...)...)
	cmd.Dir = dir
	cmd.Env = slices.DeleteFunc(os.Environ(), func(variable string) bool {
		name, _, _ := strings.Cut(variable, "=")
		return slices.Contains([]string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_LITERAL_PATHSPECS"}, name)
	})
	// The warnings about unreadable directories are read, so they are asked for in English.
	cmd.Env = append(cmd.Env, "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C")
	// A cancelled listing doesn't wait for what git itself started.
	cmd.WaitDelay = time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// usesRepository reports whether dir is listed by the repository it is in. The user chose dir,
// so a repository that ignores dir itself does not hide what is in it.
func (self *lister) usesRepository(dir string) bool {
	out, _, err := self.git(dir, "rev-parse", "--is-inside-work-tree", "--show-prefix", "--show-toplevel")
	lines := strings.Split(out, "\n")
	if err != nil || len(lines) < 3 || lines[0] != "true" {
		return false
	}
	prefix, toplevel := lines[1], lines[2]
	if prefix == "" {
		return true
	}
	// Exit status 1 says that the path is not ignored.
	_, _, err = self.git(toplevel, "check-ignore", "--quiet", "--no-index", "--", "./"+prefix)
	var exit *exec.ExitError
	return errors.As(err, &exit) && exit.ExitCode() == 1
}

var unreadableDirWarning = regexp.MustCompile(`(?m)^warning: could not open directory '(.*)/': (.*)$`)

// list adds the candidates below the directory at prefix, which is "" or ends in a slash.
func (self *lister) list(prefix string, repository bool) error {
	dir := filepath.Join(self.root, filepath.FromSlash(prefix))
	var args []string
	// The directory's place in its repository, which the warnings' paths start with.
	place := ""
	if repository {
		out, _, err := self.git(dir, "rev-parse", "--show-prefix")
		if err != nil {
			return err
		}
		place = strings.TrimSuffix(out, "\n")
		args = []string{"ls-files", "-z", "--cached", "--others", "--exclude-standard"}
	} else {
		if err := self.makeEmptyRepo(); err != nil {
			return err
		}
		args = []string{
			"--git-dir=" + self.emptyRepo, "--work-tree=" + dir, "-c", "core.bare=false",
			"ls-files", "-z", "--others", "--exclude-per-directory=.gitignore",
		}
	}

	out, warnings, err := self.git(dir, args...)
	if err != nil {
		return fmt.Errorf("git ls-files in %s: %w: %s", dir, err, strings.TrimSpace(warnings))
	}
	for _, match := range unreadableDirWarning.FindAllStringSubmatch(warnings, -1) {
		path, ok := strings.CutPrefix(match[1]+"/", place)
		if !ok {
			continue
		}
		unreadable := prefix + strings.TrimSuffix(path, "/")
		// A directory that both sides can't read is counted for each.
		self.unreadableDirs = append(self.unreadableDirs, unreadable)
		self.note(filepath.Join(self.root, filepath.FromSlash(unreadable)) + ": " + strings.ToLower(match[2]))
	}

	names := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
	// git lists a directory that is a submodule's place in the repository above as itself.
	if repository && slices.Contains(names, "./") {
		return self.list(prefix, false)
	}
	for _, name := range names {
		if err := self.ctx.Err(); err != nil {
			return err
		}
		if name == "" {
			continue
		}
		if err := self.add(prefix, name); err != nil {
			return err
		}
	}
	return nil
}

// add takes one path that git listed in the directory at prefix.
func (self *lister) add(prefix string, name string) error {
	// A nested repository comes out as its directory.
	name, nested := strings.CutSuffix(name, "/")
	path := prefix + name
	kind, _, err := Lstat(self.root, path)
	switch {
	case err != nil:
		self.files = append(self.files, path)
		return nil
	// A tracked file may be gone, or below what is now a link.
	case kind == Missing || kind == Blocked:
		return nil
	case kind != Directory:
		self.files = append(self.files, path)
		return nil
	}

	dir := filepath.Join(self.root, filepath.FromSlash(path))
	_, err = os.Lstat(filepath.Join(dir, ".git"))
	switch {
	case err == nil:
		// A repository of its own. One that git does not take for one is listed as plain files.
		out, _, err := self.git(dir, "rev-parse", "--is-inside-work-tree", "--show-prefix")
		return self.list(path+"/", err == nil && out == "true\n\n")
	case !errors.Is(err, fs.ErrNotExist):
		self.unreadableDirs = append(self.unreadableDirs, path)
		self.note(err.Error())
		return nil
	case nested || self.isSubmodule(prefix, name):
		return self.list(path+"/", false)
	}
	// A tracked file replaced by a directory, whose files git lists by themselves.
	return nil
}

// isSubmodule reports whether the index of the repository at prefix has a submodule at name. An
// uninitialized one has no .git, and git lists nothing that is in it.
func (self *lister) isSubmodule(prefix string, name string) bool {
	out, _, err := self.git(filepath.Join(self.root, filepath.FromSlash(prefix)),
		"--literal-pathspecs", "ls-files", "--stage", "--", name)
	return err == nil && strings.HasPrefix(out, "160000 ")
}

func (self *lister) makeEmptyRepo() error {
	if self.emptyRepo != "" {
		return nil
	}
	resolve := func(path string) string {
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			return resolved
		}
		return path
	}
	bases := []string{os.TempDir()}
	for _, find := range []func() (string, error){os.UserCacheDir, os.UserHomeDir} {
		if base, err := find(); err == nil {
			bases = append(bases, base)
		}
	}
	for _, base := range bases {
		inside := slices.ContainsFunc(self.roots, func(root string) bool {
			rel, err := filepath.Rel(resolve(root), resolve(base))
			return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
		})
		if inside {
			continue
		}
		repo, err := os.MkdirTemp(base, "lazygit-compare-")
		if err != nil {
			continue
		}
		self.emptyRepo = repo
		_, stderr, err := self.git(repo, "init", "--quiet", "--bare", "--template=", repo)
		if err != nil {
			return fmt.Errorf("git init: %w: %s", err, strings.TrimSpace(stderr))
		}
		return nil
	}
	return errors.New("no temporary directory outside the compared directories could be made")
}

package helpers

import (
	"os"
	"path/filepath"
	"strings"
)

// Fork: the folders that n c and n r work with (fork_clone.go, fork_create_repo.go). Their rules are
// kept apart from the prompts so that they can be tested with real folders.

// cloneFolderName is the folder that Git names a clone after: the last part of the URL or path, without
// trailing slashes, a final /.git or .git. It is "" when nothing is left.
func cloneFolderName(url string) string {
	name := strings.TrimRight(url, "/")
	name = strings.TrimSuffix(name, "/.git")
	name = strings.TrimSuffix(name, ".git")
	name = strings.TrimRight(name, "/")
	// A backslash ends a part too, for a local path on Windows.
	if i := strings.LastIndexAny(name, "/:\\"); i >= 0 {
		name = name[i+1:]
	}
	return name
}

// resolveCloneURL returns the URL to clone. A URL or a scp-like address (host:path) is returned as it
// is; a local path is resolved as the folder prompts resolve theirs, so that ~ and relative paths work.
func resolveCloneURL(input string, base string, home string) string {
	if isRemoteURLSyntax(input) || filepath.IsAbs(input) {
		return input
	}
	return resolveRepoPath(input, base, home)
}

// isRemoteURLSyntax reports whether input has the form of a URL or of host:path. A drive letter, as
// in C:\repo, is not that form.
func isRemoteURLSyntax(input string) bool {
	if strings.Contains(input, "://") {
		return true
	}
	i := strings.IndexByte(input, ':')
	return i > 1 && !strings.ContainsAny(input[:i], `/\`)
}

// folderIsEmpty reports whether the folder at path has no entries. An unreadable one is not empty.
func folderIsEmpty(path string) bool {
	entries, err := os.ReadDir(path)
	return err == nil && len(entries) == 0
}

// displayRepoPath shortens path for a message: the home folder is shown as ~.
func displayRepoPath(path string, home string) string {
	if home == "" {
		return path
	}
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home+string(filepath.Separator)) {
		return "~" + path[len(home):]
	}
	return path
}

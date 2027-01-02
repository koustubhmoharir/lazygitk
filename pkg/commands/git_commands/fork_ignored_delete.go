package git_commands

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Fork: All files' x deletes ignored files from disk. Git has no copy of them, so this code removes
// nothing it was not asked to remove, and it never uses git clean, which removes whole folders with
// the files that were not named (Git 2.51 does this for git clean -d -X -- build/x/a).
//
// The caller lists the files with IgnoredFilesUnder, confirms, lists them again, and passes the files
// that are in both lists to DeleteIgnoredFiles. RemoveEmptyFolders then removes the folders that are
// empty. Removal is one file at a time with os.Remove, which never follows a link, and RemoveAll is
// never used.

// DeleteResult says what DeleteIgnoredFiles did.
type DeleteResult struct {
	// Deleted is the number of files that were removed.
	Deleted int
	// Left is the number of files that remain: those that failed, and those that were not reached
	// because the deletion stopped.
	Left int
	// Err is the first error, if any file failed.
	Err error
	// Stopped says that the stop function ended the deletion before its last file.
	Stopped bool
}

// DeleteIgnoredFiles removes the paths, which are files of the worktree inside the selected path, one
// by one. Before each file, stop is asked whether to end; when it says so, the rest are left. A path is
// removed only when it is inside the selected path, names no folder, and has no link among the folders
// above it, which is checked just before the removal. A failed file is left, and the others go on.
func DeleteIgnoredFiles(worktree string, selected string, paths []string, stop func() bool) DeleteResult {
	var result DeleteResult
	for i, file := range paths {
		if stop != nil && stop() {
			result.Stopped = true
			result.Left += len(paths) - i
			break
		}
		if err := removeIgnoredFile(worktree, selected, file); err != nil {
			if result.Err == nil {
				result.Err = err
			}
			result.Left++
			continue
		}
		result.Deleted++
	}
	return result
}

// removeIgnoredFile removes one file, if the checks allow it.
func removeIgnoredFile(worktree string, selected string, file string) error {
	if !isCleanRelativePath(file) || !isInsideSelected(selected, file) {
		return fmt.Errorf("%s is outside %s", file, selected)
	}
	full, err := checkedParentsOf(worktree, file)
	if err != nil {
		return err
	}
	info, err := os.Lstat(full)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("%s is a directory now", file)
	}
	return os.Remove(full)
}

// RemoveEmptyFolders removes the folders that the deletion of files has left empty, deepest first, as
// far up as the selected path. With wholeFolder, for an ignored folder that is deleted as a whole, every
// empty folder in it goes, and then the folder itself. Nothing in a repository of its own is touched:
// Git needs the empty folders in .git. A folder that is reached through a link stays too. It returns
// the first error.
func RemoveEmptyFolders(worktree string, selected string, wholeFolder bool, files []string) error {
	candidates := map[string]bool{}
	for _, file := range files {
		for folder := path.Dir(file); folder != "." && isInsideSelected(selected, folder); folder = path.Dir(folder) {
			candidates[folder] = wholeFolder || folder != selected
		}
	}
	if wholeFolder && isCleanRelativePath(selected) {
		for _, folder := range foldersIn(worktree, selected) {
			candidates[folder] = true
		}
	}

	var folders []string
	for folder, remove := range candidates {
		if remove {
			folders = append(folders, folder)
		}
	}
	// A folder's path is longer than that of the folder it is in.
	sort.Slice(folders, func(i, j int) bool { return len(folders[i]) > len(folders[j]) })

	var firstErr error
	for _, folder := range folders {
		if !isCleanRelativePath(folder) {
			continue
		}
		full, err := checkedFolder(worktree, strings.Split(folder, "/"))
		if err != nil {
			continue
		}
		// os.Remove refuses a folder that isn't empty, but that is no error here.
		if empty, err := isEmptyFolder(full); err != nil || !empty {
			continue
		}
		if err := os.Remove(full); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// foldersIn returns the folder and the folders in it, as slash-separated paths relative to the worktree,
// without repositories of their own and what they hold. Links are not followed.
func foldersIn(worktree string, selected string) []string {
	root, err := checkedFolder(worktree, strings.Split(selected, "/"))
	if err != nil {
		return nil
	}
	var folders []string
	_ = filepath.WalkDir(root, func(current string, entry fs.DirEntry, err error) error {
		if entry == nil || !entry.IsDir() {
			return nil
		}
		if err != nil || entry.Name() == ".git" || hasGitEntry(current) {
			return filepath.SkipDir
		}
		if rel, err := filepath.Rel(worktree, current); err == nil {
			folders = append(folders, filepath.ToSlash(rel))
		}
		return nil
	})
	return folders
}

// hasGitEntry reports whether the folder is a repository of its own: it has a .git folder, or the .git
// file of a linked worktree or a submodule, even one that points to nothing.
func hasGitEntry(folder string) bool {
	_, err := os.Lstat(filepath.Join(folder, ".git"))
	return err == nil
}

// IgnoredSize adds up the sizes of the paths, which are read with Lstat, so that a link counts as the
// link and not what it points to. A path that can't be read counts as nothing.
func IgnoredSize(worktree string, paths []string) int64 {
	var total int64
	for _, file := range paths {
		info, err := os.Lstat(filepath.Join(worktree, filepath.FromSlash(file)))
		if err == nil {
			total += info.Size()
		}
	}
	return total
}

// IntersectPaths returns the paths that are in both lists, in the order of the first.
func IntersectPaths(first []string, second []string) []string {
	inSecond := make(map[string]bool, len(second))
	for _, file := range second {
		inSecond[file] = true
	}
	var both []string
	for _, file := range first {
		if inSecond[file] {
			both = append(both, file)
		}
	}
	return both
}

// isCleanRelativePath reports whether the path is relative to the repository, slash-separated, and
// does not leave it: it has no "..", no empty part and no leading slash.
func isCleanRelativePath(file string) bool {
	return file != "" && !path.IsAbs(file) && path.Clean(file) == file && file != "."
}

// isInsideSelected reports whether the file is the selected path or is inside it. "." selects every file.
func isInsideSelected(selected string, file string) bool {
	return selected == "." || file == selected || strings.HasPrefix(file, selected+"/")
}

// checkedParentsOf returns the full path of the file, after checking that each folder above it is a
// real folder and not a link, so that nothing outside the worktree is touched. The file itself is not
// checked here.
func checkedParentsOf(worktree string, file string) (string, error) {
	parts := strings.Split(file, "/")
	if _, err := checkedFolder(worktree, parts[:len(parts)-1]); err != nil {
		return "", errors.New(file + " is not reached through directories of its own: " + err.Error())
	}
	return filepath.Join(worktree, filepath.FromSlash(file)), nil
}

// checkedFolder returns the full path of the folder with the given parts, after checking that each part is a
// real folder and not a link.
func checkedFolder(worktree string, parts []string) (string, error) {
	dir := worktree
	for _, part := range parts {
		dir = filepath.Join(dir, part)
		info, err := os.Lstat(dir)
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return "", fmt.Errorf("%s is a link or not a directory", part)
		}
	}
	return dir, nil
}

// isEmptyFolder reports whether the folder has no entries.
func isEmptyFolder(folder string) (bool, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return false, err
	}
	return len(entries) == 0, nil
}

package helpers

import (
	"os"
	"path/filepath"
	"strings"
)

// Fork: the checks of the folder that n r creates a repository in. They run Git, so they are called from
// a worker (see fork_create_repo.go).

// folderVerdict is what is found at the folder that a repository is to be created in.
type folderVerdict int

const (
	// folderNew: a missing folder, or a folder that is not in any repository. A repository is created there.
	folderNew folderVerdict = iota
	// folderIsFile: the folder, or the folder that would have to be created, is a file.
	folderIsFile
	// folderIsRepo: the folder is the top folder of a working tree, which is offered to be opened.
	folderIsRepo
	// folderInBare: the folder is in a bare repository.
	folderInBare
	// folderInGitDir: the folder is inside a .git folder.
	folderInGitDir
	// folderInRepo: the folder is inside a working tree, whose top folder is top.
	folderInRepo
)

// folderCheck is the result of checkCreateFolder. path is the folder that was checked, or the file that
// stands in its way for folderIsFile.
type folderCheck struct {
	verdict       folderVerdict
	path          string
	top           string
	defaultBranch string
}

// checkCreateFolder finds out what is at path, in the order the checks are asked about: a file; a
// working tree's top folder; a bare repository or a .git folder; a working tree around it. Folders that
// do not exist yet are judged by their nearest existing folder, where Git is asked.
func (self *ReposHelper) checkCreateFolder(path string) folderCheck {
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		return folderCheck{verdict: folderIsFile, path: path}
	}
	nearest := nearestExistingFolder(path)
	if info, err := os.Stat(nearest); err == nil && !info.IsDir() {
		return folderCheck{verdict: folderIsFile, path: nearest}
	}

	defaultBranch := self.defaultBranchOf(nearest)
	if nearest == path {
		if top, ok := self.askGit(path, "rev-parse", "--show-toplevel"); ok && sameFolder(top, path) {
			return folderCheck{verdict: folderIsRepo, path: path, defaultBranch: defaultBranch}
		}
	}
	if flags, ok := self.askGit(nearest, "rev-parse", "--is-bare-repository", "--is-inside-git-dir"); ok {
		lines := strings.Split(flags, "\n")
		if len(lines) == 2 && lines[0] == "true" {
			return folderCheck{verdict: folderInBare, path: path}
		}
		if len(lines) == 2 && lines[1] == "true" {
			return folderCheck{verdict: folderInGitDir, path: path}
		}
	}
	if top, ok := self.askGit(nearest, "rev-parse", "--show-toplevel"); ok {
		return folderCheck{verdict: folderInRepo, path: path, top: top, defaultBranch: defaultBranch}
	}
	return folderCheck{verdict: folderNew, path: path, defaultBranch: defaultBranch}
}

// nearestExistingFolder is path itself when it exists, or else the closest of its parents that does.
func nearestExistingFolder(path string) string {
	folder := path
	for {
		if _, err := os.Stat(folder); err == nil {
			return folder
		}
		parent := filepath.Dir(folder)
		if parent == folder {
			return folder
		}
		folder = parent
	}
}

// sameFolder reports whether a and b are the same folder, following symbolic links.
func sameFolder(a string, b string) bool {
	if real, err := filepath.EvalSymlinks(a); err == nil {
		a = real
	}
	if real, err := filepath.EvalSymlinks(b); err == nil {
		b = real
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

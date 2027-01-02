package git_commands

import (
	"fmt"
	"path"
	"strings"
)

// SubmoduleInTheWay is the refusal to move a submodule to a commit that has a
// file or a directory where the submodule is checked out: Git would overwrite
// the submodule's directory, and it cannot restore the untracked and ignored
// files in it. The GUI words it, with the start that says what was refused.
type SubmoduleInTheWay struct {
	// Path is the submodule whose directory is in the way, from the top-level
	// repository.
	Path string
	// Hash and Subject are the commit that has the file or directory, read in the
	// repository or submodule that it belongs to.
	Hash    string
	Subject string
	// IsFile says that the entry at At is a file, and otherwise a directory.
	IsFile bool
	// At is the path of the file or directory, from the top-level repository. For
	// a file it can be a parent of Path.
	At string
}

func (self *SubmoduleInTheWay) Error() string {
	kind := "directory"
	if self.IsFile {
		kind = "file"
	}
	return fmt.Sprintf("commit %s has a %s at %s, where submodule %s is checked out", self.Hash, kind, self.At, self.Path)
}

// submoduleInTheWay returns the refusal when commit, in the repository at dir,
// has a file or a directory where the submodule at relativePath is checked out,
// or a file where one of its parent directories is. It returns nil otherwise.
// Without recursion, Git removes the folder for a file and writes into it for a
// directory.
func (self *SubmoduleCommands) submoduleInTheWay(dir, commit, relativePath string) (*SubmoduleInTheWay, error) {
	for p, isParent := relativePath, false; p != "."; p, isParent = path.Dir(p), true {
		entries, err := self.submoduleTreeEntries(dir, commit, []string{p})
		if err != nil {
			return nil, err
		}
		kind := entries[p].kind
		if kind == "blob" || (kind == "tree" && !isParent) {
			hash, subject, err := self.submoduleCommitSubject(dir, commit)
			if err != nil {
				return nil, err
			}
			return &SubmoduleInTheWay{
				Path:    path.Join(dir, relativePath),
				Hash:    hash,
				Subject: subject,
				IsFile:  kind == "blob",
				At:      path.Join(dir, p),
			}, nil
		}
	}
	return nil, nil
}

// submoduleCommitSubject returns the full hash and the subject of commit, which
// may be a name such as HEAD, in the repository at dir.
func (self *SubmoduleCommands) submoduleCommitSubject(dir, commit string) (string, string, error) {
	output, err := self.submoduleOutput(dir, NewGitCmd("log").
		Arg("--format=%H%x00%s", "--max-count=1", commit, "--").
		Config("log.showSignature=false"))
	if err != nil {
		return "", "", err
	}
	hash, subject, _ := strings.Cut(strings.TrimSuffix(output, "\n"), "\x00")
	return hash, subject, nil
}

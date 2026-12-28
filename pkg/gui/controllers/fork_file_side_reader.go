package controllers

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/dirdiff"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: reads the sides of the built-in view's file diffs (see types.FileReader). A file that
// git stores is read through git, in working-tree form; the working tree's file is read from
// disk. Both run on the render's goroutine, as the view asks for them. A file named by its
// absolute path needs neither git nor a repository.
type fileSideReader struct {
	git          *commands.GitCommand
	worktreePath string
}

func newFileSideReader(c *ControllerCommon) *fileSideReader {
	git := c.Git()
	if git == nil {
		return &fileSideReader{}
	}
	return &fileSideReader{git: git, worktreePath: git.RepoPaths.WorktreePath()}
}

// Stat says what the side holds. A side that git stores has no file when git has no entry at its
// path, and a commit that the repository doesn't have is an error.
func (self *fileSideReader) Stat(side types.FileRevision) (types.FileStat, error) {
	switch side.Source {
	case types.FileAbsent:
		return types.FileStat{}, nil
	case types.FileInWorkingTree:
		return statFile(os.Lstat(filepath.Join(self.worktreePath, side.Path)))
	case types.FileOnDisk:
		if side.Root != "" {
			return statDirEntry(side)
		}
		return statFile(os.Stat(side.Path))
	case types.FileUntitled:
		return types.FileStat{Exists: true, Mode: "100644"}, nil
	case types.FileInIndex:
		entry, err := self.git.WorkingTree.IndexEntry(side.Path)
		return statOfEntry(entry), err
	case types.FileInHead:
		return self.statCommitFile("HEAD", side.Path)
	default:
		return self.statCommitFile(side.Rev, side.Path)
	}
}

func (self *fileSideReader) statCommitFile(rev string, path string) (types.FileStat, error) {
	entries, err := self.git.Loaders.CommitFileLoader.GetTreeEntries(rev, path)
	if err != nil {
		return types.FileStat{}, err
	}
	// git may list other paths that start with the one asked for; only the path itself is the file.
	for _, entry := range entries {
		if entry.Path == path {
			return statOfEntry(entry), nil
		}
	}
	return types.FileStat{}, nil
}

// statDirEntry describes an entry of a compared directory, following no link. Anything that the
// built-in view must not read or write as a file has a mode that is not a regular file's: also a
// path with control characters, which would break the rows that state it.
func statDirEntry(side types.FileRevision) (types.FileStat, error) {
	kind, info, err := lstatDirEntry(side)
	if err != nil {
		return types.FileStat{}, err
	}
	other := types.FileStat{Exists: true, Mode: "other"}
	switch {
	case strings.ContainsFunc(side.Path, unicode.IsControl):
		return other, nil
	case kind == dirdiff.Missing:
		return types.FileStat{}, nil
	case info == nil:
		return other, nil
	}
	return statFile(info, nil)
}

// lstatDirEntry is dirdiff.Lstat of the side's path.
func lstatDirEntry(side types.FileRevision) (dirdiff.Kind, fs.FileInfo, error) {
	rel, err := filepath.Rel(side.Root, side.Path)
	if err != nil {
		return dirdiff.Missing, nil, err
	}
	return dirdiff.Lstat(side.Root, filepath.ToSlash(rel))
}

// statOfEntry describes a git entry, or nothing for the zero entry of a path git has no entry at.
func statOfEntry(entry git_commands.TreeEntry) types.FileStat {
	if entry.Path == "" {
		return types.FileStat{}
	}
	return types.FileStat{Exists: true, Mode: entry.Mode, Size: entry.Size, Object: entry.Object}
}

// statFile describes a file on disk. The working tree's symlink is not followed, since git
// records the link, and a folder or anything else that is not a file has a mode that is not a
// regular file's.
func statFile(info fs.FileInfo, err error) (types.FileStat, error) {
	if errors.Is(err, fs.ErrNotExist) {
		return types.FileStat{}, nil
	}
	if err != nil {
		return types.FileStat{}, err
	}

	stat := types.FileStat{Exists: true, Size: info.Size()}
	switch {
	case info.Mode()&fs.ModeSymlink != 0:
		stat.Mode = "120000"
	case info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0:
		stat.Mode = "100755"
	case info.Mode().IsRegular():
		stat.Mode = "100644"
	case info.IsDir():
		stat.Mode = "040000"
	default:
		stat.Mode = "other"
	}
	return stat, nil
}

// Read returns the content of a side, which the stat found to be a file. A file on disk
// is read as it is on disk; a stored one is read with git's filters for its path, which is the
// working-tree form that compares with the file on disk.
func (self *fileSideReader) Read(side types.FileRevision, stat types.FileStat) (string, error) {
	switch side.Source {
	case types.FileUntitled:
		return "", nil
	case types.FileOnDisk:
		content, err := os.ReadFile(side.Path)
		return string(content), err
	case types.FileInWorkingTree:
		content, err := os.ReadFile(filepath.Join(self.worktreePath, side.Path))
		return string(content), err
	default:
		return self.git.WorkingTree.FilteredBlob(stat.Object, side.Path)
	}
}

// HasFilter reports whether git applies a filter to any of the paths.
func (self *fileSideReader) HasFilter(paths []string) (bool, error) {
	return self.git.WorkingTree.HasFilter(paths)
}

package filetree

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
)

// Fork: the All files list shows every file of the working tree: tracked, changed, untracked and
// ignored (see controllers/fork_all_files_controller.go). This file builds its entries from what Git
// and the disk report; it has no view state, so that it can be tested with real repositories.

const (
	// IgnoredStatus is Git's status of an ignored file or folder.
	IgnoredStatus = "!!"
	// UnchangedStatus is the status of a tracked file without changes, which Git shows as blanks.
	UnchangedStatus = "  "
)

// IgnoredEntry is an entry of an ignored folder, or an ignored entry that Git reports at the top level.
type IgnoredEntry struct {
	// Path is relative to the repository root, with "/" as the separator and no trailing slash.
	Path  string
	IsDir bool
	// Expandable says whether the folder can be read: it is not a git repository of its own, and
	// it is not named .git. A folder that can't be read is one row, as a submodule is.
	Expandable bool
}

// AllFilesListing is what the All files list is built from.
type AllFilesListing struct {
	// Tracked are the paths of the index, as git ls-files reports them. Submodules are among them.
	Tracked []string
	// Ignored are the top-level ignored entries that git ls-files -o -i --directory reports.
	Ignored []IgnoredEntry
	// Changed are the status entries of changed and untracked files, as the Files list has them.
	Changed []*models.File
	// Opened holds, by the path of an ignored folder that is open, the entries read from it.
	// An open folder with no entries is shown as a closed row.
	Opened map[string][]IgnoredEntry
}

// BuildAllFiles returns the entries of the All files list, in no particular order; the tree sorts
// them. A tracked file takes the status of its Changed entry, if it has one, so that the list agrees
// with Files. Every path appears once.
func BuildAllFiles(listing AllFilesListing) []*models.File {
	changed := make(map[string]*models.File, len(listing.Changed))
	for _, file := range listing.Changed {
		if _, ok := changed[file.Path]; !ok {
			changed[file.Path] = file
		}
	}

	seen := make(map[string]bool, len(listing.Tracked)+len(listing.Changed))
	files := make([]*models.File, 0, len(listing.Tracked)+len(listing.Changed))
	add := func(file *models.File) {
		if !seen[file.Path] {
			seen[file.Path] = true
			files = append(files, file)
		}
	}

	for _, path := range listing.Tracked {
		if file, ok := changed[path]; ok {
			add(file)
			continue
		}
		file := &models.File{Path: path}
		models.SetStatusFields(file, UnchangedStatus)
		add(file)
	}
	for _, file := range listing.Changed {
		add(file)
	}

	var addIgnored func(entries []IgnoredEntry)
	addIgnored = func(entries []IgnoredEntry) {
		for _, entry := range entries {
			if children, open := listing.Opened[entry.Path]; open && entry.IsDir && entry.Expandable && len(children) > 0 {
				addIgnored(children)
				continue
			}
			file := &models.File{Path: entry.Path, ShortStatus: IgnoredStatus}
			if entry.IsDir {
				file.DirectoryKind = models.PlainDirectory
				if !entry.Expandable {
					file.DirectoryKind = models.NestedRepository
				}
			}
			add(file)
		}
	}
	addIgnored(listing.Ignored)

	return files
}

// NewIgnoredEntry describes an ignored entry at the slash-separated path in the worktree.
func NewIgnoredEntry(worktreePath string, path string, isDir bool) IgnoredEntry {
	return IgnoredEntry{
		Path:       path,
		IsDir:      isDir,
		Expandable: isDir && !isRepositoryRoot(worktreePath, path),
	}
}

// ReadIgnoredFolder reads one level of an ignored folder from the disk. Its entries are all ignored,
// since Git reports a folder as a whole only when nothing in it is tracked. Links are not followed,
// and the .git entry is never read.
func ReadIgnoredFolder(worktreePath string, folder string) ([]IgnoredEntry, error) {
	dirEntries, err := os.ReadDir(filepath.Join(worktreePath, filepath.FromSlash(folder)))
	if err != nil {
		return nil, err
	}

	entries := make([]IgnoredEntry, 0, len(dirEntries))
	for _, dirEntry := range dirEntries {
		name := dirEntry.Name()
		if name == ".git" {
			continue
		}
		entries = append(entries, NewIgnoredEntry(worktreePath, folder+"/"+name, dirEntry.IsDir()))
	}
	return entries, nil
}

// isRepositoryRoot reports whether the folder at the slash-separated path has a .git entry of its own:
// a nested repository, a submodule or a linked worktree.
func isRepositoryRoot(worktreePath string, path string) bool {
	_, err := os.Lstat(filepath.Join(worktreePath, filepath.FromSlash(path), ".git"))
	return err == nil
}

// TrimIgnoredDirSlash turns an entry that git ls-files reports, where a folder ends in "/", into
// its path and whether it is a folder.
func TrimIgnoredDirSlash(path string) (string, bool) {
	trimmed := strings.TrimSuffix(path, "/")
	return trimmed, trimmed != path
}

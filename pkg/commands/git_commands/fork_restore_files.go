package git_commands

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FileRestore is a proposed restore, checked again before it is applied.
type FileRestore struct {
	Description                     string
	commands                        *WorkingTreeCommands
	source, sourcePath, destination string
	entry                           TreeEntry
	index                           TreeEntry
	content, working                SideContent
	mode                            os.FileMode
}

func (self *WorkingTreeCommands) restoreEntry(source, path string) (TreeEntry, error) {
	if source == ComparisonIndex {
		return self.IndexEntry(path)
	}
	if !IsFullObjectID(source) {
		return TreeEntry{}, fmt.Errorf("expected a full commit hash")
	}
	args := NewGitCmd("--literal-pathspecs").Arg("ls-tree", "-z", "-l", "--full-tree", source, "--", path).Dir(self.repoPaths.worktreePath).ToArgv()
	output, err := self.cmd.New(args).DontLog().RunWithOutput()
	if err != nil {
		return TreeEntry{}, err
	}
	entries, err := treeEntriesFromLongListing(output)
	if err != nil {
		return TreeEntry{}, err
	}
	for _, e := range entries {
		if e.Path == path {
			return e, nil
		}
	}
	return TreeEntry{}, nil
}

func restorePath(path string) error {
	if !filepath.IsLocal(path) || filepath.ToSlash(filepath.Clean(path)) != path || path == "." {
		return fmt.Errorf("invalid restore path %q", path)
	}
	for _, part := range strings.Split(filepath.ToSlash(path), "/") {
		if strings.EqualFold(part, ".git") {
			return fmt.Errorf("invalid restore path %q", path)
		}
	}
	return nil
}

func restoreWorking(root *os.Root, path string) (SideContent, os.FileMode, error) {
	parts := strings.Split(filepath.ToSlash(path), "/")
	for i := 1; i < len(parts); i++ {
		info, err := root.Lstat(strings.Join(parts[:i], "/"))
		if os.IsNotExist(err) {
			return SideContent{}, 0, nil
		}
		if err != nil {
			return SideContent{}, 0, err
		}
		if !info.IsDir() {
			return SideContent{}, 0, fmt.Errorf("unsafe parent of %s", path)
		}
	}
	info, err := root.Lstat(path)
	if os.IsNotExist(err) {
		return SideContent{}, 0, nil
	}
	if err != nil {
		return SideContent{}, 0, err
	}
	if !info.Mode().IsRegular() {
		return SideContent{}, 0, fmt.Errorf("%s is not a regular file", path)
	}
	data, err := root.ReadFile(path)
	return SideContent{Exists: true, Text: string(data)}, info.Mode().Perm(), err
}

func (self *WorkingTreeCommands) PrepareFileRestore(source, sourcePath, destination string) (*FileRestore, error) {
	if err := restorePath(sourcePath); err != nil {
		return nil, err
	}
	if err := restorePath(destination); err != nil {
		return nil, err
	}
	entry, err := self.restoreEntry(source, sourcePath)
	if err != nil {
		return nil, err
	}
	if entry.Path != "" && entry.Mode != "100644" && entry.Mode != "100755" {
		return nil, fmt.Errorf("%s is not a regular file", sourcePath)
	}
	idx, err := self.IndexEntry(destination)
	if err != nil {
		return nil, err
	}
	if idx.Path != "" && idx.Mode != "100644" && idx.Mode != "100755" {
		return nil, fmt.Errorf("%s is not a regular file in the index", destination)
	}
	root, err := os.OpenRoot(self.repoPaths.worktreePath)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	working, mode, err := restoreWorking(root, destination)
	if err != nil {
		return nil, err
	}
	if working.Exists && idx.Path == "" {
		return nil, fmt.Errorf("refusing to overwrite untracked file %q", destination)
	}
	content := SideContent{}
	if entry.Path != "" {
		text, err := self.FilteredBlob(entry.Object, destination)
		if err != nil {
			return nil, err
		}
		content = SideContent{Exists: true, Text: text}
	}
	action := "Replace"
	switch {
	case !content.Exists && !working.Exists:
		action = "Already absent"
	case !content.Exists:
		action = "Delete"
	case !working.Exists:
		action = "Create"
	}
	description := fmt.Sprintf("%s %q in Working", action, destination)
	if destination != sourcePath {
		description += fmt.Sprintf(" from %q", sourcePath)
	}
	return &FileRestore{Description: description, commands: self, source: source, sourcePath: sourcePath, destination: destination, entry: entry, index: idx, content: content, working: working, mode: mode}, nil
}

func (r *FileRestore) Apply() error {
	entry, err := r.commands.restoreEntry(r.source, r.sourcePath)
	if err != nil {
		return err
	}
	if !sameIndexEntry(entry, r.entry) {
		return ErrSideChanged
	}
	idx, err := r.commands.IndexEntry(r.destination)
	if err != nil {
		return err
	}
	if !sameIndexEntry(idx, r.index) {
		return ErrSideChanged
	}
	root, err := os.OpenRoot(r.commands.repoPaths.worktreePath)
	if err != nil {
		return err
	}
	defer root.Close()
	working, mode, err := restoreWorking(root, r.destination)
	if err != nil {
		return err
	}
	if working != r.working || mode != r.mode {
		return ErrSideChanged
	}
	if !r.content.Exists {
		if !working.Exists {
			return nil
		}
		return root.Remove(r.destination)
	}
	if err := root.MkdirAll(filepath.Dir(r.destination), 0o755); err != nil {
		return err
	}
	perm, err := filePermOfGitMode(r.entry.Mode)
	if err != nil {
		return err
	}
	// Keep private files private and only grant execute where read is allowed.
	if working.Exists {
		perm = mode & 0o666
		if r.entry.Mode == "100755" {
			perm |= (mode & 0o444) >> 2
		}
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	tmp := filepath.Join(filepath.Dir(r.destination), ".lazygit-restore-"+hex.EncodeToString(random[:]))
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	defer func() { _ = root.Remove(tmp) }()
	if working.Exists {
		if err := f.Chmod(perm); err != nil {
			_ = f.Close()
			return err
		}
	}
	if err := writeAndClose(f, r.content.Text); err != nil {
		return err
	}
	return root.Rename(tmp, r.destination)
}

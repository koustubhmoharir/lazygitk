package git_commands

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/fileowner"
)

// RestoreAction is what a restore does to the file at its destination.
type RestoreAction int

const (
	// RestoreReplace overwrites the file.
	RestoreReplace RestoreAction = iota
	// RestoreDelete removes the file, which the source doesn't have.
	RestoreDelete
	// RestoreCreate writes the file, where there is none.
	RestoreCreate
	// RestoreAbsent is for a file that neither the source nor the working tree has.
	RestoreAbsent
)

// FileRestore is a proposed restore, checked again before it is applied.
type FileRestore struct {
	Action RestoreAction
	// SourcePath is the path in the source. It differs from Destination for a renamed file.
	SourcePath  string
	Destination string
	// UnstagedLost is set when the file is replaced or deleted and its working version has changes
	// that are not in the index, so that the restore loses them.
	UnstagedLost bool

	commands         *WorkingTreeCommands
	source           string
	entry            TreeEntry
	index            TreeEntry
	content, working SideContent
	mode             os.FileMode
}

func (self *WorkingTreeCommands) restoreEntry(source, path string) (TreeEntry, error) {
	if source == ComparisonIndex {
		return self.IndexEntry(path)
	}
	if !IsFullObjectID(source) {
		return TreeEntry{}, fmt.Errorf("expected a full commit hash")
	}
	args := NewGitCmd("--literal-pathspecs").Arg("ls-tree", "-z", "-l", "--full-tree", source, "--", path).Dir(self.repoPaths.worktreePath).ToArgv()
	output, err := self.cmd.New(args).DontLog().RunForStdout()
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
		return SideContent{}, 0, fmt.Errorf("%s is not a regular file, so it can't be restored.", path)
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
		return nil, fmt.Errorf("%s is not a regular file, so it can't be restored.", sourcePath)
	}
	idx, err := self.IndexEntry(destination)
	if err != nil {
		return nil, err
	}
	if idx.Path != "" && idx.Mode != "100644" && idx.Mode != "100755" {
		return nil, fmt.Errorf("%s is not a regular file in the index, so it can't be restored.", destination)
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
		return nil, fmt.Errorf("%s is untracked, so it can't be replaced.", destination)
	}
	content := SideContent{}
	if entry.Path != "" {
		text, err := self.FilteredBlob(entry.Object, destination)
		if err != nil {
			return nil, err
		}
		content = SideContent{Exists: true, Text: text}
	}
	action := RestoreReplace
	switch {
	case !content.Exists && !working.Exists:
		action = RestoreAbsent
	case !content.Exists:
		action = RestoreDelete
	case !working.Exists:
		action = RestoreCreate
	}
	// Only a replaced or deleted file can lose unstaged changes, and not when it stays the same.
	unstagedLost := false
	sameAsSource := working.Text == content.Text && (mode&0o100 != 0) == (entry.Mode == "100755")
	if action == RestoreDelete || action == RestoreReplace && !sameAsSource {
		unstagedLost, err = self.hasUnstagedChanges(destination)
		if err != nil {
			return nil, err
		}
	}
	return &FileRestore{Action: action, SourcePath: sourcePath, Destination: destination, UnstagedLost: unstagedLost, commands: self, source: source, entry: entry, index: idx, content: content, working: working, mode: mode}, nil
}

// hasUnstagedChanges reports whether git sees a difference between the index and the working file, which
// takes its filters, line endings and core.fileMode into account.
func (self *WorkingTreeCommands) hasUnstagedChanges(path string) (bool, error) {
	out, err := self.cmd.New(NewGitCmd("diff").
		Arg("--name-only", "--no-ext-diff", "--", ":(top,literal)"+path).
		ToArgv()).DontLog().RunWithOutput()
	return out != "", err
}

func (r *FileRestore) Apply() error {
	entry, err := r.commands.restoreEntry(r.source, r.SourcePath)
	if err != nil {
		return err
	}
	if !sameIndexEntry(entry, r.entry) {
		return ErrSideChanged
	}
	idx, err := r.commands.IndexEntry(r.Destination)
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
	working, mode, err := restoreWorking(root, r.Destination)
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
		return root.Remove(r.Destination)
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
		// As in Git, a file that doesn't change isn't written, so it keeps its set-id bits.
		if working == r.content && mode == perm {
			return nil
		}
	}
	return r.write(root, perm)
}

// unchanged checks that the destination is still as it was compared and, unless compared is nil,
// that it is still that file.
func (r *FileRestore) unchanged(root *os.Root, compared fs.FileInfo) error {
	working, mode, err := restoreWorking(root, r.Destination)
	if err != nil {
		return err
	}
	if working != r.working || mode != r.mode {
		return ErrSideChanged
	}
	if compared != nil {
		info, err := root.Lstat(r.Destination)
		if err != nil {
			return err
		}
		if !os.SameFile(compared, info) {
			return ErrSideChanged
		}
	}
	return nil
}

// openCompared opens the destination for writing without changing it, and only if it is still the
// file that was compared. A link that has taken its place leads to another file.
func (r *FileRestore) openCompared(root *os.Root, compared fs.FileInfo) (*os.File, error) {
	file, err := root.OpenFile(r.Destination, os.O_WRONLY|fileowner.NoFollow, 0)
	if err != nil {
		return nil, err
	}
	opened, err := file.Stat()
	if err == nil && !os.SameFile(compared, opened) {
		err = ErrSideChanged
	}
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}

// write writes the content to the destination with the mode. It is written beside the file and
// renamed over it, so that a restore that fails leaves the file whole. An existing file keeps its
// group and, as root, its owner; where that can't be done, or a file can't be made or renamed
// there, it is written in place. These are the rules of a copy between compared directories (see
// dirdiff's copyFile).
func (r *FileRestore) write(root *os.Root, perm fs.FileMode) (result error) {
	// The file that is overwritten, or nil for a new one.
	var old fs.FileInfo
	if r.working.Exists {
		var err error
		if old, err = root.Lstat(r.Destination); err != nil {
			return err
		}
		// Renaming needs only the folder to be writable, so the file's own permission is asked for.
		if fileowner.MustBeWritable(old) {
			file, err := r.openCompared(root, old)
			if err != nil {
				return err
			}
			if err := file.Close(); err != nil {
				return err
			}
		}
	}

	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	tmp := filepath.Join(filepath.Dir(r.Destination), ".lazygit-restore-"+hex.EncodeToString(random[:]))

	created, err := makeRestoreParents(root, r.Destination)
	defer func() {
		if result == nil {
			return
		}
		for _, dir := range slices.Backward(created) {
			_ = root.Remove(dir)
		}
	}()
	if err != nil {
		return err
	}

	replace := func() error {
		createPerm := perm
		if old != nil {
			// Only its owner can open it until it has the group that its mode is meant for.
			createPerm = 0o600
		}
		file, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, createPerm)
		if err != nil {
			return fileowner.DeniedReplacement(err)
		}
		if old == nil {
			// The umask has taken its share of the mode, as when Git creates a file.
			fileowner.GiveNewIn(root, tmp)
		} else {
			if err := fileowner.Keep(file, old); err != nil {
				return errors.Join(fileowner.Unreplaceable{Err: err}, file.Close())
			}
			if err := fileowner.Chmod(file, perm); err != nil {
				return errors.Join(err, file.Close())
			}
		}
		_, err = file.WriteString(r.content.Text)
		if err == nil && old != nil {
			err = file.Sync()
		}
		if err = errors.Join(err, file.Close()); err != nil {
			return err
		}
		// The destination may have changed while the copy was written.
		if err := r.unchanged(root, old); err != nil {
			return err
		}
		return fileowner.DeniedReplacement(root.Rename(tmp, r.Destination))
	}

	err = replace()
	// Gone already after a rename.
	_ = root.Remove(tmp)
	var denied fileowner.Unreplaceable
	if old != nil && errors.As(err, &denied) {
		return r.writeInPlace(root, old, perm)
	}
	return err
}

// writeInPlace writes the content into the destination itself, which keeps its owner and group.
// The set-id bits go, as they do when the file is replaced. The mode is set first, so that nothing
// is written where it can't be: only a file's owner, or root, can change it.
func (r *FileRestore) writeInPlace(root *os.Root, compared fs.FileInfo, perm fs.FileMode) error {
	if err := r.unchanged(root, compared); err != nil {
		return err
	}
	file, err := r.openCompared(root, compared)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err != nil {
		return errors.Join(err, file.Close())
	}
	// A write by another user clears the set-id bits by itself.
	setID := info.Mode()&(fs.ModeSetuid|fs.ModeSetgid) != 0
	if info.Mode().Perm() != perm || setID && (fileowner.Owns(info) || os.Geteuid() == 0) {
		if err := fileowner.Chmod(file, perm); err != nil {
			return errors.Join(err, file.Close())
		}
	}
	return fileowner.Overwrite(file, strings.NewReader(r.content.Text), nil)
}

// makeRestoreParents creates the missing folders above the path, and returns those that it made.
func makeRestoreParents(root *os.Root, path string) ([]string, error) {
	parts := strings.Split(filepath.ToSlash(path), "/")
	var created []string
	for n := 1; n < len(parts); n++ {
		dir := strings.Join(parts[:n], "/")
		err := root.Mkdir(dir, 0o777)
		switch {
		case err == nil:
			fileowner.GiveNewIn(root, dir)
			created = append(created, dir)
		case !errors.Is(err, fs.ErrExist):
			return created, err
		}
	}
	return created, nil
}

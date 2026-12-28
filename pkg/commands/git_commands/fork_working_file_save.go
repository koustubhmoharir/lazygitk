package git_commands

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/fileowner"
)

// Fork: saving one side of the built-in view's editor, to the index or to the working file.
// Each side is written only when it is still the state it was loaded in, so that a save never
// silently replaces a change that was made elsewhere. The user can choose to overwrite, which
// skips that check. Saving to the index never touches the working file, and the other way round.

// ErrSideChanged is returned when a side has changed since it was loaded, so that saving would
// overwrite that change. Nothing is written; the caller shows the state returned with it.
var ErrSideChanged = errors.New("the file changed since it was loaded; review it again before saving")

// SideContent is one side of a file: its text in working-tree form, which is the text the file
// has on disk. A side that does not exist has no text.
type SideContent struct {
	Exists bool
	Text   string
}

// SaveIndexSide writes content to the index's entry for path. loaded is the entry as it was when
// the content was loaded, and is zero when there was none. Unless overwrite is set, nothing is
// written when the entry has changed since, and ErrSideChanged is returned with the entry as it is
// now. A new entry takes newMode, such as 100644 or 100755; an existing one keeps its mode. The
// entry that the index holds afterwards is returned.
func (self *WorkingTreeCommands) SaveIndexSide(path string, content SideContent, loaded TreeEntry, newMode string, overwrite bool) (TreeEntry, error) {
	current, err := self.IndexEntry(path)
	if err != nil {
		return TreeEntry{}, err
	}
	if !overwrite && !sameIndexEntry(current, loaded) {
		return current, ErrSideChanged
	}

	if !content.Exists {
		if err := self.removeIndexEntry(path, current); err != nil {
			return current, err
		}
		return TreeEntry{}, nil
	}

	mode := newMode
	if current.Path != "" {
		mode = current.Mode
	}
	object, err := self.hashObject(path, content.Text)
	if err != nil {
		return current, err
	}
	if err := self.updateIndexEntry(path, mode, object); err != nil {
		return current, err
	}
	return self.IndexEntry(path)
}

// sameIndexEntry reports whether two entries hold the same file: both absent, or the same mode
// and object. The size is not compared, since it follows from the object.
func sameIndexEntry(a, b TreeEntry) bool {
	return a.Path == b.Path && a.Mode == b.Mode && a.Object == b.Object
}

// hashObject writes text to the object store as a blob, and returns the blob's object name.
// The --path makes git apply its end-of-line conversion and clean filters for the path, so the
// blob is the one git would store for the file.
func (self *WorkingTreeCommands) hashObject(path string, text string) (string, error) {
	cmdArgs := NewGitCmd("hash-object").
		Arg("-w", "--stdin", "--path="+path).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	output, err := self.cmd.New(cmdArgs).SetStdin(text).RunWithOutput()
	return strings.TrimSpace(output), err
}

// updateIndexEntry points the index's entry for path at the object, with the mode. The comma
// form keeps the path inside one argument, so a path that starts with a dash is not an option.
func (self *WorkingTreeCommands) updateIndexEntry(path string, mode string, object string) error {
	cmdArgs := NewGitCmd("update-index").
		Arg("--add", "--cacheinfo", mode+","+object+","+path).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// removeIndexEntry removes the index's entry for path, if there is one. --force-remove removes it
// even though the working file may still be there, which is what saving "does not exist" to the
// index means.
func (self *WorkingTreeCommands) removeIndexEntry(path string, current TreeEntry) error {
	if current.Path == "" {
		return nil
	}
	cmdArgs := NewGitCmd("update-index").
		Arg("--force-remove", "--", path).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// SaveWorkingFileSide writes content to the file at path in the working tree. It never touches
// the index. loaded is the content as it was when it was loaded, and does not exist when the file
// was absent. Unless overwrite is set, nothing is written when the file has changed since, or is no
// longer a regular file, and ErrSideChanged is returned with the file's content as it is now.
//
// An existing file is written in place, so its permissions, owner and hard links are kept, which
// a rename would not do. A file that has to be created takes newMode, 100644 or 100755, less the
// umask, and the folders above it are created when they are missing. A file that is not regular is
// never written or removed, even when overwriting: a symlink would be followed and a folder removed.
func (self *WorkingTreeCommands) SaveWorkingFileSide(path string, content SideContent, loaded SideContent, newMode string, overwrite bool) (SideContent, error) {
	return saveFileSide(filepath.Join(self.repoPaths.worktreePath, path), path, content, loaded, newMode, overwrite)
}

// SaveDiskFile is SaveWorkingFileSide for a file at an absolute path, which needs no repository.
// A symlink is written through: its target is the file.
func SaveDiskFile(path string, content SideContent, loaded SideContent, newMode string, overwrite bool) (SideContent, error) {
	target, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) {
		target = path
	} else if err != nil {
		return SideContent{}, err
	}
	return saveFileSide(target, path, content, loaded, newMode, overwrite)
}

// SaveDiskFileInPlace is SaveDiskFile for a path that must be a file of its own: a symlink there
// is not written through, but counts as a change.
func SaveDiskFileInPlace(path string, content SideContent, loaded SideContent, newMode string, overwrite bool) (SideContent, error) {
	return saveFileSide(path, path, content, loaded, newMode, overwrite)
}

// saveFileSide saves to fullPath; name is how an error names the file.
func saveFileSide(fullPath string, name string, content SideContent, loaded SideContent, newMode string, overwrite bool) (SideContent, error) {
	current, regular, err := readWorkingFileSide(fullPath)
	if err != nil {
		return SideContent{}, err
	}
	if !regular {
		if overwrite {
			return SideContent{}, fmt.Errorf("%s is not a regular file, so it is not saved", name)
		}
		return current, ErrSideChanged
	}
	if !overwrite && current != loaded {
		return current, ErrSideChanged
	}

	switch {
	case !content.Exists:
		err = removeWorkingFile(fullPath)
	case current.Exists:
		err = writeFileInPlace(fullPath, content.Text)
	default:
		err = createWorkingFile(fullPath, content.Text, newMode)
	}
	if err != nil {
		// A failed write may have left the file partly written, so the state is read again.
		state, _, readErr := readWorkingFileSide(fullPath)
		return state, errors.Join(err, readErr)
	}
	if !content.Exists {
		return SideContent{}, nil
	}
	return content, nil
}

// readWorkingFileSide reads the file at fullPath. regular is false for anything that is not a
// regular file, such as a symlink or a folder, whose content is then empty. A symlink is not
// followed, since git records the link itself.
func readWorkingFileSide(fullPath string) (side SideContent, regular bool, err error) {
	info, err := os.Lstat(fullPath)
	if errors.Is(err, fs.ErrNotExist) {
		return SideContent{}, true, nil
	}
	if err != nil {
		return SideContent{}, false, err
	}
	if !info.Mode().IsRegular() {
		return SideContent{}, false, nil
	}
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return SideContent{}, false, err
	}
	return SideContent{Exists: true, Text: string(content)}, true, nil
}

// removeWorkingFile removes the file at fullPath, and not its folder. A file that is already gone
// is not an error.
func removeWorkingFile(fullPath string) error {
	err := os.Remove(fullPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// writeFileInPlace replaces the content of the existing file at fullPath, keeping its inode.
// The set-id bits, which a write clears, are put back.
func writeFileInPlace(fullPath string, text string) error {
	file, err := os.OpenFile(fullPath, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	// Before the file is truncated, which clears the bits too.
	before, err := file.Stat()
	if err == nil {
		err = file.Truncate(0)
	}
	if err == nil {
		_, err = file.WriteString(text)
	}
	if err == nil {
		err = fileowner.RestoreSetID(file, before)
	}
	return errors.Join(err, file.Close())
}

// createWorkingFile creates the file at fullPath with the git mode, and the folders above it that
// are missing. O_EXCL makes it an error when the file appeared after it was checked.
func createWorkingFile(fullPath string, text string, gitMode string) error {
	perm, err := filePermOfGitMode(gitMode)
	if err != nil {
		return err
	}
	if err := fileowner.MkdirAll(filepath.Dir(fullPath), 0o777); err != nil {
		return err
	}
	file, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	fileowner.GiveNew(fullPath)
	return writeAndClose(file, text)
}

// filePermOfGitMode returns the permissions to create a file with the git mode with. As in Git,
// the umask takes away from them.
func filePermOfGitMode(gitMode string) (fs.FileMode, error) {
	switch gitMode {
	case "100644":
		return 0o666, nil
	case "100755":
		return 0o777, nil
	default:
		return 0, fmt.Errorf("cannot create a file with mode %q", gitMode)
	}
}

// writeAndClose writes text to the file and closes it. Both errors are returned, so that a
// failure to close is not lost when the write fails too.
func writeAndClose(file *os.File, text string) error {
	_, err := file.WriteString(text)
	return errors.Join(err, file.Close())
}

package dirdiff

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/fileowner"
)

// Copying and deleting whole files. This destroys what Git can't bring back, so it is done in two
// steps: Prepare records what each file is, for the user to confirm, and Apply touches a file only
// while it is still that. Nothing is written or deleted through a link below a compared directory.

// Why a file is left alone.
var (
	ErrChanged   = errors.New("changed since the confirmation")
	ErrBlocked   = errors.New("is below a link or a file")
	ErrDirectory = errors.New("is a directory")
	ErrSpecial   = errors.New("is not a file or a link")
)

// Refusal says why the file at Path, an absolute path, is left alone.
type Refusal struct {
	Path   string
	Reason error
}

func (self *Refusal) Error() string { return self.Path + " " + self.Reason.Error() }

func (self *Refusal) Unwrap() error { return self.Reason }

// Change is what is done to one of the compared directories: Side is 0 for the left one and 1 for
// the right one. Its files are deleted, or else replaced by or created from those of the other.
type Change struct {
	Side   int
	Delete bool
}

// fileState is what a confirmation is based on.
type fileState struct {
	kind     Kind
	size     int64
	modified int64
}

// File is one file that a plan changes.
type File struct {
	// Path is relative to both directories and separated by slashes.
	Path string
	// source is the file on the other side, which only a copy reads. target is the file on the
	// changed side.
	source fileState
	target fileState
}

// Plan is what a change would do to the files as they are now.
type Plan struct {
	Roots  [2]string
	Change Change
	Files  []File
	// Overwritten counts the files of a copy that replace one.
	Overwritten int
	// Absent counts the paths with no file on the side that the change takes them from, and Equal
	// those that are the same on both sides. Both are left alone.
	Absent int
	Equal  int
	// Refused are the files that can't be changed safely, and why.
	Refused []error
}

// Report is what applying a plan did. First is why the first of the failed files was not changed.
type Report struct {
	Done   int
	Failed int
	First  error
}

// sourceSide is the side that a copy reads.
func (self Change) sourceSide() int { return 1 - self.Side }

func isFile(kind Kind) bool { return kind == Regular || kind == Symlink }

func stateOf(root string, rel string) (fileState, fs.FileInfo, error) {
	kind, info, err := Lstat(root, rel)
	state := fileState{kind: kind}
	// A directory's size and time say nothing about the file that is expected there.
	if info != nil && kind != Directory {
		state.size, state.modified = info.Size(), info.ModTime().UnixNano()
	}
	return state, info, err
}

func fullPath(root string, rel string) string {
	return filepath.Join(root, filepath.FromSlash(rel))
}

// Prepare looks at the paths, which differed when they were listed, and says what the change would
// do to them now. It changes nothing.
func Prepare(roots [2]string, paths []string, change Change) Plan {
	plan := Plan{Roots: roots, Change: change}
	for _, path := range paths {
		plan.add(path)
	}
	return plan
}

func (self *Plan) add(path string) {
	side := self.Change.Side
	file := File{Path: path}
	refuse := func(side int, reason error) {
		self.Refused = append(self.Refused, &Refusal{Path: fullPath(self.Roots[side], path), Reason: reason})
	}

	target, _, err := stateOf(self.Roots[side], path)
	if err != nil {
		self.Refused = append(self.Refused, err)
		return
	}
	file.target = target

	if self.Change.Delete {
		if !isFile(target.kind) {
			self.Absent++
			return
		}
	} else {
		source, _, err := stateOf(self.Roots[self.Change.sourceSide()], path)
		if err != nil {
			self.Refused = append(self.Refused, err)
			return
		}
		file.source = source
		switch {
		case !isFile(source.kind):
			self.Absent++
			return
		case target.kind == Blocked:
			refuse(side, ErrBlocked)
			return
		case target.kind == Directory:
			refuse(side, ErrDirectory)
			return
		case target.kind == Special:
			refuse(side, ErrSpecial)
			return
		}
	}

	// A file that can't be read counts as different, as it does in the list.
	if status, err := EntryStatus(context.Background(), self.Roots[0], self.Roots[1], path); status == Same && err == nil {
		self.Equal++
		return
	}
	if !self.Change.Delete && isFile(target.kind) {
		self.Overwritten++
	}
	self.Files = append(self.Files, file)
}

// Apply changes the files of the plan, each only if it is still what it was when the plan was
// prepared. A failure on one does not stop the others.
func (self Plan) Apply() Report {
	report := Report{}
	for _, file := range self.Files {
		apply := self.copyFile
		if self.Change.Delete {
			apply = self.deleteFile
		}
		if err := apply(file); err != nil {
			report.Failed++
			if report.First == nil {
				report.First = err
			}
			continue
		}
		report.Done++
	}
	return report
}

// unchanged checks one side of a file against what the plan recorded, and returns what is there.
func (self Plan) unchanged(side int, path string, expected fileState) (fs.FileInfo, error) {
	state, info, err := stateOf(self.Roots[side], path)
	if err != nil {
		return nil, err
	}
	if state != expected {
		return nil, &Refusal{Path: fullPath(self.Roots[side], path), Reason: ErrChanged}
	}
	return info, nil
}

// deleteFile removes the file, and the directories above it that this left empty.
func (self Plan) deleteFile(file File) error {
	root := self.Roots[self.Change.Side]
	if _, err := self.unchanged(self.Change.Side, file.Path, file.target); err != nil {
		return err
	}
	if err := os.Remove(fullPath(root, file.Path)); err != nil {
		return err
	}
	self.removeEmptied(root, file.Path)
	return nil
}

// removeEmptied removes the empty directories above the path, stopping below the compared
// directories: with one inside the other, neither is removed for the other's sake.
func (self Plan) removeEmptied(root string, path string) {
	parts := strings.Split(path, "/")
	for n := len(parts) - 1; n > 0; n-- {
		dir := strings.Join(parts[:n], "/")
		kind, info, err := Lstat(root, dir)
		if err != nil || kind != Directory {
			return
		}
		for _, compared := range self.Roots {
			if other, err := os.Stat(compared); err == nil && os.SameFile(info, other) {
				return
			}
		}
		// A directory that is not empty can't be removed.
		if os.Remove(fullPath(root, dir)) != nil {
			return
		}
	}
}

// unchangedBoth is unchanged for the two sides of a file that is copied.
func (self Plan) unchangedBoth(file File) (source fs.FileInfo, target fs.FileInfo, err error) {
	source, err = self.unchanged(self.Change.sourceSide(), file.Path, file.source)
	if err != nil {
		return nil, nil, err
	}
	target, err = self.unchanged(self.Change.Side, file.Path, file.target)
	return source, target, err
}

// unreplaceable is why a file can't be replaced by another: its owner or group can't be given to
// the new one, or making or renaming that one is denied. The file may still be written in place.
type unreplaceable struct{ error }

func (self unreplaceable) Unwrap() error { return self.error }

// deniedReplacement marks an error of making or renaming the temporary file.
func deniedReplacement(err error) error {
	if errors.Is(err, fs.ErrPermission) {
		return unreplaceable{err}
	}
	return err
}

// copyFile copies a file or a link beside its destination, and renames it into place, so that the
// destination is either as it was or complete. A file that can't be replaced that way without
// losing its owner or group, or at all, is written in place.
func (self Plan) copyFile(file File) (result error) {
	from, to := self.Change.sourceSide(), self.Change.Side
	sourcePath, targetPath := fullPath(self.Roots[from], file.Path), fullPath(self.Roots[to], file.Path)

	sourceInfo, targetInfo, err := self.unchangedBoth(file)
	if err != nil {
		return err
	}

	// The source is opened before anything is made on the destination.
	var content *os.File
	var link string
	if file.source.kind == Symlink {
		if link, err = os.Readlink(sourcePath); err != nil {
			return err
		}
	} else {
		if content, err = os.Open(sourcePath); err != nil {
			return err
		}
		defer content.Close()
		opened, err := content.Stat()
		if err != nil {
			return err
		}
		if !os.SameFile(sourceInfo, opened) {
			return &Refusal{Path: sourcePath, Reason: ErrChanged}
		}
	}

	// Renaming needs only the directory to be writable, so the file's own permission is asked for.
	overwrites := file.target.kind == Regular
	if overwrites && fileowner.MustBeWritable(targetInfo) {
		writable, err := openChecked(targetPath, targetInfo)
		if err != nil {
			return err
		}
		if err := writable.Close(); err != nil {
			return err
		}
	}

	created, err := self.makeParents(file.Path)
	temp := ""
	removeTemp := func() {
		if temp != "" {
			_ = os.Remove(temp)
			temp = ""
		}
	}
	defer func() {
		if result == nil {
			return
		}
		removeTemp()
		for i := len(created) - 1; i >= 0; i-- {
			_ = os.Remove(created[i])
		}
	}()
	if err != nil {
		return err
	}

	replace := func() error {
		dir := filepath.Dir(targetPath)
		var err error
		switch {
		case content == nil:
			if temp, err = tempLink(dir, link); err == nil {
				fileowner.GiveNew(temp)
			}
		case overwrites:
			// An overwritten file keeps its mode, its group and, as far as possible, its owner.
			temp, err = tempCopy(dir, content, fileowner.Mode(targetInfo), targetInfo)
		default:
			// A new one gets the source's permissions.
			temp, err = tempCopy(dir, content, sourceInfo.Mode().Perm(), nil)
		}
		if err != nil {
			return err
		}
		// Either side may have changed while the copy was written.
		if _, _, err := self.unchangedBoth(file); err != nil {
			return err
		}
		return deniedReplacement(os.Rename(temp, targetPath))
	}

	err = replace()
	var denied unreplaceable
	if overwrites && content != nil && errors.As(err, &denied) {
		removeTemp()
		return self.writeInPlace(file, content)
	}
	return err
}

// openChecked opens the file for writing without changing it, and only if it is still the file
// that was checked. A link is not followed.
func openChecked(path string, checked fs.FileInfo) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_WRONLY|fileowner.NoFollow, 0)
	if err != nil {
		return nil, err
	}
	opened, err := file.Stat()
	if err == nil && !os.SameFile(checked, opened) {
		err = &Refusal{Path: path, Reason: ErrChanged}
	}
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}

// writeInPlace writes the source's content into the destination itself, which keeps its owner,
// group and mode. This is not atomic: a failure part way leaves it partly written. It is not
// truncated first, so it is never empty.
func (self Plan) writeInPlace(file File, content io.ReadSeeker) error {
	_, targetInfo, err := self.unchangedBoth(file)
	if err != nil {
		return err
	}
	if _, err := content.Seek(0, io.SeekStart); err != nil {
		return err
	}
	path := fullPath(self.Roots[self.Change.Side], file.Path)
	target, err := openChecked(path, targetInfo)
	if err != nil {
		return err
	}
	written, err := io.Copy(target, content)
	if err == nil {
		err = target.Truncate(written)
	}
	if err == nil {
		err = fileowner.RestoreSetID(target, targetInfo)
	}
	if err == nil {
		err = target.Sync()
	}
	if err = errors.Join(err, target.Close()); err != nil {
		return fmt.Errorf("%s may be partly written: %w", path, err)
	}
	return nil
}

// makeParents creates the missing directories above the path on the changed side, each with the
// permissions of the source's and writable by its owner. It returns those that it made.
func (self Plan) makeParents(path string) ([]string, error) {
	parts := strings.Split(path, "/")
	var created []string
	for n := 1; n < len(parts); n++ {
		dir := strings.Join(parts[:n], "/")
		sourceInfo, err := os.Stat(fullPath(self.Roots[self.Change.sourceSide()], dir))
		if err != nil {
			return created, err
		}
		target := fullPath(self.Roots[self.Change.Side], dir)
		err = os.Mkdir(target, sourceInfo.Mode().Perm()|0o700)
		switch {
		case err == nil:
			fileowner.GiveNew(target)
			created = append(created, target)
		case !errors.Is(err, fs.ErrExist):
			return created, err
		default:
			info, err := os.Lstat(target)
			if err != nil {
				return created, err
			}
			if !info.IsDir() {
				return created, &Refusal{Path: target, Reason: ErrChanged}
			}
		}
	}
	return created, nil
}

const tempPrefix = ".lazygit-copy-"

// tempCopy writes content to a new file in dir with the mode. old is the file that the new one
// is to replace, whose group and owner it takes before it gets the content, and then the content
// is on disk before it replaces anything. It is nil for a new file. On an error, the returned
// name is that of the file that was made.
func tempCopy(dir string, content io.Reader, mode fs.FileMode, old fs.FileInfo) (string, error) {
	// Only its owner can open it until it has the group that its mode is meant for.
	file, err := os.CreateTemp(dir, tempPrefix+"*")
	if err != nil {
		return "", deniedReplacement(err)
	}
	if old == nil {
		fileowner.GiveNew(file.Name())
	} else if err := fileowner.Keep(file, old); err != nil {
		return file.Name(), errors.Join(unreplaceable{err}, file.Close())
	}
	err = fileowner.Chmod(file, mode)
	if err == nil {
		_, err = io.Copy(file, content)
	}
	// Again, since writing to a file clears its set-id bits.
	if err == nil {
		err = fileowner.Chmod(file, mode)
	}
	if err == nil && old != nil {
		err = file.Sync()
	}
	return file.Name(), errors.Join(err, file.Close())
}

// tempLink makes a new link to target in dir.
func tempLink(dir string, target string) (string, error) {
	for {
		name := filepath.Join(dir, tempPrefix+strconv.FormatUint(rand.Uint64(), 36))
		err := os.Symlink(target, name)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		return name, nil
	}
}

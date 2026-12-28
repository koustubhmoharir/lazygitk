package dirdiff

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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

// copyFile copies a file or a link beside its destination, and renames it into place, so that the
// destination is either as it was or complete.
func (self Plan) copyFile(file File) (result error) {
	from, to := self.Change.sourceSide(), self.Change.Side
	sourcePath, targetPath := fullPath(self.Roots[from], file.Path), fullPath(self.Roots[to], file.Path)

	check := func() (fs.FileInfo, fs.FileInfo, error) {
		source, err := self.unchanged(from, file.Path, file.source)
		if err != nil {
			return nil, nil, err
		}
		target, err := self.unchanged(to, file.Path, file.target)
		return source, target, err
	}
	sourceInfo, targetInfo, err := check()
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

	created, err := self.makeParents(file.Path)
	temp := ""
	defer func() {
		if result == nil {
			return
		}
		if temp != "" {
			_ = os.Remove(temp)
		}
		for i := len(created) - 1; i >= 0; i-- {
			_ = os.Remove(created[i])
		}
	}()
	if err != nil {
		return err
	}

	dir := filepath.Dir(targetPath)
	if content == nil {
		temp, err = tempLink(dir, link)
	} else {
		// An overwritten file keeps its mode, and a new one gets the source's permissions.
		mode := sourceInfo.Mode().Perm()
		overwrites := file.target.kind == Regular
		if overwrites {
			mode = targetInfo.Mode() & (fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid | fs.ModeSticky)
		}
		temp, err = tempCopy(dir, content, mode, overwrites)
	}
	if err != nil {
		return err
	}

	// Either side may have changed while the copy was written.
	if _, _, err := check(); err != nil {
		return err
	}
	return os.Rename(temp, targetPath)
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

// tempCopy writes content to a new file in dir with the mode. With sync, the content is on disk
// before it replaces anything. On an error, the returned name is that of the file that was made.
func tempCopy(dir string, content io.Reader, mode fs.FileMode, sync bool) (string, error) {
	file, err := os.CreateTemp(dir, tempPrefix+"*")
	if err != nil {
		return "", err
	}
	_, err = io.Copy(file, content)
	// After the content, since writing to a file clears its set-id bits. By name, which works
	// on every system.
	if err == nil {
		err = os.Chmod(file.Name(), mode)
	}
	if err == nil && sync {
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

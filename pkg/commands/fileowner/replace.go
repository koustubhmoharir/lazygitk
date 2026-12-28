package fileowner

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// A file is replaced by renaming a new one over it. Where that would lose its owner or group, or
// can't be done at all, it is written in place instead.

// Unreplaceable is why a file can't be replaced by another: its owner or group can't be given to
// the new one, or making or renaming that one is denied. The file may still be written in place.
type Unreplaceable struct{ Err error }

func (self Unreplaceable) Error() string { return self.Err.Error() }

func (self Unreplaceable) Unwrap() error { return self.Err }

// DeniedReplacement marks an error of making or renaming the new file.
func DeniedReplacement(err error) error {
	if errors.Is(err, fs.ErrPermission) {
		return Unreplaceable{err}
	}
	return err
}

// Overwrite writes content into the open file, which keeps its owner, group and mode, calls
// finish, unless nil, and closes it. This is not atomic: a failure part way leaves the file partly
// written. It is not truncated first, so it is never empty.
func Overwrite(file *os.File, content io.Reader, finish func(*os.File) error) error {
	written, err := io.Copy(file, content)
	if err == nil {
		err = file.Truncate(written)
	}
	if err == nil && finish != nil {
		err = finish(file)
	}
	if err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("%s may be partly written: %w", file.Name(), err)
	}
	return nil
}

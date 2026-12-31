package utils

import (
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/afero"
)

// Fork: WriteFileAtomically replaces a file through a temporary file beside it, so that a
// reader sees the old contents or the new, never a part of the new. The commit drafts and the
// syntax languages use it.
func WriteFileAtomically(fs afero.Fs, path string, data []byte) error {
	// A unique name, so that no other writer can share or clobber the temporary file.
	tmp, err := afero.TempFile(fs, filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	// Removes the temporary file if the rename below does not happen.
	defer func() { _ = fs.Remove(tmpPath) }()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := fs.Chmod(tmpPath, 0o644); err != nil {
		return err
	}
	return fs.Rename(tmpPath, path)
}

// Fork: MoveAsideCorrupt renames a file that cannot be read, so that its contents are kept, and
// returns the new name. The name says when the file was moved.
func MoveAsideCorrupt(fs afero.Fs, path string) (string, error) {
	aside := path + ".corrupt-" + time.Now().Format("20060102-150405.000000000")
	if err := fs.Rename(path, aside); err != nil {
		return "", err
	}
	return aside, nil
}

// Fork: RemoveIfExists removes a file, and is not an error when there is none.
func RemoveIfExists(fs afero.Fs, path string) error {
	if err := fs.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

package utils

import (
	"errors"
	"io/fs"
)

// PathErrorReason returns the reason in a file system error without the
// operation and the path, for a message that already names the path.
func PathErrorReason(err error) string {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err.Error()
	}
	return err.Error()
}

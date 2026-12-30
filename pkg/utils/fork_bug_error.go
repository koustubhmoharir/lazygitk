package utils

import (
	"fmt"
	"path/filepath"
	"runtime"
)

// BugError returns the error for a state that only a programming mistake in
// lazygitk can produce. The message says so, and gives the file and line of the
// caller, so that the report can be traced without a debugger. Use it only for
// those states; a state that a user or Git can cause gets a message that says
// what happened and what to do.
func BugError(format string, args ...any) error {
	file, line := "unknown", 0
	if _, path, n, ok := runtime.Caller(1); ok {
		file, line = filepath.Base(path), n
	}
	return fmt.Errorf("Bug in lazygitk: %s (%s:%d)", fmt.Sprintf(format, args...), file, line)
}

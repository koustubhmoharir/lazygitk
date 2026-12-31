package helpers

import (
	"os"
	"time"
)

// Fork: a stopped command that wrote may leave the worktree's index.lock behind,
// which blocks every later Git command. lazygitk asks about it once no other Git
// process runs (see fork_stop_operation_helper.go).

// indexLock is an index.lock file as it was found after a stopped command.
type indexLock struct {
	path    string
	modTime time.Time
	size    int64
}

// lockChecks is how often a lock is looked at while a Git process runs: the
// refresh that follows a stopped operation runs some, for a short time.
const lockChecks = 10

// lockLeftBy returns the lock file at path if it was modified after the command
// started, and no other Git process runs. gitRunning reports whether one does; an
// error from it means that nothing is known, so the lock is left alone. It looks
// again after wait while one runs.
func lockLeftBy(path string, started time.Time, gitRunning func() (bool, error), wait time.Duration) (indexLock, bool) {
	for range lockChecks {
		info, err := os.Stat(path)
		if err != nil || !info.ModTime().After(started) {
			return indexLock{}, false
		}
		running, err := gitRunning()
		if err != nil {
			return indexLock{}, false
		}
		if !running {
			return indexLock{path: path, modTime: info.ModTime(), size: info.Size()}, true
		}
		time.Sleep(wait)
	}
	return indexLock{}, false
}

// unchanged reports whether the file is still the one that was found, with the
// same time and size.
func (self indexLock) unchanged() bool {
	info, err := os.Stat(self.path)
	return err == nil && info.ModTime().Equal(self.modTime) && info.Size() == self.size
}

//go:build windows

package fileowner

import (
	"io/fs"
	"os"
)

// Windows has no Unix owner, group or set-id bits.

// NoFollow is no flag on Windows.
const NoFollow = 0

// Owns reports true: there is no owner to tell apart.
func Owns(fs.FileInfo) bool { return true }

// MustBeWritable reports false.
func MustBeWritable(fs.FileInfo) bool { return false }

// Keep does nothing.
func Keep(*os.File, fs.FileInfo) error { return nil }

// Chmod sets the mode by the file's name.
func Chmod(file *os.File, mode fs.FileMode) error { return os.Chmod(file.Name(), mode) }

// RestoreSetID does nothing.
func RestoreSetID(*os.File, fs.FileInfo) error { return nil }

// GiveNew does nothing.
func GiveNew(string) {}

// GiveNewIn does nothing.
func GiveNewIn(*os.Root, string) {}

// MkdirAll is os.MkdirAll.
func MkdirAll(path string, perm fs.FileMode) error { return os.MkdirAll(path, perm) }

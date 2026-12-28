// Package dirdiff compares two directories on disk (Fork: n d). It never writes to either of
// them, and needs no GUI.
package dirdiff

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Kind is what a compared directory holds at a path.
type Kind int

const (
	Missing Kind = iota
	Regular
	Symlink
	// Directory is a directory, which is not followed when it is reached through a link.
	Directory
	// Blocked is a path below something that is not a directory, such as a file or a link: there
	// is no file there, and none can be created.
	Blocked
	// Special is a socket, pipe or device, which is never opened.
	Special
)

// The statuses of an entry, which are git's letters.
const (
	Added    = "A"
	Deleted  = "D"
	Modified = "M"
	Same     = ""
)

// Lstat says what root holds at the slash-separated relative path, following no link below root.
// The info is nil unless there is something at the path.
func Lstat(root string, rel string) (Kind, fs.FileInfo, error) {
	parts := strings.Split(rel, "/")
	path := root
	for i, part := range parts {
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return Missing, nil, nil
		case errors.Is(err, syscall.ENOTDIR):
			return Blocked, nil, nil
		case err != nil:
			return Missing, nil, err
		case i < len(parts)-1:
			if !info.IsDir() {
				return Blocked, nil, nil
			}
		case info.Mode().IsRegular():
			return Regular, info, nil
		case info.Mode()&fs.ModeSymlink != 0:
			return Symlink, info, nil
		case info.IsDir():
			return Directory, info, nil
		default:
			return Special, info, nil
		}
	}
	return Missing, nil, nil
}

// EntryStatus says how the path differs between the two directories: Added when only the right
// one has a file there, Deleted when only the left one has, Modified, or Same. A path that is a
// socket, pipe or device on either side is Same. A path that can't be read is Modified, and
// the error says why.
func EntryStatus(ctx context.Context, left string, right string, rel string) (string, error) {
	leftKind, leftInfo, leftErr := Lstat(left, rel)
	rightKind, rightInfo, rightErr := Lstat(right, rel)
	if err := cmpFirst(leftErr, rightErr); err != nil {
		return Modified, err
	}
	if leftKind == Special || rightKind == Special {
		return Same, nil
	}

	isFile := func(kind Kind) bool { return kind == Regular || kind == Symlink }
	switch {
	case !isFile(leftKind) && !isFile(rightKind):
		return Same, nil
	case !isFile(leftKind):
		return Added, nil
	case !isFile(rightKind):
		return Deleted, nil
	case leftKind != rightKind:
		return Modified, nil
	}

	leftPath := filepath.Join(left, filepath.FromSlash(rel))
	rightPath := filepath.Join(right, filepath.FromSlash(rel))
	if leftKind == Symlink {
		leftTarget, leftErr := os.Readlink(leftPath)
		rightTarget, rightErr := os.Readlink(rightPath)
		if err := cmpFirst(leftErr, rightErr); err != nil || leftTarget != rightTarget {
			return Modified, err
		}
		return Same, nil
	}

	if leftInfo.Size() != rightInfo.Size() {
		return Modified, nil
	}
	same, err := SameContent(ctx, leftPath, rightPath)
	if err != nil || !same {
		return Modified, err
	}
	return Same, nil
}

func cmpFirst(a error, b error) error {
	if a != nil {
		return a
	}
	return b
}

// SameContent reports whether two files hold the same bytes, reading both a block at a time.
func SameContent(ctx context.Context, a string, b string) (bool, error) {
	var files [2]*os.File
	var sizes [2]int64
	for i, path := range []string{a, b} {
		file, err := os.Open(path)
		if err != nil {
			return false, err
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil {
			return false, err
		}
		files[i], sizes[i] = file, info.Size()
	}
	if sizes[0] != sizes[1] {
		return false, nil
	}

	var blocks [2][64 * 1024]byte
	for {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		var read [2]int
		var ended [2]bool
		for i, file := range files {
			n, err := io.ReadFull(file, blocks[i][:])
			read[i], ended[i] = n, errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
			if err != nil && !ended[i] {
				return false, err
			}
		}
		if !bytes.Equal(blocks[0][:read[0]], blocks[1][:read[1]]) {
			return false, nil
		}
		if ended[0] || ended[1] {
			return ended[0] && ended[1], nil
		}
	}
}

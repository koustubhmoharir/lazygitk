//go:build unix

package fileowner

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
)

// NoFollow is the flag that makes opening a symlink an error instead of opening its target.
const NoFollow = syscall.O_NOFOLLOW

var errOwner = errors.New("the owner of a setuid file can't be kept")

type ids struct{ uid, gid uint32 }

func idsOf(info fs.FileInfo) (ids, bool) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return ids{}, false
	}
	return ids{stat.Uid, stat.Gid}, true
}

func isRoot() bool { return os.Geteuid() == 0 }

// Owns reports whether the file is this process's own.
func Owns(info fs.FileInfo) bool {
	owner, ok := idsOf(info)
	return ok && int(owner.uid) == os.Geteuid()
}

// MustBeWritable reports whether the file may be replaced only if it can be opened for writing:
// its owner may replace it whatever its mode, and so may root.
func MustBeWritable(info fs.FileInfo) bool {
	owner, ok := idsOf(info)
	return ok && mustBeWritable(os.Geteuid(), owner.uid)
}

func mustBeWritable(euid int, owner uint32) bool { return euid != 0 && euid != int(owner) }

// Keep gives the new file, which is to replace old, the group of old, and as root also its owner.
// It fails when that can't be done, or when old is setuid and its owner can't be kept, as the
// bit would then give the rights of another user. The caller sets the mode afterwards, since a
// change of owner clears the set-id bits.
func Keep(file *os.File, old fs.FileInfo) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	current, currentOk := idsOf(info)
	wanted, wantedOk := idsOf(old)
	if !currentOk || !wantedOk {
		return nil
	}
	uid, gid, ok := keptIDs(isRoot(), old.Mode()&fs.ModeSetuid != 0, current, wanted)
	if !ok {
		return errOwner
	}
	if uid == -1 && gid == -1 {
		return nil
	}
	return file.Chown(uid, gid)
}

// keptIDs says what to change on a new file, with the current owner and group, that replaces one
// with the wanted ones. -1 leaves an id as it is. ok is false when a setuid file would get
// another owner.
func keptIDs(root bool, setuid bool, current ids, wanted ids) (uid int, gid int, ok bool) {
	uid, gid = -1, -1
	if current.uid != wanted.uid {
		if root {
			uid = int(wanted.uid)
		} else if setuid {
			return -1, -1, false
		}
	}
	if current.gid != wanted.gid {
		gid = int(wanted.gid)
	}
	return uid, gid, true
}

// Chmod sets the mode of the open file.
func Chmod(file *os.File, mode fs.FileMode) error { return file.Chmod(mode) }

// RestoreSetID puts back the set-id bits that writing to the file cleared. before is the file as
// it was before the write. Only the file's owner does this.
func RestoreSetID(file *os.File, before fs.FileInfo) error {
	if before.Mode()&(fs.ModeSetuid|fs.ModeSetgid) == 0 || !Owns(before) {
		return nil
	}
	return file.Chmod(Mode(before))
}

// GiveNew gives the file, link or folder that this process has just made to the user that it
// belongs to, when this process is root: see ownerForNewItem. It is done as well as it can be,
// and otherwise the item stays root's.
func GiveNew(path string) { giveNew(path, os.Stat, os.Lchown) }

// GiveNewIn is GiveNew for an item below root, which nothing outside root is touched for.
func GiveNewIn(root *os.Root, name string) { giveNew(name, root.Stat, root.Lchown) }

func giveNew(path string, stat func(string) (fs.FileInfo, error), lchown func(string, int, int) error) {
	if !isRoot() {
		return
	}
	parent, err := stat(filepath.Dir(path))
	if err != nil {
		return
	}
	parentIDs, ok := idsOf(parent)
	if !ok {
		return
	}
	owner := ownerForNewItem(parentIDs, parent.Mode()&fs.ModeSetgid != 0,
		os.Getenv("SUDO_UID"), os.Getenv("SUDO_GID"))
	_ = lchown(path, int(owner.uid), int(owner.gid))
}

// ownerForNewItem picks the owner of what root makes in a folder: the user who ran sudo, or
// without sudo the folder's owner and group. A setgid folder's group wins over sudo's.
func ownerForNewItem(parent ids, parentSetgid bool, sudoUID string, sudoGID string) ids {
	uid, err := strconv.ParseUint(sudoUID, 10, 32)
	if err != nil {
		return parent
	}
	owner := ids{uint32(uid), parent.gid}
	if gid, err := strconv.ParseUint(sudoGID, 10, 32); err == nil && !parentSetgid {
		owner.gid = uint32(gid)
	}
	return owner
}

// MkdirAll is os.MkdirAll, and gives away the folders that it made, as GiveNew does.
func MkdirAll(path string, perm fs.FileMode) error {
	var missing []string
	if isRoot() {
		for dir := filepath.Clean(path); ; dir = filepath.Dir(dir) {
			if _, err := os.Lstat(dir); !errors.Is(err, fs.ErrNotExist) {
				break
			}
			missing = append(missing, dir)
		}
	}
	err := os.MkdirAll(path, perm)
	// From the top, so that each takes after the one above it.
	for _, dir := range slices.Backward(missing) {
		GiveNew(dir)
	}
	return err
}

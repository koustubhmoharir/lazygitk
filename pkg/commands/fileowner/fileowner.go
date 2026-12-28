// Package fileowner keeps and sets the Unix owner, group and mode of the files that lazygitk
// writes. On Windows there is nothing to keep, and its functions do nothing beyond plain file
// operations. ACLs and extended attributes are not handled.
package fileowner

import "io/fs"

// modeBits are all the bits of a file's mode that can be set.
const modeBits = fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid | fs.ModeSticky

// Mode returns all the permission bits of the file, the set-id and sticky bits included.
func Mode(info fs.FileInfo) fs.FileMode { return info.Mode() & modeBits }

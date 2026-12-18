package gui

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the two versions of a file that the built-in view shows (see types.FileDiffTask), read
// on the render's goroutine. A side that the revision doesn't have is empty. A file the view
// can't show as rows is shown as git's own diff instead: a binary one, a folder or submodule at
// the path, or one over maxHighlightedFileSize, which is decided from its size before any of it
// is read. A git failure is an error, which the render shows, not an empty side.

// fileDiffSides is what the built-in view draws its rows from, or the reason it draws git's diff
// instead.
type fileDiffSides struct {
	old, new string
	// fallback says that the view can't show the file, so git's own diff is shown.
	fallback bool
	// tooLarge says that the fallback is because a side is over maxHighlightedFileSize.
	tooLarge bool
}

// readFileDiffSides reads the two sides of the file, which are the revisions oldSide and newSide.
// The sizes are checked before any content is read, so that a large file is never read whole.
func readFileDiffSides(reader types.FileReader, oldSide, newSide types.FileRevision) (fileDiffSides, error) {
	oldEntry, err := entryAt(reader, oldSide)
	if err != nil {
		return fileDiffSides{}, err
	}
	newEntry, err := entryAt(reader, newSide)
	if err != nil {
		return fileDiffSides{}, err
	}

	for _, entry := range []*git_commands.TreeEntry{oldEntry, newEntry} {
		if entry == nil {
			continue
		}
		// A submodule or a folder at the path is not a file that rows can show.
		if entry.Type != "blob" {
			return fileDiffSides{fallback: true}, nil
		}
		if entry.Size > maxHighlightedFileSize {
			return fileDiffSides{fallback: true, tooLarge: true}, nil
		}
	}

	oldContent, err := blobAt(reader, oldEntry)
	if err != nil {
		return fileDiffSides{}, err
	}
	newContent, err := blobAt(reader, newEntry)
	if err != nil {
		return fileDiffSides{}, err
	}
	if looksBinary(oldContent) || looksBinary(newContent) {
		return fileDiffSides{fallback: true}, nil
	}
	return fileDiffSides{old: oldContent, new: newContent}, nil
}

// entryAt returns the entry that side names, or nil when its revision has no file at its path.
// The listing is of the one path, and is checked for it exactly, since git may list others.
func entryAt(reader types.FileReader, side types.FileRevision) (*git_commands.TreeEntry, error) {
	entries, err := reader.GetTreeEntries(side.Rev, side.Path)
	if err != nil {
		return nil, err
	}
	for i := range entries {
		if entries[i].Path == side.Path {
			return &entries[i], nil
		}
	}
	return nil, nil
}

// blobAt returns the content of the entry, or "" for a side that has no file.
func blobAt(reader types.FileReader, entry *git_commands.TreeEntry) (string, error) {
	if entry == nil {
		return "", nil
	}
	return reader.BlobContent(entry.Object)
}

// looksBinary reports whether content is binary the way git decides it: a NUL byte among its
// first binaryDetectionSize bytes. It is the test fork_file_content.go applies to a file.
func looksBinary(content string) bool {
	head := content[:min(len(content), binaryDetectionSize)]
	return strings.IndexByte(head, 0) >= 0
}

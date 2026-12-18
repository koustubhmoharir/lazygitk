package gui

import (
	"errors"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

// fakeFileReader is a repository for the built-in view's loader: the entries of each revision and
// the content of each blob, by object name. A failure is returned for a revision or an object
// that names it.
type fakeFileReader struct {
	entries  map[string][]git_commands.TreeEntry
	blobs    map[string]string
	failRev  string
	failBlob string
	reads    []string
}

var errGitFailed = errors.New("fatal: bad object")

func (r *fakeFileReader) GetTreeEntries(ref string, pathspec string) ([]git_commands.TreeEntry, error) {
	if ref == r.failRev {
		return nil, errGitFailed
	}
	return r.entries[ref+":"+pathspec], nil
}

func (r *fakeFileReader) BlobContent(object string) (string, error) {
	r.reads = append(r.reads, object)
	if object == r.failBlob {
		return "", errGitFailed
	}
	return r.blobs[object], nil
}

// fileAt is a blob of the given size, at path in revision rev, with the object name object.
func fileAt(r *fakeFileReader, rev, path, object string, size int64) {
	if r.entries == nil {
		r.entries = map[string][]git_commands.TreeEntry{}
	}
	r.entries[rev+":"+path] = []git_commands.TreeEntry{{Path: path, Type: "blob", Object: object, Size: size}}
}

func TestFileDiffSidesReadsBothVersions(t *testing.T) {
	r := &fakeFileReader{blobs: map[string]string{"new": "two\n", "old": "one\n"}}
	fileAt(r, "from", "a.txt", "old", 4)
	fileAt(r, "to", "a.txt", "new", 4)

	sides, err := readFileDiffSides(r, types.FileRevision{Rev: "from", Path: "a.txt"}, types.FileRevision{Rev: "to", Path: "a.txt"})

	assert.NoError(t, err)
	assert.Equal(t, fileDiffSides{old: "one\n", new: "two\n"}, sides)
}

func TestFileDiffSidesOfAFileThatIsAddedIsEmptyBeforeIt(t *testing.T) {
	r := &fakeFileReader{blobs: map[string]string{"new": "x\n"}}
	fileAt(r, "to", "new.txt", "new", 2)

	sides, err := readFileDiffSides(r,
		types.FileRevision{Rev: "from", Path: "new.txt"},
		types.FileRevision{Rev: "to", Path: "new.txt"})

	assert.NoError(t, err)
	assert.Equal(t, fileDiffSides{old: "", new: "x\n"}, sides)
}

func TestFileDiffSidesOfAFileThatIsDeletedIsEmptyAfterIt(t *testing.T) {
	r := &fakeFileReader{blobs: map[string]string{"old": "x\n"}}
	fileAt(r, "from", "gone.txt", "old", 2)

	sides, err := readFileDiffSides(r,
		types.FileRevision{Rev: "from", Path: "gone.txt"},
		types.FileRevision{Rev: "to", Path: "gone.txt"})

	assert.NoError(t, err)
	assert.Equal(t, fileDiffSides{old: "x\n", new: ""}, sides)
}

func TestFileDiffSidesReadsTheRenamedFileUnderItsPreviousPath(t *testing.T) {
	r := &fakeFileReader{blobs: map[string]string{"old": "body\n", "new": "body\n"}}
	fileAt(r, "from", "old name.txt", "old", 5)
	fileAt(r, "to", "new name.txt", "new", 5)

	sides, err := readFileDiffSides(r,
		types.FileRevision{Rev: "from", Path: "old name.txt"},
		types.FileRevision{Rev: "to", Path: "new name.txt"})

	assert.NoError(t, err)
	assert.Equal(t, "body\n", sides.old)
	assert.Equal(t, "body\n", sides.new)
}

func TestFileDiffSidesIgnoresEntriesOfOtherPaths(t *testing.T) {
	// git may list a path that starts with the one asked for; it is not the file.
	r := &fakeFileReader{blobs: map[string]string{}}
	r.entries = map[string][]git_commands.TreeEntry{
		"to:a": {{Path: "a b", Type: "blob", Object: "other", Size: 1}},
	}

	sides, err := readFileDiffSides(r, types.FileRevision{Rev: "from", Path: "a"}, types.FileRevision{Rev: "to", Path: "a"})

	assert.NoError(t, err)
	assert.Equal(t, fileDiffSides{}, sides)
	assert.Empty(t, r.reads)
}

func TestFileDiffSidesFallsBackForABinaryFile(t *testing.T) {
	r := &fakeFileReader{blobs: map[string]string{"old": "text\n", "new": "PNG\x00\x01"}}
	fileAt(r, "from", "a.bin", "old", 5)
	fileAt(r, "to", "a.bin", "new", 6)

	sides, err := readFileDiffSides(r, types.FileRevision{Rev: "from", Path: "a.bin"}, types.FileRevision{Rev: "to", Path: "a.bin"})

	assert.NoError(t, err)
	assert.True(t, sides.fallback)
	assert.False(t, sides.tooLarge)
}

func TestFileDiffSidesFallsBackForAFileThatIsTooLargeWithoutReadingIt(t *testing.T) {
	r := &fakeFileReader{blobs: map[string]string{"new": "x"}}
	fileAt(r, "from", "big.txt", "old", maxHighlightedFileSize+1)
	fileAt(r, "to", "big.txt", "new", 1)

	sides, err := readFileDiffSides(r, types.FileRevision{Rev: "from", Path: "big.txt"}, types.FileRevision{Rev: "to", Path: "big.txt"})

	assert.NoError(t, err)
	assert.True(t, sides.fallback)
	assert.True(t, sides.tooLarge)
	assert.Empty(t, r.reads, "a large file is decided by its size, before any of it is read")
}

func TestFileDiffSidesAFileOfExactlyTheLimitIsShown(t *testing.T) {
	r := &fakeFileReader{blobs: map[string]string{"new": "x\n"}}
	fileAt(r, "from", "edge.txt", "old", maxHighlightedFileSize)
	fileAt(r, "to", "edge.txt", "new", 2)
	r.blobs["old"] = strings.Repeat("a", maxHighlightedFileSize)

	sides, err := readFileDiffSides(r, types.FileRevision{Rev: "from", Path: "edge.txt"}, types.FileRevision{Rev: "to", Path: "edge.txt"})

	assert.NoError(t, err)
	assert.False(t, sides.fallback)
}

func TestFileDiffSidesFallsBackForAFolderOrSubmoduleAtThePath(t *testing.T) {
	r := &fakeFileReader{blobs: map[string]string{}}
	r.entries = map[string][]git_commands.TreeEntry{
		"to:sub": {{Path: "sub", Type: "commit", Object: "abc", Size: -1}},
	}

	sides, err := readFileDiffSides(r, types.FileRevision{Rev: "from", Path: "sub"}, types.FileRevision{Rev: "to", Path: "sub"})

	assert.NoError(t, err)
	assert.True(t, sides.fallback)
	assert.False(t, sides.tooLarge)
}

func TestFileDiffSidesShowsAGitFailureAsAnErrorNotAnEmptySide(t *testing.T) {
	r := &fakeFileReader{failRev: "from", blobs: map[string]string{}}
	fileAt(r, "to", "a.txt", "new", 2)

	_, err := readFileDiffSides(r, types.FileRevision{Rev: "from", Path: "a.txt"}, types.FileRevision{Rev: "to", Path: "a.txt"})

	assert.ErrorIs(t, err, errGitFailed)
}

func TestFileDiffSidesShowsAFailedBlobReadAsAnError(t *testing.T) {
	r := &fakeFileReader{failBlob: "new", blobs: map[string]string{"old": "x\n"}}
	fileAt(r, "from", "a.txt", "old", 2)
	fileAt(r, "to", "a.txt", "new", 2)

	_, err := readFileDiffSides(r, types.FileRevision{Rev: "from", Path: "a.txt"}, types.FileRevision{Rev: "to", Path: "a.txt"})

	assert.ErrorIs(t, err, errGitFailed)
}

func TestLooksBinaryOnlyLooksAtTheDetectionSize(t *testing.T) {
	assert.True(t, looksBinary("ab\x00"))
	assert.False(t, looksBinary("ab\n"))
	assert.False(t, looksBinary(strings.Repeat("a", binaryDetectionSize)+"\x00"), "a NUL after the detection size is not seen")
}

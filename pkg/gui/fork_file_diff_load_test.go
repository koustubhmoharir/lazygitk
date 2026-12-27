package gui

import (
	"errors"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

// fakeFileReader is a repository for the built-in view's loader: what each side holds, and the
// content of each side. A failure is returned for the side that names it, and the reads are recorded.
type fakeFileReader struct {
	stats    map[string]types.FileStat
	contents map[string]string
	filtered bool
	failStat string
	failRead string
	reads    []string
}

var errGitFailed = errors.New("fatal: bad object")

func newFakeFileReader() *fakeFileReader {
	return &fakeFileReader{stats: map[string]types.FileStat{}, contents: map[string]string{}}
}

func (r *fakeFileReader) Stat(side types.FileRevision) (types.FileStat, error) {
	if side.Key() == r.failStat {
		return types.FileStat{}, errGitFailed
	}
	return r.stats[side.Key()], nil
}

func (r *fakeFileReader) Read(side types.FileRevision, _ types.FileStat) (string, error) {
	r.reads = append(r.reads, side.Key())
	if side.Key() == r.failRead {
		return "", errGitFailed
	}
	return r.contents[side.Key()], nil
}

func (r *fakeFileReader) HasFilter([]string) (bool, error) {
	return r.filtered, nil
}

// fileAt makes side hold a regular file with the given content and mode.
func (r *fakeFileReader) fileAt(side types.FileRevision, content string, mode string) {
	r.stats[side.Key()] = types.FileStat{Exists: true, Mode: mode, Size: int64(len(content)), Object: side.Key()}
	r.contents[side.Key()] = content
}

// symlinkAt makes side hold a symlink, whose content is the target.
func (r *fakeFileReader) symlinkAt(side types.FileRevision, target string) {
	r.stats[side.Key()] = types.FileStat{Exists: true, Mode: "120000", Size: int64(len(target)), Object: side.Key()}
	r.contents[side.Key()] = target
}

var (
	committedSide = types.FileRevision{Source: types.FileInCommit, Rev: "from", Path: "a.txt"}
	workingSide   = types.FileRevision{Source: types.FileInWorkingTree, Path: "a.txt"}
	indexSide     = types.FileRevision{Source: types.FileInIndex, Path: "a.txt"}
)

// taskOf is a task that compares the two sides of a file, with no staged side.
func taskOf(r *fakeFileReader, oldSide types.FileRevision, newSide types.FileRevision) *types.FileDiffTask {
	return &types.FileDiffTask{Path: newSide.Path, Old: oldSide, New: newSide, Reader: r}
}

func TestLoadFileDiffSidesReadsBothVersions(t *testing.T) {
	r := newFakeFileReader()
	r.fileAt(committedSide, "one\n", "100644")
	r.fileAt(workingSide, "two\n", "100644")

	sides, err := loadFileDiffSides(taskOf(r, committedSide, workingSide))

	assert.NoError(t, err)
	assert.Equal(t, "one\n", sides.old)
	assert.Equal(t, "two\n", sides.new)
}

func TestLoadFileDiffSidesOfAFileThatIsAddedIsEmptyBeforeIt(t *testing.T) {
	r := newFakeFileReader()
	r.fileAt(workingSide, "x\n", "100644")

	sides, err := loadFileDiffSides(taskOf(r, types.FileRevision{Source: types.FileAbsent, Path: "a.txt"}, workingSide))

	assert.NoError(t, err)
	assert.Equal(t, "", sides.old)
	assert.Equal(t, "x\n", sides.new)
}

func TestLoadFileDiffSidesOfAFileThatIsDeletedIsEmptyAfterIt(t *testing.T) {
	r := newFakeFileReader()
	r.fileAt(committedSide, "x\n", "100644")

	sides, err := loadFileDiffSides(taskOf(r, committedSide, workingSide))

	assert.NoError(t, err)
	assert.Equal(t, "x\n", sides.old)
	assert.Equal(t, "", sides.new)
}

func TestLoadFileDiffSidesOfAFileWithNoSidesAtAllHasNoChanges(t *testing.T) {
	r := newFakeFileReader()

	sides, err := loadFileDiffSides(taskOf(r, types.FileRevision{Source: types.FileAbsent, Path: "a.txt"}, indexSide))

	assert.NoError(t, err)
	assert.False(t, sides.fallback)
	assert.Empty(t, r.reads)
}

func TestLoadFileDiffSidesOfAFileWithoutAContentChangeAndNoChangeOfModeOrNameHasNoRows(t *testing.T) {
	r := newFakeFileReader()
	r.fileAt(committedSide, "same\n", "100644")
	r.fileAt(workingSide, "same\n", "100644")

	sides, err := loadFileDiffSides(taskOf(r, committedSide, workingSide))

	assert.NoError(t, err)
	assert.False(t, sides.fallback)
	assert.Equal(t, sides.old, sides.new)
}

func TestLoadFileDiffSidesShowsGitsDiffForEqualContentsWithAChangedMode(t *testing.T) {
	r := newFakeFileReader()
	r.fileAt(committedSide, "same\n", "100644")
	r.fileAt(workingSide, "same\n", "100755")

	sides, err := loadFileDiffSides(taskOf(r, committedSide, workingSide))

	assert.NoError(t, err)
	assert.True(t, sides.fallback)
}

func TestLoadFileDiffSidesShowsGitsDiffForAnEmptyFileThatIsAdded(t *testing.T) {
	// Empty on both sides, but the file's mode is new, which git's diff says.
	r := newFakeFileReader()
	r.fileAt(workingSide, "", "100644")

	sides, err := loadFileDiffSides(taskOf(r, types.FileRevision{Source: types.FileAbsent, Path: "a.txt"}, workingSide))

	assert.NoError(t, err)
	assert.True(t, sides.fallback)
}

func TestLoadFileDiffSidesShowsGitsDiffForEqualContentsWithAChangedName(t *testing.T) {
	r := newFakeFileReader()
	renamedFrom := types.FileRevision{Source: types.FileInCommit, Rev: "from", Path: "old name.txt"}
	r.fileAt(renamedFrom, "same\n", "100644")
	r.fileAt(types.FileRevision{Source: types.FileInIndex, Path: "new name.txt"}, "same\n", "100644")

	sides, err := loadFileDiffSides(taskOf(r, renamedFrom, types.FileRevision{Source: types.FileInIndex, Path: "new name.txt"}))

	assert.NoError(t, err)
	assert.True(t, sides.fallback)
}

func TestLoadFileDiffSidesShowsGitsDiffForABinaryFile(t *testing.T) {
	r := newFakeFileReader()
	r.fileAt(committedSide, "text\n", "100644")
	r.fileAt(workingSide, "PNG\x00\x01", "100644")

	sides, err := loadFileDiffSides(taskOf(r, committedSide, workingSide))

	assert.NoError(t, err)
	assert.True(t, sides.fallback)
	assert.NotEqual(t, fallbackTooLarge, sides.reason)
}

func TestLoadFileDiffSidesShowsGitsDiffForAFileThatIsTooLargeWithoutReadingIt(t *testing.T) {
	r := newFakeFileReader()
	r.stats[committedSide.Key()] = types.FileStat{Exists: true, Mode: "100644", Size: maxHighlightedFileSize + 1}
	r.fileAt(workingSide, "x", "100644")

	sides, err := loadFileDiffSides(taskOf(r, committedSide, workingSide))

	assert.NoError(t, err)
	assert.True(t, sides.fallback)
	assert.Equal(t, fallbackTooLarge, sides.reason)
	assert.Empty(t, r.reads, "a large file is decided by its size, before any of it is read")
}

func TestLoadFileDiffSidesShowsAFileOfExactlyTheLimit(t *testing.T) {
	r := newFakeFileReader()
	r.fileAt(committedSide, strings.Repeat("a", maxHighlightedFileSize), "100644")
	r.fileAt(workingSide, "x\n", "100644")

	sides, err := loadFileDiffSides(taskOf(r, committedSide, workingSide))

	assert.NoError(t, err)
	assert.False(t, sides.fallback)
}

func TestLoadFileDiffSidesShowsGitsDiffForASymlink(t *testing.T) {
	r := newFakeFileReader()
	r.fileAt(committedSide, "target\n", "100644")
	r.symlinkAt(workingSide, "elsewhere")

	sides, err := loadFileDiffSides(taskOf(r, committedSide, workingSide))

	assert.NoError(t, err)
	assert.True(t, sides.fallback)
	assert.Empty(t, r.reads, "a symlink's content is not read as text")
}

func TestLoadFileDiffSidesShowsGitsDiffForASubmodule(t *testing.T) {
	r := newFakeFileReader()
	r.stats[committedSide.Key()] = types.FileStat{Exists: true, Mode: "160000", Size: -1}

	sides, err := loadFileDiffSides(taskOf(r, committedSide, workingSide))

	assert.NoError(t, err)
	assert.True(t, sides.fallback)
}

func TestLoadFileDiffSidesShowsGitsDiffForAPathWithAFilter(t *testing.T) {
	r := newFakeFileReader()
	r.filtered = true
	r.fileAt(committedSide, "one\n", "100644")
	r.fileAt(workingSide, "two\n", "100644")

	sides, err := loadFileDiffSides(taskOf(r, committedSide, workingSide))

	assert.NoError(t, err)
	assert.True(t, sides.fallback)
	assert.Empty(t, r.reads, "a filter may be slow, so no side is read through it")
}

func TestLoadFileDiffSidesShowsAFailedStatAsAnErrorNotAnEmptySide(t *testing.T) {
	r := newFakeFileReader()
	r.failStat = committedSide.Key()
	r.fileAt(workingSide, "x\n", "100644")

	_, err := loadFileDiffSides(taskOf(r, committedSide, workingSide))

	assert.ErrorIs(t, err, errGitFailed)
}

func TestLoadFileDiffSidesShowsAFailedReadAsAnErrorNotAnEmptySide(t *testing.T) {
	r := newFakeFileReader()
	r.fileAt(committedSide, "x\n", "100644")
	r.fileAt(workingSide, "y\n", "100644")
	r.failRead = workingSide.Key()

	_, err := loadFileDiffSides(taskOf(r, committedSide, workingSide))

	assert.ErrorIs(t, err, errGitFailed)
}

func TestLoadFileDiffSidesFindsHiddenStagedChanges(t *testing.T) {
	stagedSide := indexSide
	tests := []struct {
		name    string
		staged  string
		working string
		want    bool
	}{
		{"a staged change the working file has undone is hidden", "one\nTWO\n", "one\ntwo\n", true},
		{"a staged change the working file keeps is shown", "one\nTWO\n", "one\nTWO\n", false},
		{"no staged change hides nothing", "one\ntwo\n", "one\nthree\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newFakeFileReader()
			r.fileAt(committedSide, "one\ntwo\n", "100644")
			r.fileAt(stagedSide, tt.staged, "100644")
			r.fileAt(workingSide, tt.working, "100644")
			task := taskOf(r, committedSide, workingSide)
			task.Staged = &stagedSide

			sides, err := loadFileDiffSides(task)

			assert.NoError(t, err)
			assert.Equal(t, tt.want, sides.hiddenStaged)
		})
	}
}

func TestLoadFileDiffSidesSaysThatAStagedVersionItCannotCompareIsHidden(t *testing.T) {
	stagedSide := indexSide
	stage := map[string]func(r *fakeFileReader){
		"a symlink":     func(r *fakeFileReader) { r.symlinkAt(stagedSide, "target") },
		"a binary file": func(r *fakeFileReader) { r.fileAt(stagedSide, "PNG\x00", "100644") },
		"a large file": func(r *fakeFileReader) {
			r.fileAt(stagedSide, strings.Repeat("a", maxHighlightedFileSize+1), "100644")
		},
	}
	for name, stageVersion := range stage {
		t.Run(name, func(t *testing.T) {
			r := newFakeFileReader()
			r.fileAt(committedSide, "one\n", "100644")
			r.fileAt(workingSide, "one\n", "100644")
			stageVersion(r)
			task := taskOf(r, committedSide, workingSide)
			task.Staged = &stagedSide

			sides, err := loadFileDiffSides(task)

			assert.NoError(t, err)
			assert.True(t, sides.hiddenStaged)
		})
	}
}

func TestLooksBinaryOnlyLooksAtTheDetectionSize(t *testing.T) {
	assert.True(t, looksBinary("ab\x00"))
	assert.False(t, looksBinary("ab\n"))
	assert.False(t, looksBinary(strings.Repeat("a", binaryDetectionSize)+"\x00"), "a NUL after the detection size is not seen")
}

// An untracked file emptied in the built-in view: the committed side is absent, which has no mode,
// and the edited working file is absent too. Both sides are then empty, and the rows of nothing are
// the view, not git's diff, so that the edit can be undone and saved.
func TestLoadFileDiffSidesOfAnEmptiedUntrackedFileShowsRows(t *testing.T) {
	r := newFakeFileReader()
	r.fileAt(workingSide, "x\n", "100644")
	task := taskOf(r, types.FileRevision{Source: types.FileAbsent, Path: "a.txt"}, workingSide)
	task.Edits[filediff.SideNew] = &filediff.Document{}

	sides, err := loadFileDiffSides(task)

	assert.NoError(t, err)
	assert.False(t, sides.fallback, "an emptied file must not fall back to git's diff")
	assert.Equal(t, "", sides.old)
	assert.Equal(t, "", sides.new)
}

// A file whose mode changed, edited back to the content it has in the committed version: there are no
// rows that differ, so the view shows its note for that, not git's diff, while the sides are edited.
func TestLoadFileDiffSidesEditedToEqualContentsIgnoresTheModeChange(t *testing.T) {
	r := newFakeFileReader()
	r.fileAt(committedSide, "x\n", "100644")
	r.fileAt(workingSide, "y\n", "100755")
	task := taskOf(r, committedSide, workingSide)
	task.Edits[filediff.SideNew] = ptr(filediff.NewDocument("x\n"))

	sides, err := loadFileDiffSides(task)

	assert.NoError(t, err)
	assert.False(t, sides.fallback, "an edited side compares its contents, not git's view of the mode")
	assert.Equal(t, "x\n", sides.old)
	assert.Equal(t, "x\n", sides.new)
}

func ptr[T any](v T) *T {
	return &v
}

// Git has no file to show typed text from, so rows are shown however large it is and whatever it
// holds: the fallback would leave the text out.
func TestLoadFileDiffSidesShowsRowsForAnyTypedText(t *testing.T) {
	r := newFakeFileReader()
	typedSide := types.FileRevision{Source: types.FileUntitled}
	r.fileAt(typedSide, "", "100644")
	task := taskOf(r, typedSide, typedSide)
	text := "\x00" + strings.Repeat("a", maxHighlightedFileSize)
	task.Edits[filediff.SideNew] = ptr(filediff.NewDocument(text))

	sides, err := loadFileDiffSides(task)

	assert.NoError(t, err)
	assert.False(t, sides.fallback)
	assert.Equal(t, text, sides.new)
}

// A file without the typed side's content is still not the same file under another name, and a
// binary file beside typed text still shows git's diff.
func TestLoadFileDiffSidesOfAFileBesideTypedText(t *testing.T) {
	typedSide := types.FileRevision{Source: types.FileUntitled}
	file := types.FileRevision{Source: types.FileOnDisk, Path: "/a.txt"}
	for content, fallback := range map[string]bool{"": false, "PNG\x00": true} {
		r := newFakeFileReader()
		r.fileAt(typedSide, "", "100644")
		r.fileAt(file, content, "100755")

		sides, err := loadFileDiffSides(taskOf(r, file, typedSide))

		assert.NoError(t, err)
		assert.Equal(t, fallback, sides.fallback, "content %q", content)
	}
}

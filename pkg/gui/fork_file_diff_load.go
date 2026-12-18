package gui

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the two versions of a file that the built-in view shows (see types.FileDiffTask), read
// on the render's goroutine. A side that has no file is empty. The view shows git's own diff
// instead of rows when a side is not a regular file (a symlink or a submodule), when a side is
// over maxHighlightedFileSize, which is decided from the sizes before any content is read, when
// a side is binary, or when a path has a filter, whose content git reads for the sides. Equal
// contents whose mode or name changed have no rows, so git's diff, which says what changed, is
// shown too. A git failure is an error, which the render shows, not an empty side.

// fileDiffSides is what the built-in view draws its rows from, or the reason it draws git's diff
// instead.
type fileDiffSides struct {
	old, new string
	// fallback says that the view can't show the file, so git's own diff is shown.
	fallback bool
	// tooLarge says that the fallback is because a side is over maxHighlightedFileSize.
	tooLarge bool
	// hiddenStaged says that the comparison hides staged changes (see hiddenStagedChanges).
	hiddenStaged bool
}

// loadFileDiffSides reads the two sides of the task's file.
func loadFileDiffSides(task *types.FileDiffTask) (fileDiffSides, error) {
	oldStat, err := task.Reader.Stat(task.Old)
	if err != nil {
		return fileDiffSides{}, err
	}
	newStat, err := task.Reader.Stat(task.New)
	if err != nil {
		return fileDiffSides{}, err
	}

	if !oldStat.IsRegularFile() || !newStat.IsRegularFile() {
		return fileDiffSides{fallback: true}, nil
	}
	if oldStat.Size > maxHighlightedFileSize || newStat.Size > maxHighlightedFileSize {
		return fileDiffSides{fallback: true, tooLarge: true}, nil
	}

	filtered, err := hasFilter(task)
	if err != nil || filtered {
		return fileDiffSides{fallback: true}, err
	}

	oldContent, err := readSide(task.Reader, task.Old, oldStat)
	if err != nil {
		return fileDiffSides{}, err
	}
	newContent, err := readSide(task.Reader, task.New, newStat)
	if err != nil {
		return fileDiffSides{}, err
	}
	if looksBinary(oldContent) || looksBinary(newContent) {
		return fileDiffSides{fallback: true}, nil
	}

	// Equal contents have no rows, so a change of mode or name is shown as git says it.
	if oldContent == newContent && (oldStat.Mode != newStat.Mode || task.Old.Path != task.New.Path) {
		return fileDiffSides{fallback: true}, nil
	}

	sides := fileDiffSides{old: oldContent, new: newContent}
	if task.Staged != nil {
		sides.hiddenStaged, err = hiddenStagedChanges(task, oldContent, newContent)
		if err != nil {
			return fileDiffSides{}, err
		}
	}
	return sides, nil
}

// hasFilter reports whether git applies a filter to the file's path, in either of its sides, when
// one of the sides is read from git. A filter may be slow or use the network, so git's diff shows
// such a file instead.
func hasFilter(task *types.FileDiffTask) (bool, error) {
	if !isStoredSide(task.Old) && !isStoredSide(task.New) {
		return false, nil
	}
	return task.Reader.HasFilter([]string{task.Old.Path, task.New.Path})
}

// isStoredSide reports whether git stores the side, rather than the working tree or nothing.
func isStoredSide(side types.FileRevision) bool {
	switch side.Source {
	case types.FileInCommit, types.FileInHead, types.FileInIndex:
		return true
	case types.FileInWorkingTree, types.FileAbsent:
		return false
	}
	return false
}

// readSide returns the content of the side, which the stat says is a regular file, or "" for a
// side that has no file.
func readSide(reader types.FileReader, side types.FileRevision, stat types.FileStat) (string, error) {
	if !stat.Exists {
		return "", nil
	}
	return reader.Read(side, stat)
}

// hiddenStagedChanges reports whether the comparison of the task hides some staged changes: the
// index's version of the file differs from the committed one in lines that the working file has
// as they were committed. The committed side is old and the working file new. An index version
// that can't be compared line by line (a symlink, a binary or a large file) differs from both of
// those, which can, so it is a staged change that the comparison doesn't show.
func hiddenStagedChanges(task *types.FileDiffTask, oldContent string, newContent string) (bool, error) {
	stat, err := task.Reader.Stat(*task.Staged)
	if err != nil {
		return false, err
	}
	if !stat.IsRegularFile() || stat.Size > maxHighlightedFileSize {
		return true, nil
	}
	stagedContent, err := readSide(task.Reader, *task.Staged, stat)
	if err != nil {
		return false, err
	}
	if looksBinary(stagedContent) {
		return true, nil
	}

	matcher := filediff.LineMatcher{IgnoreWhitespace: task.Options.IgnoreWhitespace}
	committed := filediff.SplitLines(oldContent)
	staged := matcher.Match(committed, filediff.SplitLines(stagedContent))
	working := matcher.Match(committed, filediff.SplitLines(newContent))
	return len(filediff.HiddenBlocks(staged, working)) > 0, nil
}

// looksBinary reports whether content is binary the way git decides it: a NUL byte among its
// first binaryDetectionSize bytes. It is the test fork_file_content.go applies to a file.
func looksBinary(content string) bool {
	head := content[:min(len(content), binaryDetectionSize)]
	return strings.IndexByte(head, 0) >= 0
}

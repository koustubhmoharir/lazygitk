package gui

import (
	"github.com/jesseduffield/lazygit/pkg/utils"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the two versions of a file that the built-in view shows (see types.FileDiffTask), read
// on the render's goroutine. A side that has no file is empty. The view shows git's own diff
// instead of rows when a side is not a regular file (a symlink or a submodule), when a side is
// over maxHighlightedFileSize, which is decided from the sizes before any content is read, when
// a side is binary, or when a path has a filter, whose content git reads for the sides. Equal
// contents whose mode or name changed have no rows, so git's diff, which says what changed, is
// shown too. Typed text has no file that git could show, so a comparison with such a side has rows
// whatever its size, and the text is never taken for binary. A git failure is an error, which the
// render shows, not an empty side.

// fileDiffSides is what the built-in view draws its rows from, or the reason it draws git's diff
// instead.
type fileDiffSides struct {
	old, new string
	// oldStat and newStat are the sides' stats, as the render found them.
	oldStat, newStat types.FileStat
	// fallback says that the view can't show the file, so git's own diff is shown.
	fallback bool
	// reason says why, for a fallback.
	reason fallbackReason
	// hiddenStaged says that the comparison hides staged changes (see hiddenStagedChanges).
	hiddenStaged bool
}

// fallbackReason is why the built-in view can't show a file. The view of one file shows git's
// diff then, and a commit's page says the reason (see fork_commit_view_files.go).
type fallbackReason int

const (
	noFallback fallbackReason = iota
	// fallbackNotRegular: a side is a symlink, a submodule or another thing that is not a file.
	fallbackNotRegular
	// fallbackTooLarge: a side is over maxHighlightedFileSize.
	fallbackTooLarge
	// fallbackFiltered: the path has a filter.
	fallbackFiltered
	// fallbackBinary: a side is binary.
	fallbackBinary
	// fallbackNoRows: the contents are equal, and the mode or the name changed.
	fallbackNoRows
)

func fallBack(reason fallbackReason) fileDiffSides {
	return fileDiffSides{fallback: true, reason: reason}
}

// loadFileDiffSides reads the two sides of the task's file. A side that is edited is not read: its
// text is the edit, and its stat is that of the file on disk, which only its mode is taken from.
func loadFileDiffSides(task *types.FileDiffTask) (fileDiffSides, error) {
	oldStat, err := statFileDiffSide(task, task.Old, task.Edits[filediff.SideOld])
	if err != nil {
		return fileDiffSides{}, err
	}
	newStat, err := statFileDiffSide(task, task.New, task.Edits[filediff.SideNew])
	if err != nil {
		return fileDiffSides{}, err
	}

	if !oldStat.IsRegularFile() || !newStat.IsRegularFile() {
		return fallBack(fallbackNotRegular), nil
	}
	typed := task.Old.Source == types.FileUntitled || task.New.Source == types.FileUntitled
	if !typed && (oldStat.Size > maxHighlightedFileSize || newStat.Size > maxHighlightedFileSize) {
		return fallBack(fallbackTooLarge), nil
	}

	filtered, err := hasFilter(task)
	if err != nil || filtered {
		return fallBack(fallbackFiltered), err
	}

	oldContent, err := readFileDiffSide(task, task.Old, oldStat, task.Edits[filediff.SideOld])
	if err != nil {
		return fileDiffSides{}, err
	}
	newContent, err := readFileDiffSide(task, task.New, newStat, task.Edits[filediff.SideNew])
	if err != nil {
		return fileDiffSides{}, err
	}
	binary := func(side types.FileRevision, content string) bool {
		return side.Source != types.FileUntitled && looksBinary(content)
	}
	if binary(task.Old, oldContent) || binary(task.New, newContent) {
		return fallBack(fallbackBinary), nil
	}

	// Equal contents have no rows, so a change of mode or name is shown as git says it. An edited side
	// has no such change to show: its rows say what is equal, and an edit can be undone from them.
	edited := task.Edits[filediff.SideOld] != nil || task.Edits[filediff.SideNew] != nil
	// Two files have different paths however equal they are, and are said to be equal.
	versions := !task.Old.Source.OutsideRepository()
	renamed := task.Old.Path != task.New.Path
	if !edited && oldContent == newContent && versions && (renamed || oldStat.Mode != newStat.Mode) {
		return fallBack(fallbackNoRows), nil
	}

	sides := fileDiffSides{old: oldContent, new: newContent, oldStat: oldStat, newStat: newStat}
	if task.Staged != nil {
		sides.hiddenStaged, err = hiddenStagedChanges(task, oldContent, newContent)
		if err != nil {
			return fileDiffSides{}, err
		}
	}
	return sides, nil
}

// statFileDiffSide returns the stat of a side. An edited side has the edit's existence and size. Its
// mode is the file's on disk, or a regular file's when there is no file there yet; a side that the
// edit leaves absent has no mode.
func statFileDiffSide(task *types.FileDiffTask, side types.FileRevision, edit *filediff.Document) (types.FileStat, error) {
	stat, err := task.Reader.Stat(side)
	if err != nil || edit == nil {
		return stat, err
	}
	switch {
	case !edit.Exists:
		stat.Mode = ""
	case !stat.Exists:
		stat.Mode = "100644"
	}
	stat.Exists = edit.Exists
	stat.Size = int64(len(edit.Content()))
	stat.Object = ""
	return stat, nil
}

// readFileDiffSide returns the text of a side, which the stat says is a regular file, or "" for a
// side that has no file. An edited side's text is its edit.
func readFileDiffSide(task *types.FileDiffTask, side types.FileRevision, stat types.FileStat, edit *filediff.Document) (string, error) {
	if edit != nil {
		if !edit.Exists {
			return "", nil
		}
		return edit.Content(), nil
	}
	return readSide(task.Reader, side, stat)
}

// load returns what the render read of the sides, for the view to keep (see types.FileDiffLoad).
func (s fileDiffSides) load() types.FileDiffLoad {
	return types.FileDiffLoad{
		Fallback: s.fallback,
		Old:      fileLoad(s.old, s.oldStat),
		New:      fileLoad(s.new, s.newStat),
	}
}

func fileLoad(text string, stat types.FileStat) types.FileLoad {
	load := types.FileLoad{Stat: stat, Text: text}
	if stat.Exists {
		load.Doc = filediff.NewDocument(text)
	}
	return load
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
	case types.FileInWorkingTree, types.FileAbsent, types.FileOnDisk, types.FileUntitled:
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
	return utils.LooksBinary(content)
}

package gui

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: draws one file's diff in a commit's page, under its heading (see
// fork_commit_view_task.go). It decides what to show and draws the rows as the view of a single
// file does, and says in one line why there are none. Git is asked about all the files at once
// for what that takes, and once per file for its two contents.

const absentMode = "000000"

// commitViewShortObject is how much of a submodule's commit is shown.
const commitViewShortObject = 8

// askAboutFiles asks git for the attributes and the sizes of all the files.
func (p *commitViewPage) askAboutFiles() {
	var paths, objects []string
	seenPaths, seenObjects := map[string]bool{}, map[string]bool{}
	for _, file := range p.files {
		for _, path := range []string{file.Path, file.OldPath} {
			if !seenPaths[path] {
				seenPaths[path] = true
				paths = append(paths, path)
			}
		}
		for _, side := range []struct{ mode, object string }{{file.OldMode, file.OldObject}, {file.NewMode, file.NewObject}} {
			if side.mode != absentMode && side.mode != git_commands.GitModeSubmodule && !seenObjects[side.object] {
				seenObjects[side.object] = true
				objects = append(objects, side.object)
			}
		}
	}

	p.filtered, p.generated, p.filteredErr = p.task.Source.FileAttributes(paths)
	if p.closed.Load() {
		return
	}
	p.sizes, p.sizesErr = p.task.Source.ObjectSizes(objects)
}

// commitFileReader is the types.FileReader of one file of the page, so that what to show of it is
// decided where it is for a single file (see loadFileDiffSides). It answers from what the page
// has asked about all its files, and reads the file's two contents together.
type commitFileReader struct {
	page     *commitViewPage
	file     git_commands.ChangedFile
	contents map[string]string
}

func (r *commitFileReader) Stat(side types.FileRevision) (types.FileStat, error) {
	if side.Source == types.FileAbsent {
		return types.FileStat{}, nil
	}
	if r.page.sizesErr != nil {
		return types.FileStat{}, r.page.sizesErr
	}
	mode := r.file.NewMode
	if side.Rev == r.file.OldObject {
		mode = r.file.OldMode
	}
	size, ok := r.page.sizes[side.Rev]
	if !ok {
		return types.FileStat{}, fmt.Errorf("object %s is missing", side.Rev)
	}
	return types.FileStat{Exists: true, Mode: mode, Size: size, Object: side.Rev}, nil
}

func (r *commitFileReader) Read(side types.FileRevision, _ types.FileStat) (string, error) {
	if r.contents == nil {
		var objects []string
		if r.file.OldMode != absentMode {
			objects = append(objects, r.file.OldObject)
		}
		if r.file.NewMode != absentMode {
			objects = append(objects, r.file.NewObject)
		}
		contents, err := r.page.task.Source.ObjectContents(objects)
		if err != nil {
			return "", err
		}
		r.contents = contents
	}
	return r.contents[side.Rev], nil
}

func (r *commitFileReader) HasFilter(paths []string) (bool, error) {
	if r.page.filteredErr != nil {
		return false, r.page.filteredErr
	}
	for _, path := range paths {
		if r.page.filtered[path] {
			return true, nil
		}
	}
	return false, nil
}

// foldedNote returns the note of a file that is folded, or "" for one that isn't.
func (p *commitViewPage) foldedNote(file git_commands.ChangedFile) string {
	var format string
	switch git_commands.FoldReasonOf(file, p.generated[file.Path]) {
	case git_commands.NotFolded:
		return ""
	case git_commands.FoldedAsLarge:
		format = p.layout.tr.CommitViewLargeFile
	case git_commands.FoldedAsLockFile:
		format = p.layout.tr.CommitViewLockFile
	case git_commands.FoldedAsGenerated:
		format = p.layout.tr.CommitViewGeneratedFile
	}
	return fmt.Sprintf(format, file.Added, file.Deleted)
}

// submoduleNote says which commits a submodule had and has.
func (p *commitViewPage) submoduleNote(file git_commands.ChangedFile) string {
	tr := p.layout.tr
	short := func(object string) string { return object[:min(commitViewShortObject, len(object))] }
	switch {
	case file.OldMode != git_commands.GitModeSubmodule:
		return fmt.Sprintf(tr.CommitViewSubmoduleAdded, short(file.NewObject))
	case file.NewMode != git_commands.GitModeSubmodule:
		return fmt.Sprintf(tr.CommitViewSubmoduleRemoved, short(file.OldObject))
	}
	return fmt.Sprintf(tr.CommitViewSubmoduleMoved, short(file.OldObject), short(file.NewObject))
}

// unchangedNote says what changed of a file whose content did not.
func (p *commitViewPage) unchangedNote(file git_commands.ChangedFile) string {
	tr := p.layout.tr
	switch {
	case file.OldMode == absentMode || file.NewMode == absentMode:
		return tr.CommitViewEmptyFile
	case file.OldMode != file.NewMode:
		return fmt.Sprintf(tr.CommitViewModeChanged, file.OldMode, file.NewMode)
	case file.Status == "C":
		return tr.CommitViewCopied
	}
	return tr.CommitViewRenamed
}

// noteWithoutReading returns the note of a file whose sides there is no need to read, or "".
func (p *commitViewPage) noteWithoutReading(file git_commands.ChangedFile) string {
	tr := p.layout.tr
	switch {
	case file.OldMode == git_commands.GitModeSubmodule || file.NewMode == git_commands.GitModeSubmodule:
		return p.submoduleNote(file)
	case file.OldMode == git_commands.GitModeSymlink || file.NewMode == git_commands.GitModeSymlink:
		return tr.CommitViewSymlink
	case file.Binary:
		return tr.CommitViewBinaryFile
	case file.OldObject == file.NewObject:
		return p.unchangedNote(file)
	}
	if note := p.foldedNote(file); note != "" {
		return note
	}
	// The rows' records can't state such a path.
	if !statablePath(file.Path) {
		return tr.CommitViewControlCharacters
	}
	return ""
}

// fileLines returns the lines under a file's heading, and the drawn rows when they are its diff.
func (p *commitViewPage) fileLines(file git_commands.ChangedFile) ([]string, *drawnRows) {
	note := func(text string) ([]string, *drawnRows) { return []string{p.layout.note(text)}, nil }
	if reason := p.noteWithoutReading(file); reason != "" {
		return note(reason)
	}

	// A side is named by its object, which is what the reader reads.
	task := &types.FileDiffTask{
		Path:    file.Path,
		Old:     types.FileRevision{Source: types.FileInCommit, Rev: file.OldObject, Path: file.OldPath},
		New:     types.FileRevision{Source: types.FileInCommit, Rev: file.NewObject, Path: file.Path},
		Reader:  stoppableReader{FileReader: &commitFileReader{page: p, file: file}, closed: &p.closed},
		Options: p.task.Options,
	}
	if file.OldMode == absentMode {
		task.Old.Source = types.FileAbsent
	}
	if file.NewMode == absentMode {
		task.New.Source = types.FileAbsent
	}

	sides, err := loadFileDiffSides(task)
	if err != nil {
		return p.layout.failure(err), nil
	}
	tr := p.layout.tr
	switch sides.reason {
	case noFallback:
	case fallbackNotRegular:
		return note(tr.CommitViewNotAFile)
	case fallbackTooLarge:
		return note(tr.CommitViewTooLarge)
	case fallbackFiltered:
		return note(tr.CommitViewFiltered)
	case fallbackBinary:
		return note(tr.CommitViewBinaryFile)
	case fallbackNoRows:
		return note(p.unchangedNote(file))
	}
	drawn := drawFileRows(file.Path, sides.old, sides.new, p.task.Options, p.appearance, p.layout.width, p.offset, p.escapes)
	return drawn.lines, &drawn
}

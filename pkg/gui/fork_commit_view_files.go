package gui

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/generics/set"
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

// askAboutFiles asks git for the attributes and the sizes of all the files, and for the targets of
// the links that are described by them, in one read.
func (p *commitViewPage) askAboutFiles() {
	var paths, objects, links []string
	seenPaths, seenObjects, seenLinks := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, file := range p.files {
		if linkTargetsShown(file) {
			for _, side := range []struct{ mode, object string }{{file.OldMode, file.OldObject}, {file.NewMode, file.NewObject}} {
				if side.mode == git_commands.GitModeSymlink && !seenLinks[side.object] {
					seenLinks[side.object] = true
					links = append(links, side.object)
				}
			}
		}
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
	p.linkTargets, p.linkTargetsErr = p.task.Source.ObjectContents(links)
	if p.task.Text != "" && p.task.Folder == nil {
		counted, err := p.task.Source.FilesWithTextChange(p.from, p.to, p.task.Text, p.task.Paths)
		if err != nil && p.report != nil {
			p.report(err)
		}
		p.counted = set.NewFromSlice(counted)
	}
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
	case file.OldMode == git_commands.GitModeRegular && file.NewMode == git_commands.GitModeExecutable:
		return tr.CommitViewMadeExecutable
	case file.OldMode == git_commands.GitModeExecutable && file.NewMode == git_commands.GitModeRegular:
		return tr.CommitViewNoLongerExecutable
	case file.OldMode != file.NewMode:
		return fmt.Sprintf(tr.CommitViewModeChanged, file.OldMode, file.NewMode)
	case file.Status == "C":
		return tr.CommitViewCopied
	}
	return tr.CommitViewRenamed
}

// linkTargetsShown reports whether a link of a commit's page is described by its target: a link that
// is added, deleted, or changed into another link. A link that replaces a file, or is replaced by
// one, is only noted as a link, and so is a link in the working tree, which git has no object for.
func linkTargetsShown(file git_commands.ChangedFile) bool {
	isLink := func(mode, object string) bool {
		return mode == git_commands.GitModeSymlink && strings.Trim(object, "0") != ""
	}
	oldIsLink, newIsLink := isLink(file.OldMode, file.OldObject), isLink(file.NewMode, file.NewObject)
	return (oldIsLink || newIsLink) && (oldIsLink || file.OldMode == absentMode) && (newIsLink || file.NewMode == absentMode)
}

// linkNote says where a link of a commit's page points: the target of a link that was added, deleted,
// or renamed with the same target, or how the target changed. The targets are those askAboutFiles
// read. A link whose target can't be read is noted as a link that is not shown.
func (p *commitViewPage) linkNote(file git_commands.ChangedFile) string {
	tr := p.layout.tr
	var oldTarget, newTarget string
	if file.OldMode != absentMode {
		target, ok := p.linkTarget(file.OldObject)
		if !ok {
			return tr.CommitViewSymlink
		}
		oldTarget = target
	}
	if file.NewMode != absentMode {
		target, ok := p.linkTarget(file.NewObject)
		if !ok {
			return tr.CommitViewSymlink
		}
		newTarget = target
	}
	switch {
	case file.OldMode == absentMode:
		return fmt.Sprintf(tr.CommitViewSymlinkTo, shownLinkTarget(newTarget))
	case file.NewMode == absentMode:
		return fmt.Sprintf(tr.CommitViewSymlinkTo, shownLinkTarget(oldTarget))
	case oldTarget == newTarget:
		return fmt.Sprintf(tr.CommitViewSymlinkTo, shownLinkTarget(newTarget))
	}
	return fmt.Sprintf(tr.CommitViewSymlinkChanged, shownLinkTarget(oldTarget), shownLinkTarget(newTarget))
}

// linkTarget returns the target of the link with the object, as read by askAboutFiles.
func (p *commitViewPage) linkTarget(object string) (string, bool) {
	if p.linkTargetsErr != nil {
		return "", false
	}
	target, ok := p.linkTargets[object]
	return target, ok
}

// commitViewTargetLength is how many characters of a link's target are shown.
const commitViewTargetLength = 200

// shownLinkTarget makes a link's target safe to show on one line, as a path is, and shortens it.
func shownLinkTarget(target string) string {
	runes := []rune(displayPath(target))
	if len(runes) > commitViewTargetLength {
		return string(runes[:commitViewTargetLength]) + "…"
	}
	return string(runes)
}

// noteWithoutReading returns the note of a file whose sides there is no need to read, or "". A folder's
// page has the notes of its files as they are listed (see types.CommitViewFiles).
func (p *commitViewPage) noteWithoutReading(file git_commands.ChangedFile) string {
	tr := p.layout.tr
	if note, ok := p.folderNote(file.Path); ok {
		return note
	}
	switch {
	case file.OldMode == git_commands.GitModeSubmodule || file.NewMode == git_commands.GitModeSubmodule:
		return p.submoduleNote(file)
	case file.OldMode == git_commands.GitModeSymlink || file.NewMode == git_commands.GitModeSymlink:
		return tr.CommitViewSymlink
	case file.Binary:
		return tr.CommitViewBinaryFile
	// A side with no file has zeros for its object, which is no sign of equal sides.
	case file.OldObject == file.NewObject && file.OldMode != absentMode && file.NewMode != absentMode:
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

// folderNote returns the note that a folder's page gives a file in place of its diff, if it has one.
func (p *commitViewPage) folderNote(path string) (string, bool) {
	if p.folder == nil {
		return "", false
	}
	note, ok := p.folder.Notes[path]
	return note, ok
}

// fileLines returns the lines under a file's heading, or the drawn rows when they are its diff.
func (p *commitViewPage) fileLines(file git_commands.ChangedFile) ([]string, *drawnRows) {
	note := func(text string) ([]string, *drawnRows) { return []string{p.layout.note(text)}, nil }
	if _, ok := p.folderNote(file.Path); !ok && linkTargetsShown(file) {
		return note(p.linkNote(file))
	}
	if reason := p.noteWithoutReading(file); reason != "" {
		return note(reason)
	}

	var task *types.FileDiffTask
	if p.folder != nil {
		// The sides are those the view of one file names, and the folder's reader reads them.
		sides := p.folder.Sides[file.Path]
		task = &types.FileDiffTask{
			Path:    file.Path,
			Old:     sides[0],
			New:     sides[1],
			Reader:  stoppableReader{FileReader: p.folder.Reader, closed: &p.closed},
			Options: p.task.Options,
		}
	} else {
		task = p.commitFileTask(file)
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
	case fallbackFiltered:
		return note(tr.CommitViewFiltered)
	case fallbackBinary:
		return note(tr.CommitViewBinaryFile)
	case fallbackNoRows:
		return note(p.unchangedNote(file))
	}
	drawn := drawFileRows(file.Path, sides.pair, p.task.Options, p.appearance, p.layout.width, p.offset, p.escapes, p.work)
	return nil, &drawn
}

// commitFileTask is the task that draws a file of a commit's page. A side is named by its object, which
// is what the reader reads.
func (p *commitViewPage) commitFileTask(file git_commands.ChangedFile) *types.FileDiffTask {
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
	return task
}

package controllers

import (
	"bytes"
	"io"
	"os"
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: the files that a folder's page of the built-in view lists (see fork_working_folder_page.go).
// The files are the Files panel's, in its order, with their identity from the model. What each
// changed in the comparison is what git's diff says of its path, except where git pairs a rename
// differently from the model: then git is asked about that file alone. Untracked files are in no
// git diff, so they are read here. Each file's sides are named as the view of one file names them
// (see workingFileSides), and their contents are read by the page's reader.

// absentMode is the mode of a side that has no file, as git's raw diff writes it.
const absentMode = "000000"

// zeroObject is the object of a side that git has no object for: a file on disk.
const zeroObject = "0000000000000000000000000000000000000000"

// folderGit is what the listing of a folder asks of git: the diff of a comparison, the commit of a
// submodule and which paths have a filter. The real one is gitOfFolder.
type folderGit interface {
	changes(comparison git_commands.WorkingFileComparison, headUnborn bool, paths []string) ([]git_commands.ChangedFile, error)
	revisionChanges(r git_commands.RevisionComparison, paths []string) ([]git_commands.ChangedFile, error)
	submoduleHead(path string) (string, error)
	filtered(paths []string) (map[string]bool, error)
}

// gitOfFolder is the folderGit of a repository.
type gitOfFolder struct {
	git *commands.GitCommand
}

func (g gitOfFolder) changes(comparison git_commands.WorkingFileComparison, headUnborn bool, paths []string) ([]git_commands.ChangedFile, error) {
	return g.git.WorkingTree.ChangedFilesOfComparison(comparison, headUnborn, paths)
}

func (g gitOfFolder) revisionChanges(r git_commands.RevisionComparison, paths []string) ([]git_commands.ChangedFile, error) {
	return g.git.WorkingTree.ChangedFilesOfRevisions(r, paths)
}

func (g gitOfFolder) submoduleHead(path string) (string, error) {
	return g.git.WorkingTree.SubmoduleHead(path)
}

func (g gitOfFolder) filtered(paths []string) (map[string]bool, error) {
	filtered, _, err := g.git.Commit.FileAttributes(paths)
	return filtered, err
}

// folderLister makes the listing of one folder's page.
type folderLister struct {
	git        folderGit
	reader     *fileSideReader
	tr         *i18n.TranslationSet
	comparison git_commands.WorkingFileComparison
	headUnborn bool
	// records are git's records of the comparison, by path, and sources the paths that git pairs as
	// the old side of a rename.
	records map[string]git_commands.ChangedFile
	sources map[string]bool
	// stats are the sides' stats that the records give, so that a side is not asked of git again.
	stats map[types.FileRevision]types.FileStat
}

// listWorkingFolder lists the files of a folder's page. files are the Files panel's files under the
// folder, in order, and paths are the pathspec that limits git's diff to them. The page's reader reads
// the sides from the working tree at reader's root. It runs on the render's goroutine.
func listWorkingFolder(git folderGit, reader *fileSideReader, tr *i18n.TranslationSet, files []models.File, paths []string, comparison git_commands.WorkingFileComparison, headUnborn bool, noChanges string) (types.CommitViewFiles, error) {
	l := &folderLister{
		git:        git,
		reader:     reader,
		tr:         tr,
		comparison: comparison,
		headUnborn: headUnborn,
		records:    map[string]git_commands.ChangedFile{},
		sources:    map[string]bool{},
		stats:      map[types.FileRevision]types.FileStat{},
	}
	changes, err := git.changes(comparison, headUnborn, paths)
	if err != nil {
		return types.CommitViewFiles{}, err
	}
	for _, change := range changes {
		if change.Status == "U" {
			continue
		}
		l.records[change.Path] = change
		if change.OldPath != change.Path {
			l.sources[change.OldPath] = true
		}
	}

	result := types.CommitViewFiles{Sides: map[string][2]types.FileRevision{}, Notes: map[string]string{}, NoChanges: noChanges}
	var listed []string
	for i := range files {
		entry, ok, err := l.entryOf(&files[i])
		if err != nil {
			return types.CommitViewFiles{}, err
		}
		if !ok {
			continue
		}
		result.Changed = append(result.Changed, entry.change)
		result.Sides[entry.change.Path] = entry.sides
		if entry.note != "" {
			result.Notes[entry.change.Path] = entry.note
		}
		listed = append(listed, entry.change.Path, entry.change.OldPath)
	}

	// The filters of the listed files are asked of git once, for the reader's HasFilter.
	filtered, err := git.filtered(listed)
	if err != nil {
		return types.CommitViewFiles{}, err
	}
	result.Reader = &folderFileReader{stats: l.stats, filtered: filtered, base: reader}
	return result, nil
}

// folderEntry is a file that the page lists.
type folderEntry struct {
	change git_commands.ChangedFile
	sides  [2]types.FileRevision
	// note is the line that stands for the file's diff, or "".
	note string
}

// entryOf returns the file's entry, and false when the file has no change in the comparison.
func (l *folderLister) entryOf(file *models.File) (folderEntry, bool, error) {
	switch {
	case file.HasMergeConflicts || file.HasInlineMergeConflicts:
		return l.conflicted(file), true, nil
	case file.IsNestedRepository():
		// Another repository is not in the index, so only the comparisons with the working tree list it.
		if l.comparison == git_commands.ComparisonCommittedStaged {
			return folderEntry{}, false, nil
		}
		return l.nestedRepository(file), true, nil
	}

	expected := file.Path
	if file.PreviousPath != "" {
		expected = file.PreviousPath
	}
	record, found := l.records[file.Path]
	if !found || record.OldPath != expected {
		if found || l.sources[file.Path] {
			// git pairs this file differently, or pairs it as the source of another one: ask about it alone.
			var err error
			record, found, err = l.recordOfFile(file, expected)
			if err != nil {
				return folderEntry{}, false, err
			}
			if !found {
				return folderEntry{}, false, nil
			}
		} else if !file.Tracked && l.comparison != git_commands.ComparisonCommittedStaged {
			return l.untracked(file)
		} else {
			return folderEntry{}, false, nil
		}
	}
	return l.changed(file, record), true, nil
}

// recordOfFile returns git's record of the file's path, when the comparison has the file alone, limited
// to its old and new paths, as the model pairs them.
func (l *folderLister) recordOfFile(file *models.File, expected string) (git_commands.ChangedFile, bool, error) {
	paths := []string{file.Path}
	if expected != file.Path {
		paths = append(paths, expected)
	}
	changes, err := l.git.changes(l.comparison, l.headUnborn, paths)
	if err != nil {
		return git_commands.ChangedFile{}, false, err
	}
	for _, change := range changes {
		if change.Path == file.Path && change.Status != "U" {
			return change, true, nil
		}
	}
	return git_commands.ChangedFile{}, false, nil
}

// changed is the entry of a file that git's record of the comparison describes.
func (l *folderLister) changed(file *models.File, record git_commands.ChangedFile) folderEntry {
	oldSide, newSide, _ := workingFileSides(file, l.comparison, l.headUnborn)
	if record.NewMode == git_commands.GitModeSubmodule && newSide.Source == types.FileInWorkingTree {
		// A submodule on disk is at the commit it has checked out; git gives no object for it.
		if head, err := l.git.submoduleHead(file.Path); err == nil {
			record.NewObject = head
		}
	}
	l.mapStat(oldSide, record.OldPath, record.OldMode, record.OldObject)
	l.mapStat(newSide, record.Path, record.NewMode, record.NewObject)

	entry := folderEntry{change: record, sides: [2]types.FileRevision{oldSide, newSide}}
	if record.OldMode == git_commands.GitModeSubmodule && record.NewMode == git_commands.GitModeSubmodule &&
		record.OldObject == record.NewObject {
		entry.note = l.tr.WorkingFolderSubmoduleDirty
	}
	return entry
}

// mapStat keeps the stat that a record gives of a side, when the side names the record's path. The
// sides of a rename that the index names differently are left to the reader.
func (l *folderLister) mapStat(side types.FileRevision, path string, mode string, object string) {
	if side.Source == types.FileInWorkingTree || side.Source == types.FileAbsent || side.Path != path {
		return
	}
	l.stats[side] = statOfRecord(mode, object)
}

// statOfRecord is the stat of a side that git's raw diff gives the mode and object of.
func statOfRecord(mode string, object string) types.FileStat {
	if mode == absentMode {
		return types.FileStat{}
	}
	return types.FileStat{Exists: true, Mode: mode, Object: object}
}

// untracked is the entry of a file that the index doesn't have. Its lines are counted here, as git
// has no diff of it.
func (l *folderLister) untracked(file *models.File) (folderEntry, bool, error) {
	oldSide, newSide, _ := workingFileSides(file, l.comparison, l.headUnborn)
	stat, err := l.reader.Stat(newSide)
	if err != nil {
		return folderEntry{}, false, err
	}
	if !stat.Exists {
		// Gone since git listed the files.
		return folderEntry{}, false, nil
	}
	change := git_commands.ChangedFile{
		Status: "?", Path: file.Path, OldPath: file.Path,
		OldMode: absentMode, NewMode: stat.Mode,
		OldObject: zeroObject, NewObject: zeroObject,
	}
	if stat.Mode == "100644" || stat.Mode == "100755" {
		change.Added, change.Binary, err = l.reader.countLines(newSide.Path)
		if err != nil {
			return folderEntry{}, false, err
		}
	}
	// Nothing in the index or HEAD has the file.
	if oldSide.Source != types.FileInWorkingTree && oldSide.Source != types.FileAbsent {
		l.stats[oldSide] = types.FileStat{}
	}
	return folderEntry{change: change, sides: [2]types.FileRevision{oldSide, newSide}}, true, nil
}

// conflicted is the entry of a file with conflicts. Git's records of it are left out, since the page
// doesn't show its contents.
func (l *folderLister) conflicted(file *models.File) folderEntry {
	oldSide, newSide, _ := workingFileSides(file, l.comparison, l.headUnborn)
	change := git_commands.ChangedFile{
		Status: "U", Path: file.Path, OldPath: file.Path,
		OldMode: absentMode, NewMode: absentMode,
		OldObject: zeroObject, NewObject: zeroObject,
	}
	return folderEntry{change: change, sides: [2]types.FileRevision{oldSide, newSide}, note: l.tr.WorkingFolderConflict}
}

// nestedRepository is the entry of a repository or a worktree inside the working tree, which is not
// read.
func (l *folderLister) nestedRepository(file *models.File) folderEntry {
	oldSide, newSide, _ := workingFileSides(file, l.comparison, l.headUnborn)
	change := git_commands.ChangedFile{
		Status: "?", Path: file.Path, OldPath: file.Path,
		OldMode: absentMode, NewMode: "040000",
		OldObject: zeroObject, NewObject: zeroObject,
	}
	note := l.tr.WorkingFolderNested
	if file.IsWorktree {
		note = l.tr.WorkingFolderWorktree
	}
	return folderEntry{change: change, sides: [2]types.FileRevision{oldSide, newSide}, note: note}
}

// countLines returns the number of lines of a working file, where a last line without its line break counts
// too, or that the file is binary. It keeps none of the file in memory, and reads only the start of a binary
// one, since any folder may have large untracked files.
func (self *fileSideReader) countLines(path string) (lines int, binary bool, err error) {
	file, err := os.Open(filepath.Join(self.worktreePath, path))
	if err != nil {
		return 0, false, err
	}
	defer file.Close()

	buffer := make([]byte, 64*1024)
	n, err := io.ReadFull(file, buffer)
	if utils.LooksBinary(string(buffer[:min(n, utils.BinaryDetectionSize)])) {
		return 0, true, nil
	}
	last := byte('\n')
	for n > 0 {
		lines += bytes.Count(buffer[:n], []byte{'\n'})
		last = buffer[n-1]
		if err != nil {
			break
		}
		n, err = io.ReadFull(file, buffer)
	}
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return 0, false, err
	}
	if last != '\n' {
		lines++
	}
	return lines, false, nil
}

// folderFileReader reads the sides of a folder's page. The stats that git's records give are kept
// from asking git again; the content of a side is read as the view of one file reads it.
type folderFileReader struct {
	stats    map[types.FileRevision]types.FileStat
	filtered map[string]bool
	base     *fileSideReader
}

func (r *folderFileReader) Stat(side types.FileRevision) (types.FileStat, error) {
	if stat, ok := r.stats[side]; ok {
		return stat, nil
	}
	return r.base.Stat(side)
}

func (r *folderFileReader) Read(side types.FileRevision, stat types.FileStat) (string, error) {
	return r.base.Read(side, stat)
}

func (r *folderFileReader) HasFilter(paths []string) (bool, error) {
	for _, path := range paths {
		if r.filtered[path] {
			return true, nil
		}
	}
	return false, nil
}

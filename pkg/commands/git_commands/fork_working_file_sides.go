package git_commands

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
)

// Fork: the built-in view of a working file compares two of its three versions: the one
// HEAD commits, the one the index stages and the one on disk (see fork_working_file_*.go in
// the gui packages). This file is git's side of that: the comparisons, the index's entry of
// a path, the content of a stored file in working-tree form, and git's own diff of a
// comparison, which the view shows when it can't draw the rows itself.

// WorkingFileComparison is one way of comparing the versions of a working file.
type WorkingFileComparison int

const (
	// ComparisonCommittedWorking compares HEAD with the file on disk: every change the file has.
	ComparisonCommittedWorking WorkingFileComparison = iota
	// ComparisonCommittedStaged compares HEAD with the index: the changes that are staged.
	ComparisonCommittedStaged
	// ComparisonStagedWorking compares the index with the file on disk: the unstaged changes.
	ComparisonStagedWorking
)

// workingFileComparisonCount is a plain number, so that it isn't a comparison itself.
const workingFileComparisonCount = int(ComparisonStagedWorking) + 1

// Next returns the comparison after this one, wrapping round after the last.
func (c WorkingFileComparison) Next() WorkingFileComparison {
	return WorkingFileComparison((int(c) + 1) % workingFileComparisonCount)
}

// Previous returns the comparison before this one, wrapping round before the first.
func (c WorkingFileComparison) Previous() WorkingFileComparison {
	return WorkingFileComparison((int(c) + workingFileComparisonCount - 1) % workingFileComparisonCount)
}

// IndexEntry returns what the index holds at path: its mode, its object and its size. It is
// the zero entry when the index has no path there. A conflicted path is an error: it has an
// entry for each version, and writing one entry over them would mark the conflict as resolved.
func (self *WorkingTreeCommands) IndexEntry(path string) (TreeEntry, error) {
	cmdArgs := NewGitCmd("--literal-pathspecs").
		Arg("ls-files", "--stage", "-z", "--", path).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return TreeEntry{}, err
	}

	entries, err := indexEntriesFromStageListing(output)
	if err != nil {
		return TreeEntry{}, err
	}
	for _, entry := range entries {
		if entry.Path != path {
			continue
		}
		if entry.Type == "blob" {
			entry.Size, err = self.blobSize(entry.Object)
			if err != nil {
				return TreeEntry{}, err
			}
		}
		return entry, nil
	}
	return TreeEntry{}, nil
}

// indexEntriesFromStageListing parses the output of ls-files --stage -z: a NUL-terminated record
// per entry, each of the form "<mode> SP <object> SP <stage> TAB <path>". A stage other than 0
// is a version of a conflicted path, which is an error (see IndexEntry).
func indexEntriesFromStageListing(output string) ([]TreeEntry, error) {
	records := strings.Split(output, "\x00")
	entries := make([]TreeEntry, 0, len(records))
	for _, record := range records {
		if record == "" {
			continue
		}
		meta, path, found := strings.Cut(record, "\t")
		fields := strings.Fields(meta)
		if !found || len(fields) != 3 {
			return nil, fmt.Errorf("malformed git index entry: %q", record)
		}
		if fields[2] != "0" {
			return nil, fmt.Errorf("%s has merge conflicts", path)
		}
		entries = append(entries, TreeEntry{
			Path:   path,
			Mode:   fields[0],
			Type:   typeOfMode(fields[0]),
			Object: fields[1],
			Size:   -1,
		})
	}
	return entries, nil
}

// typeOfMode names what an entry of the given mode is, in the words of TreeEntry.Type.
func typeOfMode(mode string) string {
	switch mode {
	case "040000":
		return "tree"
	case "160000":
		return "commit"
	default:
		return "blob"
	}
}

// blobSize returns the size of the blob with the given object name, in bytes.
func (self *WorkingTreeCommands) blobSize(object string) (int64, error) {
	cmdArgs := NewGitCmd("cat-file").Arg("-s", object).ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(strings.TrimSpace(output), 10, 64)
}

// FilteredBlob returns the content of the blob with the given object name, as the working
// tree has it at path: git's end-of-line conversion and the filters of the path's attributes
// are applied, so that the content compares with the file on disk.
func (self *WorkingTreeCommands) FilteredBlob(object string, path string) (string, error) {
	cmdArgs := NewGitCmd("cat-file").
		Arg("--filters", "--path="+path, object).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	return self.cmd.New(cmdArgs).DontLog().RunWithOutput()
}

// HasFilter reports whether git applies a filter to any of the paths. A filter may be slow or
// use the network, such as Git LFS, so a path that has one is shown with git's own diff.
func (self *WorkingTreeCommands) HasFilter(paths []string) (bool, error) {
	cmdArgs := NewGitCmd("check-attr").
		Arg("-z", "filter", "--").
		Arg(paths...).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return false, err
	}

	// The output is a triple per path and attribute: the path, the attribute and its value.
	fields := strings.Split(output, "\x00")
	for i := 2; i < len(fields); i += 3 {
		if value := fields[i]; value != "unspecified" && value != "unset" {
			return true, nil
		}
	}
	return false, nil
}

// ComparisonDiffCmdObj returns git's own coloured diff of a working file for the comparison.
// headUnborn says that HEAD has no commit yet, so the committed side is empty, and a file
// that is not tracked has no committed side either: both are shown as the file against
// nothing, which is how git shows an untracked file.
func (self *WorkingTreeCommands) ComparisonDiffCmdObj(
	node models.IFile, comparison WorkingFileComparison, headUnborn bool, mode DiffMode, paths []string,
) *oscommands.CmdObj {
	switch comparison {
	case ComparisonCommittedWorking:
		if headUnborn || !node.GetIsTracked() {
			return self.comparisonDiffCmdObj(mode, []string{"--no-index"}, append([]string{"/dev/null"}, paths...))
		}
		return self.comparisonDiffCmdObj(mode, []string{"HEAD"}, paths)
	case ComparisonCommittedStaged:
		return self.WorktreeFileDiffCmdObj(node, mode, true, paths)
	case ComparisonStagedWorking:
		return self.WorktreeFileDiffCmdObj(node, mode, false, paths)
	}
	panic("unknown working file comparison")
}

// comparisonDiffCmdObj returns git's diff with the given arguments before the paths.
func (self *WorkingTreeCommands) comparisonDiffCmdObj(mode DiffMode, args []string, paths []string) *oscommands.CmdObj {
	cmdArgs := NewGitCmd("diff").
		ParseableDiffPrefixes().
		AddCommonDiffArgs(self.diffRendererConfigManager, self.UserConfig(), mode).
		Arg("--submodule").
		Arg(fmt.Sprintf("--color=%s", mode.colorArg(self.diffRendererConfigManager))).
		Arg(args...).
		Arg("--").
		Arg(paths...).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	return self.cmd.New(cmdArgs).DontLog()
}

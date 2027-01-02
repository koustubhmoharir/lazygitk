package git_commands

import (
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
)

// Fork: what the built-in view's page of a commit is drawn from (see gui/fork_commit_view_task.go):
// the commit's header, the files changed between two trees, which of those files are filtered or generated, and their
// sizes and contents.
// Each is one git command, run on the render's goroutine.

// CommitHeader is what git says about one commit, beyond its diff.
type CommitHeader struct {
	Hash    string
	Parents []string

	AuthorName     string
	AuthorEmail    string
	AuthorTime     time.Time
	CommitterName  string
	CommitterEmail string
	CommitterTime  time.Time

	// Refs are the names that point at the commit, as git's %D writes them, or "".
	Refs    string
	Subject string
	Body    string
	Notes   string
}

// commitHeaderFields is the number of NUL-separated fields that commitHeaderFormat writes.
const commitHeaderFields = 12

// %ad and %cd are the dates in git's raw format, which CommitHeader asks for with --date=raw.
const commitHeaderFormat = "%H%x00%P%x00%an%x00%ae%x00%ad%x00%cn%x00%ce%x00%cd%x00%D%x00%s%x00%b%x00%N"

// CommitHeader returns the header of the commit that rev names.
func (self *CommitCommands) CommitHeader(rev string) (CommitHeader, error) {
	cmdArgs := NewGitCmd("log").
		Arg("-1", "--no-show-signature", "--decorate=short", "--encoding=UTF-8", "--date=raw").
		Arg("--format=" + commitHeaderFormat).
		Arg(rev).
		Arg("--").
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunForStdout()
	if err != nil {
		return CommitHeader{}, err
	}
	return parseCommitHeader(output)
}

func parseCommitHeader(output string) (CommitHeader, error) {
	fields := strings.SplitN(output, "\x00", commitHeaderFields)
	if len(fields) != commitHeaderFields {
		return CommitHeader{}, fmt.Errorf("unexpected commit header from git: %q", output)
	}
	authorTime, err := parseGitDate(fields[4])
	if err != nil {
		return CommitHeader{}, err
	}
	committerTime, err := parseGitDate(fields[7])
	if err != nil {
		return CommitHeader{}, err
	}
	return CommitHeader{
		Hash:           fields[0],
		Parents:        strings.Fields(fields[1]),
		AuthorName:     fields[2],
		AuthorEmail:    fields[3],
		AuthorTime:     authorTime,
		CommitterName:  fields[5],
		CommitterEmail: fields[6],
		CommitterTime:  committerTime,
		Refs:           fields[8],
		Subject:        fields[9],
		Body:           strings.TrimRight(fields[10], "\n"),
		Notes:          strings.TrimRight(fields[11], "\n"),
	}, nil
}

// parseGitDate parses a date in git's raw format: the seconds since the epoch, then the zone's
// offset as +hhmm or -hhmm. The time is in that zone, which is not the local one.
func parseGitDate(raw string) (time.Time, error) {
	seconds, offset, ok := strings.Cut(raw, " ")
	if !ok || len(offset) != 5 || (offset[0] != '+' && offset[0] != '-') {
		return time.Time{}, fmt.Errorf("unexpected date from git: %q", raw)
	}
	unix, err := strconv.ParseInt(seconds, 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("unexpected date from git: %q", raw)
	}
	// The offset is a signed number such as -330 for -0330, so its hours are its hundreds and its
	// minutes the rest; both truncate towards zero and keep the sign.
	hhmm, err := strconv.Atoi(offset)
	if err != nil {
		return time.Time{}, fmt.Errorf("unexpected date from git: %q", raw)
	}
	zone := (hhmm/100*60 + hhmm%100) * 60
	return time.Unix(unix, 0).In(time.FixedZone("", zone)), nil
}

// The modes of entries, as git's raw diff writes them.
const (
	GitModeRegular    = "100644"
	GitModeExecutable = "100755"
	GitModeSymlink    = "120000"
	GitModeSubmodule  = "160000"
)

// ChangedFile is one file that differs between two trees.
type ChangedFile struct {
	// Status is git's letter for the change: A, C, D, M, R or T.
	Status string
	Path   string
	// OldPath is the path before a rename or copy, and Path otherwise.
	OldPath string
	// OldMode and NewMode are git's modes; the side that has no file has 000000.
	OldMode, NewMode string
	// OldObject and NewObject are the full object names; a side without a file has zeros.
	OldObject, NewObject string
	// Added and Deleted are the numbers of lines, which a binary file has none of.
	Added, Deleted int
	Binary         bool
}

// ChangedFilesBetween returns the files that differ between the trees of from and to, limited to
// paths when there are any. Renames are detected, and whitespace ignored, as the diff
// is told to (see AddCommonDiffArgs, whose --unified would add a patch to this output).
func (self *CommitCommands) ChangedFilesBetween(from string, to string, paths []string) ([]ChangedFile, error) {
	cmdArgs := NewGitCmd("diff").
		Arg("--no-ext-diff", "--no-color", "--raw", "--numstat", "-z", "--no-abbrev").
		ArgIf(self.UserConfig().Git.IgnoreWhitespaceInDiffView, "--ignore-all-space").
		Arg(fmt.Sprintf("--find-renames=%d%%", self.UserConfig().Git.RenameSimilarityThreshold)).
		Arg(from, to).
		Arg("--").
		Arg(paths...).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	// Standard output alone, so that a warning of git's is not read as a record.
	output, _, err := self.cmd.New(cmdArgs).DontLog().RunWithOutputs()
	if err != nil {
		return nil, err
	}
	return parseChangedFiles(output)
}

// StashChangedFiles returns the files that a stash changed, as its page lists them: those between its first parent
// and the stash, then its untracked files. Git keeps the untracked files in the stash's third parent, and they are
// new files, which are marked ? as the Files panel marks them. The files of the stash's commit (see
// CommitFileLoader) do not have them.
func (self *CommitCommands) StashChangedFiles(stash string) ([]ChangedFile, error) {
	header, err := self.CommitHeader(stash)
	if err != nil {
		return nil, err
	}
	if len(header.Parents) == 0 {
		return nil, fmt.Errorf("stash %s has no parent commit", stash)
	}
	files, err := self.ChangedFilesBetween(header.Parents[0], header.Hash, nil)
	if err != nil || len(header.Parents) < 3 {
		return files, err
	}
	untracked, err := self.ChangedFilesBetween(models.EmptyTreeCommitHash, header.Parents[2], nil)
	if err != nil {
		return nil, err
	}
	for i := range untracked {
		untracked[i].Status = "?"
	}
	return append(files, untracked...), nil
}

// recordStart matches the line a record of the raw or numstat output starts on.
var recordStart = regexp.MustCompile(`(?m)^(:[0-7]{6} |(\d+|-)\t(\d+|-)\t)`)

// withoutPatchHeaders returns token without the patch headers git may have written ahead of a
// record.
func withoutPatchHeaders(token string) string {
	if !strings.HasPrefix(token, "diff --git ") {
		return token
	}
	if at := recordStart.FindStringIndex(token); at != nil {
		return token[at[0]:]
	}
	return ""
}

// parseChangedFiles parses the output of --raw --numstat -z: a raw record per file, each a header
// starting with ':' followed by one path, or two for a rename or copy, then a numstat record per
// file. With --ignore-all-space git also writes patch headers ahead of the raw record of a renamed
// file or a changed mode, which are skipped.
func parseChangedFiles(output string) ([]ChangedFile, error) {
	tokens := strings.Split(strings.TrimSuffix(output, "\x00"), "\x00")
	files := []ChangedFile{}
	byPath := map[string]int{}
	malformed := func() error { return fmt.Errorf("unexpected diff output from git: %q", output) }
	for i := 0; i < len(tokens); i++ {
		token := withoutPatchHeaders(tokens[i])
		if strings.HasPrefix(token, ":") {
			fields := strings.Fields(token[1:])
			if len(fields) != 5 || i+1 >= len(tokens) {
				return nil, malformed()
			}
			file := ChangedFile{
				OldMode: fields[0], NewMode: fields[1],
				OldObject: fields[2], NewObject: fields[3],
				Status: fields[4][:1],
			}
			i++
			file.OldPath, file.Path = tokens[i], tokens[i]
			if file.Status == "R" || file.Status == "C" {
				if i+1 >= len(tokens) {
					return nil, malformed()
				}
				i++
				file.Path = tokens[i]
			}
			byPath[file.Path] = len(files)
			files = append(files, file)
			continue
		}

		counts := strings.SplitN(token, "\t", 3)
		if len(counts) != 3 {
			// No output at all, or patch headers that no record follows.
			if token == "" {
				continue
			}
			return nil, malformed()
		}
		filePath := counts[2]
		if filePath == "" {
			// A rename or copy states its two paths in the next two tokens.
			if i+2 >= len(tokens) {
				return nil, malformed()
			}
			i += 2
			filePath = tokens[i]
		}
		index, ok := byPath[filePath]
		if !ok {
			return nil, malformed()
		}
		if counts[0] == "-" {
			files[index].Binary = true
			continue
		}
		added, addedErr := strconv.Atoi(counts[0])
		deleted, deletedErr := strconv.Atoi(counts[1])
		if addedErr != nil || deletedErr != nil {
			return nil, malformed()
		}
		files[index].Added, files[index].Deleted = added, deleted
	}
	return files, nil
}

// FileAttributes returns which of the paths have a filter and which the linguist-generated
// attribute marks as generated, asking git once for all of them.
func (self *CommitCommands) FileAttributes(paths []string) (filtered map[string]bool, generated map[string]bool, err error) {
	filtered, generated = map[string]bool{}, map[string]bool{}
	if len(paths) == 0 {
		return filtered, generated, nil
	}
	cmdArgs := NewGitCmd("check-attr").
		Arg("-z", "--stdin", "filter", "linguist-generated").
		Dir(self.repoPaths.WorktreePath()).
		ToArgv()

	output, _, err := self.cmd.New(cmdArgs).DontLog().SetStdin(strings.Join(paths, "\x00") + "\x00").RunWithOutputs()
	if err != nil {
		return nil, nil, err
	}

	// The output is a triple per path and attribute: the path, the attribute and its value.
	fields := strings.Split(output, "\x00")
	for i := 0; i+2 < len(fields); i += 3 {
		path, attribute, value := fields[i], fields[i+1], fields[i+2]
		switch {
		case attribute == "filter" && value != "unspecified" && value != "unset":
			filtered[path] = true
		case attribute == "linguist-generated" && (value == "set" || value == "true"):
			generated[path] = true
		}
	}
	return filtered, generated, nil
}

// ObjectSizes returns the size of each object that the repository has, asking git once for all of
// them.
func (self *CommitCommands) ObjectSizes(objects []string) (map[string]int64, error) {
	sizes := map[string]int64{}
	if len(objects) == 0 {
		return sizes, nil
	}
	output, err := self.catFile("--batch-check", objects)
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(output, "\n") {
		// "<object> <type> <size>", or "<object> missing".
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		size, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("unexpected cat-file output from git: %q", line)
		}
		sizes[fields[0]] = size
	}
	return sizes, nil
}

// ObjectContents returns the bytes of the objects, as git stores them, asking git once for all of
// them.
func (self *CommitCommands) ObjectContents(objects []string) (map[string]string, error) {
	contents := map[string]string{}
	if len(objects) == 0 {
		return contents, nil
	}
	output, err := self.catFile("--batch", objects)
	if err != nil {
		return nil, err
	}
	// Each object is a line "<object> <type> <size>", that many bytes, which may be any, and a
	// newline; a missing object is the line "<object> missing".
	for output != "" {
		header, rest, _ := strings.Cut(output, "\n")
		fields := strings.Fields(header)
		if len(fields) == 2 && fields[1] == "missing" {
			return nil, fmt.Errorf("object %s is missing", fields[0])
		}
		if len(fields) != 3 {
			return nil, fmt.Errorf("unexpected cat-file output from git: %q", header)
		}
		size, err := strconv.Atoi(fields[2])
		if err != nil || size < 0 || size >= len(rest) || rest[size] != '\n' {
			return nil, fmt.Errorf("unexpected cat-file output from git: %q", header)
		}
		contents[fields[0]] = rest[:size]
		output = rest[size+1:]
	}
	return contents, nil
}

// catFile runs cat-file in one of its batch modes over the objects.
func (self *CommitCommands) catFile(mode string, objects []string) (string, error) {
	cmdArgs := NewGitCmd("cat-file").
		Arg(mode).
		Dir(self.repoPaths.WorktreePath()).
		ToArgv()

	// Standard output alone: a warning on standard error is no part of an object.
	output, _, err := self.cmd.New(cmdArgs).DontLog().SetStdin(strings.Join(objects, "\n") + "\n").RunWithOutputs()
	return output, err
}

// MaxUnfoldedChangedLines is the most changed lines a file may have and still be drawn in a
// commit's page.
const MaxUnfoldedChangedLines = 1000

// lockFileNames are files that a tool writes to record what it resolved.
var lockFileNames = map[string]bool{
	"Cargo.lock":          true,
	"Gemfile.lock":        true,
	"Pipfile.lock":        true,
	"Podfile.lock":        true,
	"bun.lock":            true,
	"composer.lock":       true,
	"flake.lock":          true,
	"go.sum":              true,
	"mix.lock":            true,
	"npm-shrinkwrap.json": true,
	"package-lock.json":   true,
	"packages.lock.json":  true,
	"pnpm-lock.yaml":      true,
	"poetry.lock":         true,
	"pubspec.lock":        true,
	"uv.lock":             true,
	"yarn.lock":           true,
}

// FoldReason says why a commit's page shows no diff of a file, only its counts.
type FoldReason int

const (
	NotFolded FoldReason = iota
	FoldedAsLarge
	FoldedAsLockFile
	FoldedAsGenerated
)

// FoldReasonOf returns why the file is folded. generated says that it has the linguist-generated
// attribute.
func FoldReasonOf(file ChangedFile, generated bool) FoldReason {
	switch {
	case generated:
		return FoldedAsGenerated
	case lockFileNames[path.Base(file.Path)]:
		return FoldedAsLockFile
	case file.Added+file.Deleted > MaxUnfoldedChangedLines:
		return FoldedAsLarge
	}
	return NotFolded
}

package git_commands

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

const (
	blameHashA    = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	blameHashB    = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	blameZeroHash = "0000000000000000000000000000000000000000"
)

// blameEntry returns the lines of one entry of git's output: its header, its key-value lines, and
// its line of text after a tab.
func blameEntry(header string, text string, keyValues ...string) []string {
	return append(append([]string{header}, keyValues...), "\t"+text)
}

// blameOutput joins entries into git's output, which ends every line with a newline.
func blameOutput(entries ...[]string) string {
	var lines []string
	for _, entry := range entries {
		lines = append(lines, entry...)
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// annDetails returns the details that git gives the first run of a commit by Ann, followed by
// the given key-value lines.
func annDetails(more ...string) []string {
	return append([]string{
		"author Ann",
		"author-mail <ann@x.invalid>",
		"author-time 1700000000",
		"author-tz +0200",
		"committer Ann",
		"committer-mail <ann@x.invalid>",
		"committer-time 1700000000",
		"committer-tz +0200",
		"summary first",
		"boundary",
	}, more...)
}

// annCommit is what parseBlame gives for commit A, whose details are annDetails.
func annCommit(previous map[string]BlamePrevious) BlameCommit {
	return BlameCommit{
		Hash:           blameHashA,
		AuthorName:     "Ann",
		AuthorMail:     "ann@x.invalid",
		AuthorTime:     1700000000,
		AuthorTimezone: "+0200",
		Summary:        "first",
		Boundary:       true,
		Previous:       previous,
	}
}

// lineEntry returns the entry of one line in --line-porcelain output: a header, the details that
// every line gives, the filename and the given key-value lines, and the line itself.
func lineEntry(header string, text string, path string, more ...string) []string {
	return blameEntry(header, text, annDetails(append([]string{"filename " + path}, more...)...)...)
}

func TestParseBlame(t *testing.T) {
	type scenario struct {
		name    string
		output  string
		want    BlameResult
		wantErr string
	}

	noCommits := map[string]BlameCommit{}

	scenarios := []scenario{
		{
			name:   "no output is an empty file, with no lines",
			output: "",
			want:   BlameResult{Commits: noCommits},
		},
		{
			name: "a run of lines gives its commit once, and each line its number",
			output: blameOutput(
				lineEntry(blameHashA+" 1 1 3", "one", "f.txt"),
				lineEntry(blameHashA+" 2 2", "two", "f.txt"),
				lineEntry(blameHashA+" 3 3", "three", "f.txt"),
			),
			want: BlameResult{
				Lines: []BlameLine{
					{CommitHash: blameHashA, Path: "f.txt", Number: 1, Text: "one"},
					{CommitHash: blameHashA, Path: "f.txt", Number: 2, Text: "two"},
					{CommitHash: blameHashA, Path: "f.txt", Number: 3, Text: "three"},
				},
				Commits: map[string]BlameCommit{blameHashA: annCommit(map[string]BlamePrevious{})},
			},
		},
		{
			name: "a line's own path and previous version, which differ between the lines of a commit",
			output: blameOutput(
				lineEntry(blameHashA+" 1 1 1", "one", "new.txt", "previous "+blameHashB+" old.txt"),
				lineEntry(blameHashA+" 2 2 1", "two", "old.txt", "previous "+blameHashB+" old.txt"),
			),
			want: BlameResult{
				Lines: []BlameLine{
					{CommitHash: blameHashA, Path: "new.txt", Number: 1, Text: "one"},
					{CommitHash: blameHashA, Path: "old.txt", Number: 2, Text: "two"},
				},
				Commits: map[string]BlameCommit{blameHashA: annCommit(map[string]BlamePrevious{
					"new.txt": {Hash: blameHashB, Path: "old.txt"},
					"old.txt": {Hash: blameHashB, Path: "old.txt"},
				})},
			},
		},
		{
			name: "uncommitted lines are marked, and their zero hash is not a commit",
			output: blameOutput(
				lineEntry(blameZeroHash+" 1 1 2", "changed", "f.txt", "previous "+blameHashA+" f.txt"),
				lineEntry(blameZeroHash+" 2 2", "changed too", "f.txt"),
			),
			want: BlameResult{
				Lines: []BlameLine{
					{Uncommitted: true, Path: "f.txt", Number: 1, Text: "changed", Previous: &BlamePrevious{Hash: blameHashA, Path: "f.txt"}},
					{Uncommitted: true, Path: "f.txt", Number: 2, Text: "changed too"},
				},
				Commits: noCommits,
			},
		},
		{
			name: "empty lines, lines that look like headers and CRLF endings keep their text",
			output: blameOutput(
				lineEntry(blameHashA+" 1 1 6", "", "f.txt"),
				lineEntry(blameHashA+" 2 2", "author Bob", "f.txt"),
				lineEntry(blameHashA+" 3 3", "filename x", "f.txt"),
				lineEntry(blameHashA+" 4 4", blameHashB+" 1 1 1", "f.txt"),
				lineEntry(blameHashA+" 5 5", "one\r", "f.txt"),
				lineEntry(blameHashA+" 6 6", "\r", "f.txt"),
			),
			want: BlameResult{
				Lines: []BlameLine{
					{CommitHash: blameHashA, Path: "f.txt", Number: 1, Text: ""},
					{CommitHash: blameHashA, Path: "f.txt", Number: 2, Text: "author Bob"},
					{CommitHash: blameHashA, Path: "f.txt", Number: 3, Text: "filename x"},
					{CommitHash: blameHashA, Path: "f.txt", Number: 4, Text: blameHashB + " 1 1 1"},
					{CommitHash: blameHashA, Path: "f.txt", Number: 5, Text: "one"},
					{CommitHash: blameHashA, Path: "f.txt", Number: 6, Text: ""},
				},
				Commits: map[string]BlameCommit{blameHashA: annCommit(map[string]BlamePrevious{})},
			},
		},
		{
			name: "a quoted path is unquoted, and a path with spaces is kept",
			output: blameOutput(
				lineEntry(blameHashA+" 1 1 1", "one", `"caf\303\251\t\"q\".txt"`,
					`previous `+blameHashB+` "caf\303\251\t\"q\".txt"`),
				lineEntry(blameHashA+" 2 2 1", "two", "a b.txt", "previous "+blameHashB+" a b.txt"),
			),
			want: BlameResult{
				Lines: []BlameLine{
					{CommitHash: blameHashA, Path: "caf\u00e9\t\"q\".txt", Number: 1, Text: "one"},
					{CommitHash: blameHashA, Path: "a b.txt", Number: 2, Text: "two"},
				},
				Commits: map[string]BlameCommit{blameHashA: annCommit(map[string]BlamePrevious{
					"caf\u00e9\t\"q\".txt": {Hash: blameHashB, Path: "caf\u00e9\t\"q\".txt"},
					"a b.txt":              {Hash: blameHashB, Path: "a b.txt"},
				})},
			},
		},
		{
			name:    "output that does not end with a newline was cut",
			output:  blameHashA + " 1 1 1\nfilename f.txt\n\tone",
			wantErr: "does not end with a newline",
		},
		{
			name:    "a header with too few fields",
			output:  blameOutput([]string{blameHashA + " 1"}),
			wantErr: "has 2 fields",
		},
		{
			name:    "a header whose first field is not a hash",
			output:  blameOutput(lineEntry("zz"+blameHashA[2:]+" 1 1 1", "one", "f.txt")),
			wantErr: "has no commit hash",
		},
		{
			name:    "a hash in upper case is not a hash",
			output:  blameOutput(lineEntry(strings.ToUpper(blameHashA)+" 1 1 1", "one", "f.txt")),
			wantErr: "has no commit hash",
		},
		{
			name:    "a line number that is not a number",
			output:  blameOutput(lineEntry(blameHashA+" x 1 1", "one", "f.txt")),
			wantErr: "is not a line number",
		},
		{
			name:    "a run of zero lines",
			output:  blameOutput(lineEntry(blameHashA+" 1 1 0", "one", "f.txt")),
			wantErr: "is not a line number",
		},
		{
			name:    "a line that is not the next line of the blamed version",
			output:  blameOutput(lineEntry(blameHashA+" 1 2 1", "one", "f.txt")),
			wantErr: "is listed as line 2",
		},
		{
			name:    "a line that continues a run which is not there",
			output:  blameOutput(blameEntry(blameHashA+" 1 1", "one")),
			wantErr: "continues a run that is not there",
		},
		{
			name: "a run that starts before the previous run has all its lines",
			output: blameOutput(
				lineEntry(blameHashA+" 1 1 2", "one", "f.txt"),
				lineEntry(blameHashA+" 2 2 1", "two", "f.txt"),
			),
			wantErr: "ends before its last line",
		},
		{
			name: "a run cut short at the end of the output",
			output: blameOutput(
				lineEntry(blameHashA+" 1 1 2", "one", "f.txt"),
				[]string{blameHashA + " 2 2", "filename f.txt"},
			),
			wantErr: "has no line",
		},
		{
			name: "a continuation line of another commit",
			output: blameOutput(
				lineEntry(blameHashA+" 1 1 2", "one", "f.txt"),
				lineEntry(blameHashB+" 2 2", "two", "f.txt"),
			),
			wantErr: "does not continue the run",
		},
		{
			name: "a continuation line that is out of order in its commit's version",
			output: blameOutput(
				lineEntry(blameHashA+" 1 1 2", "one", "f.txt"),
				lineEntry(blameHashA+" 5 2", "two", "f.txt"),
			),
			wantErr: "does not continue the run",
		},
		{
			name: "a line whose commit's details differ from those of its commit's other lines",
			output: blameOutput(
				lineEntry(blameHashA+" 1 1 2", "one", "f.txt"),
				blameEntry(blameHashA+" 2 2", "two",
					"author Bob", "author-mail <bob@x.invalid>", "author-time 1700000000", "author-tz +0200",
					"summary first", "boundary", "filename f.txt"),
			),
			wantErr: "has different details on two lines",
		},
		{
			name:    "a key given twice",
			output:  blameOutput(blameEntry(blameHashA+" 1 1 1", "one", "author Ann", "author Bob", "filename f.txt")),
			wantErr: `the key "author" is given twice`,
		},
		{
			name:    "a line with no filename",
			output:  blameOutput(blameEntry(blameHashA+" 1 1 1", "one", annDetails()...)),
			wantErr: "has no filename",
		},
		{
			name:    "a line with no details of its commit",
			output:  blameOutput(blameEntry(blameHashA+" 1 1 1", "one", "filename f.txt")),
			wantErr: "has no details",
		},
		{
			name:    "a boundary given without the commit's details",
			output:  blameOutput(blameEntry(blameHashA+" 1 1 1", "one", "boundary", "filename f.txt")),
			wantErr: "has no details",
		},
		{
			name: "details without a summary",
			output: blameOutput(blameEntry(blameHashA+" 1 1 1", "one",
				"author Ann", "author-mail <ann@x.invalid>", "author-time 1700000000", "author-tz +0200",
				"filename f.txt")),
			wantErr: "has no summary",
		},
		{
			name: "an author's mail without angle brackets",
			output: blameOutput(blameEntry(blameHashA+" 1 1 1", "one",
				"author Ann", "author-mail ann@x.invalid", "author-time 1700000000", "author-tz +0200",
				"summary s", "filename f.txt")),
			wantErr: "has no angle brackets",
		},
		{
			name: "an author's time that is not a number",
			output: blameOutput(blameEntry(blameHashA+" 1 1 1", "one",
				"author Ann", "author-mail <ann@x.invalid>", "author-time soon", "author-tz +0200",
				"summary s", "filename f.txt")),
			wantErr: "is not a number",
		},
		{
			name: "an author's zone that is not of the form +0000",
			output: blameOutput(blameEntry(blameHashA+" 1 1 1", "one",
				"author Ann", "author-mail <ann@x.invalid>", "author-time 1700000000", "author-tz 0200",
				"summary s", "filename f.txt")),
			wantErr: "is not of the form",
		},
		{
			name:    "a previous version with no commit",
			output:  blameOutput(lineEntry(blameHashA+" 1 1 1", "one", "f.txt", "previous old.txt")),
			wantErr: "has no commit",
		},
		{
			name:    "a quoted path that is not closed",
			output:  blameOutput(lineEntry(blameHashA+" 1 1 1", "one", `"f.txt`)),
			wantErr: "is not quoted correctly",
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			got, err := parseBlame(s.output)
			if s.wantErr != "" {
				assert.ErrorContains(t, err, s.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, s.want, got)
		})
	}
}

// blameTestCommands returns the blame commands of the repository at root.
func blameTestCommands(t *testing.T, root string) *BlameCommands {
	t.Helper()
	osCommand := oscommands.NewDummyOSCommand()
	gitCommon := NewGitCommon(common.NewDummyCommon(), nil, rootedTestBuilder{inner: osCommand.Cmd, root: root}, osCommand, MockRepoPaths(root), nil, nil)
	return NewBlameCommands(gitCommon)
}

// blameRepo returns a repository with autocrlf off, so that a test's line endings are the ones
// it writes, whatever the machine's configuration.
func blameRepo(t *testing.T) string {
	t.Helper()
	root := saveTestRepo(t)
	gitTest(t, root, "config", "core.autocrlf", "false")
	return root
}

// commitAs commits everything in the repository as the author with the given name, and returns
// the new commit's hash.
func commitAs(t *testing.T, root string, author string, message string) string {
	t.Helper()
	gitTest(t, root, "add", "-A")
	gitTest(t, root, "-c", "user.name="+author, "-c", "user.email="+strings.ToLower(author)+"@x.invalid", "commit", "-qm", message)
	return gitTest(t, root, "rev-parse", "HEAD")
}

// blameTexts returns the text of each line of a blame result.
func blameTexts(result BlameResult) []string {
	texts := make([]string, len(result.Lines))
	for i, line := range result.Lines {
		texts[i] = line.Text
	}
	return texts
}

// blameHashes returns the commit that each line of a blame result comes from.
func blameHashes(result BlameResult) []string {
	hashes := make([]string, len(result.Lines))
	for i, line := range result.Lines {
		hashes[i] = line.CommitHash
	}
	return hashes
}

func TestBlameWorkingFileAcrossCommits(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\ntwo\nthree\n"), 0o644)
	first := commitAs(t, root, "Ann", "first")
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\nTWO\nthree\n"), 0o644)
	second := commitAs(t, root, "Ben", "second")
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\nTWO\nthree\nfour\n"), 0o644)
	third := commitAs(t, root, "Cat", "third")
	commands := blameTestCommands(t, root)

	result, err := commands.BlameWorkingFile("f.txt", BlameOptions{})

	assert.NoError(t, err)
	assert.Equal(t, []string{"one", "TWO", "three", "four"}, blameTexts(result))
	assert.Equal(t, []string{first, second, first, third}, blameHashes(result))
	assert.Equal(t, "Ben", result.Commits[second].AuthorName)
	assert.Equal(t, "ben@x.invalid", result.Commits[second].AuthorMail)
	assert.Equal(t, "second", result.Commits[second].Summary)
	assert.Equal(t, "Cat", result.Commits[third].AuthorName)
	assert.Equal(t, map[string]BlamePrevious{"f.txt": {Hash: first, Path: "f.txt"}}, result.Commits[second].Previous)
	assert.True(t, result.Commits[first].Boundary, "a root commit is a boundary")
	assert.Empty(t, result.Commits[first].Previous, "the root commit added the file")

	// The author's time and zone are the ones git wrote: the zone is the last five characters of
	// the date that git shows with its own offset.
	authorTime := gitTest(t, root, "log", "-1", "--format=%at", second)
	assert.Equal(t, authorTime, strconv.FormatInt(result.Commits[second].AuthorTime, 10))
	authorDate := gitTest(t, root, "log", "-1", "--format=%ai", second)
	assert.Equal(t, authorDate[len(authorDate)-5:], result.Commits[second].AuthorTimezone)
}

func TestBlameAtCommitReadsThatVersion(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\ntwo\n"), 0o644)
	first := commitAs(t, root, "Ann", "first")
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\ntwo\nthree\n"), 0o644)
	commitAs(t, root, "Ben", "second")
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\ntwo\nthree\nfour\n"), 0o644)
	commands := blameTestCommands(t, root)

	result, err := commands.BlameAtCommit("f.txt", first, BlameOptions{})

	assert.NoError(t, err)
	assert.Equal(t, []string{"one", "two"}, blameTexts(result), "the version at the first commit, not the file on disk")
	assert.Equal(t, []string{first, first}, blameHashes(result))
}

// git marks the lines of a commit that the user's settings leave out of the blame with a key that
// has no value, which must not make the file unreadable.
func TestBlameWithIgnoredRevisionsMarked(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\ntwo\n"), 0o644)
	first := commitAs(t, root, "Ann", "first")
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("ONE\ntwo\n"), 0o644)
	ignored := commitAs(t, root, "Ben", "capitals")
	writeTestFile(t, filepath.Join(root, "ignored-revs"), []byte(ignored+"\n"), 0o644)
	gitTest(t, root, "config", "blame.ignoreRevsFile", "ignored-revs")
	gitTest(t, root, "config", "blame.markIgnoredLines", "true")
	gitTest(t, root, "config", "blame.markUnblamableLines", "true")

	result, err := blameTestCommands(t, root).BlameWorkingFile("f.txt", BlameOptions{})

	assert.NoError(t, err)
	assert.Equal(t, []string{first, first}, blameHashes(result))
	assert.Equal(t, []string{"ONE", "two"}, blameTexts(result))
}

func TestBlameOfDeletedFileAtCommit(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "gone.txt"), []byte("kept\n"), 0o644)
	commit := commitAs(t, root, "Ann", "add")
	assert.NoError(t, os.Remove(filepath.Join(root, "gone.txt")))
	commands := blameTestCommands(t, root)

	result, err := commands.BlameAtCommit("gone.txt", commit, BlameOptions{})

	assert.NoError(t, err)
	assert.Equal(t, []string{"kept"}, blameTexts(result))
	_, err = commands.BlameWorkingFile("gone.txt", BlameOptions{})
	assert.ErrorContains(t, err, "Cannot lstat 'gone.txt'")
}

func TestBlameRenameGivesTheOldPath(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "old.txt"), []byte("a\nb\nc\n"), 0o644)
	first := commitAs(t, root, "Ann", "first")
	gitTest(t, root, "mv", "old.txt", "new.txt")
	writeTestFile(t, filepath.Join(root, "new.txt"), []byte("a\nB\nc\n"), 0o644)
	second := commitAs(t, root, "Ben", "rename and edit")
	commands := blameTestCommands(t, root)

	result, err := commands.BlameWorkingFile("new.txt", BlameOptions{})

	assert.NoError(t, err)
	assert.Equal(t, []BlameLine{
		{CommitHash: first, Path: "old.txt", Number: 1, Text: "a"},
		{CommitHash: second, Path: "new.txt", Number: 2, Text: "B"},
		{CommitHash: first, Path: "old.txt", Number: 3, Text: "c"},
	}, result.Lines)
	assert.Equal(t, map[string]BlamePrevious{"new.txt": {Hash: first, Path: "old.txt"}}, result.Commits[second].Previous)
}

func TestBlameIgnoreWhitespaceHidesIndentationChanges(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\ntwo\nthree\n"), 0o644)
	first := commitAs(t, root, "Ann", "first")
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\n    two\nthree\n"), 0o644)
	indent := commitAs(t, root, "Ben", "indent")
	commands := blameTestCommands(t, root)

	plain, err := commands.BlameWorkingFile("f.txt", BlameOptions{})
	assert.NoError(t, err)
	ignoring, err := commands.BlameWorkingFile("f.txt", BlameOptions{IgnoreWhitespace: true})
	assert.NoError(t, err)

	assert.Equal(t, []string{first, indent, first}, blameHashes(plain))
	assert.Equal(t, []string{first, first, first}, blameHashes(ignoring))
	assert.Equal(t, "    two", blameTexts(plain)[1], "the text keeps its indentation")
}

// movedLines are eight lines long enough for git to see that a block of them has moved.
var movedLines = []string{
	"alpha line one carries a distinctive phrase, 4f1c",
	"alpha line two carries a distinctive phrase, 8a2e",
	"alpha line three carries a distinctive phrase, 0d9b",
	"alpha line four carries a distinctive phrase, c63f",
	"beta line five keeps its own distinctive wording, 27aa",
	"beta line six keeps its own distinctive wording, e5d0",
	"beta line seven keeps its own distinctive wording, 91b4",
	"beta line eight keeps its own distinctive wording, 6c3d",
}

func TestBlameMovedLinesKeepTheirCommit(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte(strings.Join(movedLines, "\n")+"\n"), 0o644)
	first := commitAs(t, root, "Ann", "first")
	moved := append(append([]string{}, movedLines[4:]...), movedLines[:4]...)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte(strings.Join(moved, "\n")+"\n"), 0o644)
	second := commitAs(t, root, "Ben", "move the first four lines to the end")
	commands := blameTestCommands(t, root)

	plain, err := commands.BlameWorkingFile("f.txt", BlameOptions{})
	assert.NoError(t, err)
	detected, err := commands.BlameWorkingFile("f.txt", BlameOptions{DetectMoves: true})
	assert.NoError(t, err)

	// The file now starts with the lines that were fifth in the first commit's version.
	assert.Equal(t, []string{first, first, first, first, second, second, second, second}, blameHashes(plain))
	assert.Equal(t, []string{first, first, first, first, first, first, first, first}, blameHashes(detected), "with -M the moved lines keep their commit")
	assert.Equal(t, []int{5, 6, 7, 8, 1, 2, 3, 4}, []int{
		detected.Lines[0].Number, detected.Lines[1].Number, detected.Lines[2].Number, detected.Lines[3].Number,
		detected.Lines[4].Number, detected.Lines[5].Number, detected.Lines[6].Number, detected.Lines[7].Number,
	}, "and their numbers in the first commit's version")
}

func TestBlameCopiedLinesFromAnotherFile(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "a.txt"), []byte(strings.Join(movedLines[:4], "\n")+"\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "b.txt"), []byte(strings.Join(movedLines[4:], "\n")+"\n"), 0o644)
	original := commitAs(t, root, "Ann", "first")
	// The commit that copies lines also changes both files they are copied from, which is what
	// git needs to see a copy.
	writeTestFile(t, filepath.Join(root, "a.txt"), []byte(strings.Join(movedLines[:4], "\n")+"\nmore a\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "b.txt"), []byte(strings.Join(movedLines[4:], "\n")+"\nmore b\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "x.txt"), []byte(strings.Join(movedLines, "\n")+"\n"), 0o644)
	commitAs(t, root, "Ben", "copy lines into x")
	commands := blameTestCommands(t, root)

	result, err := commands.BlameWorkingFile("x.txt", BlameOptions{DetectMoves: true})

	assert.NoError(t, err)
	assert.Equal(t, []string{original, original, original, original, original, original, original, original}, blameHashes(result))
	assert.Equal(t, "a.txt", result.Lines[0].Path)
	assert.Equal(t, "b.txt", result.Lines[4].Path)
	assert.Equal(t, 1, result.Lines[0].Number)
	assert.Equal(t, 1, result.Lines[4].Number)
}

func TestBlameUncommittedLinesOfWorkingFile(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\ntwo\nthree\n"), 0o644)
	committed := commitAs(t, root, "Ann", "first")
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\nTWO\nthree\n"), 0o644)

	result, err := blameTestCommands(t, root).BlameWorkingFile("f.txt", BlameOptions{})

	assert.NoError(t, err)
	assert.Equal(t, []BlameLine{
		{CommitHash: committed, Path: "f.txt", Number: 1, Text: "one"},
		{Uncommitted: true, Path: "f.txt", Number: 2, Text: "TWO", Previous: &BlamePrevious{Hash: committed, Path: "f.txt"}},
		{CommitHash: committed, Path: "f.txt", Number: 3, Text: "three"},
	}, result.Lines)
	assert.Len(t, result.Commits, 1)
	assert.Equal(t, committed, result.Lines[0].CommitHash)
}

func TestBlameTextIsTheIndexVersion(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\ntwo\n"), 0o644)
	committed := commitAs(t, root, "Ann", "first")
	// The working file has a change that the index doesn't, which must not show.
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\nthree\n"), 0o644)

	result, err := blameTestCommands(t, root).BlameText("f.txt", "one\nTWO\n", BlameOptions{})

	assert.NoError(t, err)
	assert.Equal(t, []BlameLine{
		{CommitHash: committed, Path: "f.txt", Number: 1, Text: "one"},
		{Uncommitted: true, Path: "f.txt", Number: 2, Text: "TWO", Previous: &BlamePrevious{Hash: committed, Path: "f.txt"}},
	}, result.Lines)
}

func TestBlameCRLFUnderAutocrlf(t *testing.T) {
	root := saveTestRepo(t)
	gitTest(t, root, "config", "core.autocrlf", "true")
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\r\ntwo\r\nthree\r\n"), 0o644)
	committed := commitAs(t, root, "Ann", "first")
	// git stores the lines with LF, so the file on disk differs from the blob in its endings.
	assert.Equal(t, "one\ntwo\nthree\n", gitTest(t, root, "show", "HEAD:f.txt")+"\n")
	commands := blameTestCommands(t, root)

	onDisk, err := commands.BlameWorkingFile("f.txt", BlameOptions{})
	assert.NoError(t, err)
	assert.Equal(t, []string{"one", "two", "three"}, blameTexts(onDisk))
	assert.Equal(t, []string{committed, committed, committed}, blameHashes(onDisk), "unchanged lines are not uncommitted")

	asText, err := commands.BlameText("f.txt", "one\r\nTWO\r\nthree\r\n", BlameOptions{})
	assert.NoError(t, err)
	assert.Equal(t, []string{committed, "", committed}, blameHashes(asText), "only the changed line is uncommitted")
	assert.True(t, asText.Lines[1].Uncommitted)
}

func TestBlameMissingFinalNewline(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("a\nb"), 0o644)
	commitAs(t, root, "Ann", "first")

	result, err := blameTestCommands(t, root).BlameWorkingFile("f.txt", BlameOptions{})

	assert.NoError(t, err)
	assert.Equal(t, []string{"a", "b"}, blameTexts(result), "the last line has no newline in its text")
}

func TestBlameOfEmptyFileHasNoLines(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "empty.txt"), []byte{}, 0o644)
	commitAs(t, root, "Ann", "empty")

	result, err := blameTestCommands(t, root).BlameWorkingFile("empty.txt", BlameOptions{})

	assert.NoError(t, err)
	assert.Empty(t, result.Lines)
}

func TestBlameOfUnusualPaths(t *testing.T) {
	names := []string{"a b.txt", `q"uote.txt`, "café.txt", "star*[1]?.txt", "tab\tname.txt"}
	root := blameRepo(t)
	for _, name := range names {
		writeTestFile(t, filepath.Join(root, name), []byte("line of "+name+"\n"), 0o644)
	}
	commitAs(t, root, "Ann", "names")
	commands := blameTestCommands(t, root)

	for _, name := range names {
		result, err := commands.BlameWorkingFile(name, BlameOptions{})
		assert.NoError(t, err, name)
		assert.Equal(t, name, result.Lines[0].Path)
	}
}

func TestBlameRenameOfQuotedPathGivesPreviousPath(t *testing.T) {
	root := blameRepo(t)
	// The file is long enough for git to find it again after its rename, with one line changed.
	original := "alpha one\nbeta two\ngamma three\ndelta four\n"
	writeTestFile(t, filepath.Join(root, `q"uote.txt`), []byte(original), 0o644)
	first := commitAs(t, root, "Ann", "first")
	gitTest(t, root, "mv", `q"uote.txt`, "café é*.txt")
	writeTestFile(t, filepath.Join(root, "café é*.txt"), []byte(strings.Replace(original, "beta two", "beta TWO", 1)), 0o644)
	second := commitAs(t, root, "Ben", "rename")

	result, err := blameTestCommands(t, root).BlameWorkingFile("café é*.txt", BlameOptions{})

	assert.NoError(t, err)
	assert.Equal(t, map[string]BlamePrevious{"café é*.txt": {Hash: first, Path: `q"uote.txt`}}, result.Commits[second].Previous)
}

func TestBlameErrorsCarryGitsMessage(t *testing.T) {
	t.Run("an untracked file in a repository with no commits", func(t *testing.T) {
		root := blameRepo(t)
		writeTestFile(t, filepath.Join(root, "untracked.txt"), []byte("x\n"), 0o644)

		_, err := blameTestCommands(t, root).BlameWorkingFile("untracked.txt", BlameOptions{})

		assert.ErrorContains(t, err, "no such ref: HEAD")
	})

	t.Run("an untracked file in a repository with commits", func(t *testing.T) {
		root := blameRepo(t)
		writeTestFile(t, filepath.Join(root, "f.txt"), []byte("x\n"), 0o644)
		commitAs(t, root, "Ann", "first")
		writeTestFile(t, filepath.Join(root, "untracked.txt"), []byte("y\n"), 0o644)

		_, err := blameTestCommands(t, root).BlameWorkingFile("untracked.txt", BlameOptions{})

		assert.ErrorContains(t, err, "no such path 'untracked.txt' in HEAD")
	})
}

func TestBlameShallowCloneMarksItsBoundary(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\n"), 0o644)
	commitAs(t, root, "Ann", "first")
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\ntwo\n"), 0o644)
	head := commitAs(t, root, "Ben", "second")
	clone := filepath.Join(t.TempDir(), "clone")
	gitTest(t, root, "clone", "-q", "--depth=1", "file://"+root, clone)

	result, err := blameTestCommands(t, clone).BlameWorkingFile("f.txt", BlameOptions{})

	assert.NoError(t, err)
	assert.Equal(t, []string{head, head}, blameHashes(result), "the first commit is not in the clone, so both lines are the clone's own")
	assert.True(t, result.Commits[head].Boundary, "the oldest commit of a shallow clone has its parents missing")
}

func TestBlameResolveCommit(t *testing.T) {
	root := blameRepo(t)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("one\n"), 0o644)
	first := commitAs(t, root, "Ann", "first")
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("two\n"), 0o644)
	second := commitAs(t, root, "Ann", "second")
	commands := blameTestCommands(t, root)

	// A revision that names a parent, as the diffs of a commit give, resolves to that commit's full hash.
	resolved, err := commands.ResolveCommit(second + "^")
	assert.NoError(t, err)
	assert.Equal(t, first, resolved)

	resolved, err = commands.ResolveCommit(second)
	assert.NoError(t, err)
	assert.Equal(t, second, resolved)

	_, err = commands.ResolveCommit("no-such-revision")
	assert.Error(t, err)
}

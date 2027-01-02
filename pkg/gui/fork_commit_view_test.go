package gui

import (
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/rivo/uniseg"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/xo/terminfo"
)

var commitViewRecord = regexp.MustCompile("\x1b\\]1717;[^\x07]*\x07")

// plainPage is the page as it reads on screen.
func plainPage(text string) string {
	text = commitViewRecord.ReplaceAllString(text, "")
	text = strings.ReplaceAll(text, "\x1b[K", "")
	return utils.Decolorise(text)
}

// fakeCommitViewSource answers for git and records what is asked of it. An object is named by a
// digit, which says whether it is the old or the new one, and the file's path.
type fakeCommitViewSource struct {
	header    git_commands.CommitHeader
	files     []git_commands.ChangedFile
	generated map[string]bool

	headerErr, filesErr, attributesErr, contentsErr error

	// from and to are the revisions whose files were asked for.
	from, to string
	// attributes and sizes count the calls, and read the files whose contents were asked for.
	attributes, sizes int
	read              []string
	// counted are the files that FilesWithTextChange names, for the text it is asked about.
	counted []string
	text    string
}

func (s *fakeCommitViewSource) FilesWithTextChange(_ string, _ string, text string, _ []string) ([]string, error) {
	s.text = text
	return s.counted, nil
}

func (s *fakeCommitViewSource) CommitHeader(string) (git_commands.CommitHeader, error) {
	return s.header, s.headerErr
}

func (s *fakeCommitViewSource) ChangedFilesBetween(from string, to string, _ []string) ([]git_commands.ChangedFile, error) {
	s.from, s.to = from, to
	return s.files, s.filesErr
}

func (s *fakeCommitViewSource) StashChangedFiles(string) ([]git_commands.ChangedFile, error) {
	return s.files, s.filesErr
}

func (s *fakeCommitViewSource) FileAttributes([]string) (map[string]bool, map[string]bool, error) {
	s.attributes++
	return nil, s.generated, s.attributesErr
}

func (s *fakeCommitViewSource) ObjectSizes(objects []string) (map[string]int64, error) {
	s.sizes++
	sizes := map[string]int64{}
	for _, object := range objects {
		sizes[object] = 10
	}
	return sizes, nil
}

func (s *fakeCommitViewSource) ObjectContents(objects []string) (map[string]string, error) {
	contents := map[string]string{}
	for _, object := range objects {
		path := object[1:]
		if object[0] == '1' {
			contents[object] = "old of " + path + "\n"
		} else {
			contents[object] = "new of " + path + "\n"
			s.read = append(s.read, path)
		}
	}
	return contents, s.contentsErr
}

func modified(path string, added, deleted int) git_commands.ChangedFile {
	return git_commands.ChangedFile{
		Status: "M", Path: path, OldPath: path, OldMode: "100644", NewMode: "100644",
		OldObject: "1" + path, NewObject: "2" + path, Added: added, Deleted: deleted,
	}
}

func newTestCommitViewPage(source types.CommitViewSource, width int) *commitViewPage {
	task := &types.CommitViewTask{
		Commit: "abc", Source: source,
		Options: types.FileDiffOptions{Context: 3, FoldFormat: "%d lines", WrapLines: true, TabWidth: 4},
	}
	layout := commitViewLayout{
		width: width, wrapLines: true, tabWidth: 4, tr: i18n.EnglishTranslationSet(),
		styles: newCommitViewStyles(false), timeFormat: "2006-01-02",
		now: time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC),
		authorStyle: func(name string) style.TextStyle {
			return lo.Ternary(name == "Carl", style.FgGreen, style.FgMagenta)
		},
	}
	return &commitViewPage{task: task, layout: layout, escapes: newEscapeMemo(), work: testWork}
}

func readPage(t *testing.T, page *commitViewPage) string {
	t.Helper()
	content, err := io.ReadAll(&chunkReader{next: page.next, closed: &page.closed})
	assert.NoError(t, err)
	return string(content)
}

func testHeader() git_commands.CommitHeader {
	zone := time.FixedZone("", 5*3600+30*60)
	return git_commands.CommitHeader{
		Hash: "abc0000", Parents: []string{"p"},
		AuthorName: "Ann Author", AuthorEmail: "ann@example.com", AuthorTime: time.Date(2026, 3, 7, 12, 0, 0, 0, zone),
		CommitterName: "Carl", CommitterEmail: "carl@example.com", CommitterTime: time.Date(2026, 3, 9, 12, 0, 0, 0, zone),
		Refs: "HEAD -> master, tag: v1", Subject: "Do a thing", Body: "Because of\ta reason.\n\nAnd \x1b[31manother\x07.",
		Notes: "reviewed",
	}
}

func testFiles() []git_commands.ChangedFile {
	renamed := git_commands.ChangedFile{
		Status: "R", OldPath: "pkg/gui/controllers/helpers/the_old_name_of_the_file.go",
		Path:    "pkg/gui/controllers/helpers/the_new_name_of_the_file.go",
		OldMode: "100644", NewMode: "100644", OldObject: "3", NewObject: "3",
	}
	binary := modified("image.png", 0, 0)
	binary.Binary = true
	mode := modified("script.sh", 0, 0)
	mode.NewMode, mode.NewObject = "100755", mode.OldObject
	submodule := modified("lib", 1, 1)
	submodule.OldMode, submodule.NewMode = "160000", "160000"
	submodule.OldObject, submodule.NewObject = "1111111111111111", "2222222222222222"
	link := modified("link", 1, 1)
	link.OldMode, link.NewMode = "120000", "120000"
	return []git_commands.ChangedFile{
		modified("main.go", 1, 1),
		modified("very/deeply/nested/folder/structure/that/goes/on/and/on/file_with_a_long_name.go", 300, 100),
		renamed, binary, mode, submodule, link,
		modified("huge.txt", 1500, 2),
		modified("yarn.lock", 3, 1),
		modified("api.pb.go", 2, 0),
	}
}

func TestCommitViewPageLayout(t *testing.T) {
	for _, width := range []int{60, 100, 160} {
		source := &fakeCommitViewSource{header: testHeader(), files: testFiles(), generated: map[string]bool{"api.pb.go": true}}
		page := newTestCommitViewPage(source, width)
		text := plainPage(readPage(t, page))
		t.Log("\n" + text)

		lines := strings.Split(text, "\n")
		assert.Equal(t, []string{
			"commit abc0000 (HEAD -> master, tag: v1)",
			"Author:    Ann Author <ann@example.com>",
			"Committer: Carl <carl@example.com>, 2026-03-09 12:00:00 +0530 (1d ago)",
			"Date:      2026-03-07 12:00:00 +0530 (3d ago)",
			"",
			"    Do a thing",
			"",
			"    Because of\ta reason.",
			"",
			"    And ^[[31manother^G.",
			"",
			"Notes:",
			"    reviewed",
			"",
			"10 files changed +1808 -106",
		}, lines[:15])
		// The list and the headings are laid out to the width; the view wraps what else is long.
		headings := 0
		for i, line := range lines[14:] {
			if i >= 11 && !strings.Contains(line, "──") {
				continue
			}
			headings++
			assert.LessOrEqual(t, uniseg.StringWidth(line), width, line)
		}
		assert.Greater(t, headings, 11)
		// Every file with changed lines has a bar, however small its change.
		for _, line := range lines[15:25] {
			if strings.Contains(line, "Bin") || strings.Contains(line, "+0") && strings.Contains(line, "-0") {
				continue
			}
			fields := strings.Fields(line)
			assert.Regexp(t, `^\+*-*$`, fields[len(fields)-1], line)
		}
		assert.Contains(t, lines[16], "file_with_a_long_name.go")
		for _, note := range []string{
			"Renamed without changes", "Binary file", "Made executable",
			"Submodule 11111111 → 22222222", "Symbolic link changed from old of link^J to new of link^J",
			"Large change, not shown: +1500 -2", "Lock file, not shown: +3 -1",
			"Generated file, not shown: +2 -0", "old of main.go", "new of main.go",
		} {
			assert.Contains(t, text, note)
		}
		assert.Equal(t, "p^", strings.Replace(source.from, "abc", "p", 1))
		assert.Equal(t, [2]int{1, 1}, [2]int{source.attributes, source.sizes})
		// The targets of the link are read with the page's first read, before the files' contents.
		assert.Equal(t, []string{"link", "main.go", "very/deeply/nested/folder/structure/that/goes/on/and/on/file_with_a_long_name.go"}, source.read)
	}

	source := &fakeCommitViewSource{header: testHeader(), files: testFiles()}
	page := newTestCommitViewPage(source, 100)
	raw := readPage(t, page)
	// The list links each name to its file by its whole path, and each heading states the file.
	long := testFiles()[1].Path
	assert.Contains(t, raw, "\x1b]8;;lazygit-diff-file://"+long+"\x1b\\")
	assert.Contains(t, raw, "\x1b]1717;1;f;;;"+long+"\x07")
	assert.Contains(t, raw, "\x1b]1717;1;a;1;;main.go\x07")
}

// The header's parts have their colours, on every line that wrapping puts them on.
func TestCommitViewHeaderColours(t *testing.T) {
	previous := color.ForceSetColorLevel(terminfo.ColorLevelMillions)
	defer color.ForceSetColorLevel(previous)

	header := testHeader()
	header.AuthorName = "Ann\x1b[2J Author"
	header.Hash = strings.Repeat("0123456789", 4)
	// The label of the notes is subdued too.
	header.Notes = ""
	for _, wrap := range []bool{true, false} {
		layout := newTestCommitViewPage(nil, 18).layout
		layout.wrapLines = wrap
		lines := layout.header(header)
		styles := layout.styles
		// The text of the lines, and that of them in a colour, without the blanks.
		joined := strings.Join(lines, "\n")
		inColour := func(s style.TextStyle) string {
			prefix, suffix, _ := strings.Cut(s.Sprint("|"), "|")
			assert.NotEmpty(t, prefix)
			var result strings.Builder
			for _, line := range lines {
				for _, part := range strings.Split(line, prefix)[1:] {
					part, _, _ = strings.Cut(part, suffix)
					result.WriteString(part)
				}
			}
			return strings.ReplaceAll(result.String(), " ", "")
		}
		assert.Equal(t, "Ann^[[2JAuthor", inColour(style.FgMagenta), wrap)
		assert.Equal(t, "Carl", inColour(style.FgGreen), wrap)
		assert.Equal(t, "commitAuthor:<ann@example.com>Committer:<carl@example.com>Date:", inColour(styles.subdued), wrap)
		assert.Equal(t, "2026-03-0912:00:00+0530(1dago)2026-03-0712:00:00+0530(3dago)", inColour(styles.date), wrap)
		assert.Equal(t, header.Hash, inColour(styles.hash), wrap)
		assert.Equal(t, "(HEAD->master,tag:v1)", inColour(styles.refs), wrap)
		assert.NotContains(t, joined, "\x1b[2J")
		if !wrap {
			for _, line := range lines {
				assert.LessOrEqual(t, uniseg.StringWidth(utils.Decolorise(line)), 18, line)
			}
		}
	}
}

// The values start in one column across the labels shown, a merge names its parents, and the
// message keeps its indent on the lines wrapped here.
func TestCommitViewHeaderLayout(t *testing.T) {
	header := testHeader()
	header.CommitterName, header.CommitterEmail, header.CommitterTime = header.AuthorName, header.AuthorEmail, header.AuthorTime
	header.Parents = []string{strings.Repeat("a", 40), strings.Repeat("b", 40)}
	header.Refs, header.Notes = "", ""
	header.Subject = "A subject too long for the pane"
	header.Body = "one\n\ntwo words that wrap"
	layout := newTestCommitViewPage(nil, 18).layout

	layout.wrapLines = false
	lines := strings.Split(utils.Decolorise(strings.Join(layout.header(header), "\n")), "\n")
	assert.Equal(t, "Merge: aaaaaaaa", lines[1])
	message := lines[slices.Index(lines, ""):]
	assert.Equal(t, []string{
		"", "    A subject too", "    long for the", "    pane",
		"", "    one", "", "    two words that", "    wrap",
	}, message)

	layout.wrapLines, layout.width = true, 80
	lines = strings.Split(utils.Decolorise(strings.Join(layout.header(header), "\n")), "\n")
	assert.Equal(t, []string{
		"commit abc0000",
		"Merge: aaaaaaaa bbbbbbbb",
		"Author: Ann Author <ann@example.com>",
		"Date:   2026-03-07 12:00:00 +0530 (3d ago)",
		"",
		"    A subject too long for the pane",
		"",
		"    one",
		"",
		"    two words that wrap",
	}, lines)
}

// The date is in the user's time format, with the time and the offset of the commit added where the
// format does not state them. The committer is named only when they, or their time, differ from the
// author's.
func TestCommitViewHeaderDates(t *testing.T) {
	zone := time.FixedZone("", -3*3600-30*60)
	scenarios := []struct {
		name, timeFormat string
		// now is the time of the page, or the default of the other scenarios when zero.
		now time.Time
		// edit changes the header, whose committer is the author until then.
		edit func(h *git_commands.CommitHeader)
		// date is the Date line, and committer the Committer line, which is empty when absent.
		date, committer string
	}{
		{
			name: "all equal", timeFormat: "2006-01-02",
			date: "Date:   2026-03-07 12:00:00 +0530 (3d ago)",
		},
		{
			name: "a commit made today", timeFormat: "2006-01-02",
			now:  time.Date(2026, 3, 7, 14, 30, 0, 0, time.FixedZone("", 5*3600+30*60)),
			date: "Date:   2026-03-07 12:00:00 +0530 (2h ago)",
		},
		{
			name: "a time in the format", timeFormat: "2006-01-02 15:04",
			date: "Date:   2026-03-07 12:00 +0530 (3d ago)",
		},
		{
			name: "the time and offset in the format", timeFormat: "2006-01-02 15:04:05 -0700",
			date: "Date:   2026-03-07 12:00:00 +0530 (3d ago)",
		},
		{
			name: "only the time differs", timeFormat: "2006-01-02",
			edit:      func(h *git_commands.CommitHeader) { h.CommitterTime = h.AuthorTime.Add(time.Hour) },
			date:      "Date:      2026-03-07 12:00:00 +0530 (3d ago)",
			committer: "Committer: Ann Author <ann@example.com>, 2026-03-07 13:00:00 +0530 (3d ago)",
		},
		{
			name: "only the offset differs", timeFormat: "2006-01-02",
			edit:      func(h *git_commands.CommitHeader) { h.CommitterTime = h.AuthorTime.In(zone) },
			date:      "Date:      2026-03-07 12:00:00 +0530 (3d ago)",
			committer: "Committer: Ann Author <ann@example.com>, 2026-03-07 03:00:00 -0330 (3d ago)",
		},
		{
			name: "only the e-mail differs", timeFormat: "2006-01-02",
			edit:      func(h *git_commands.CommitHeader) { h.CommitterEmail = "ann@example.org" },
			date:      "Date:      2026-03-07 12:00:00 +0530 (3d ago)",
			committer: "Committer: Ann Author <ann@example.org>, 2026-03-07 12:00:00 +0530 (3d ago)",
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			header := testHeader()
			header.CommitterName, header.CommitterEmail, header.CommitterTime = header.AuthorName, header.AuthorEmail, header.AuthorTime
			if s.edit != nil {
				s.edit(&header)
			}
			layout := newTestCommitViewPage(nil, 100).layout
			layout.timeFormat = s.timeFormat
			if !s.now.IsZero() {
				layout.now = s.now
			}
			dateLine, committerLine := "", ""
			for _, line := range strings.Split(utils.Decolorise(strings.Join(layout.header(header), "\n")), "\n") {
				switch {
				case strings.HasPrefix(line, "Date:"):
					dateLine = line
				case strings.HasPrefix(line, "Committer:"):
					committerLine = line
				}
			}
			assert.Equal(t, s.date, dateLine)
			assert.Equal(t, s.committer, committerLine)
		})
	}
}

func TestCommitViewStatBar(t *testing.T) {
	scenarios := []struct {
		added, deleted, width, largest int
		plus, minus                    int
	}{
		{3, 2, 10, 5, 3, 2},
		{0, 0, 10, 100, 0, 0},
		{1, 0, 10, 1000, 1, 0},
		{0, 1, 10, 1000, 0, 1},
		{1, 1, 10, 1000, 1, 1},
		{1000, 0, 10, 1000, 10, 0},
		{500, 500, 10, 1000, 5, 5},
		{300, 100, 20, 400, 15, 5},
	}
	for _, s := range scenarios {
		plus, minus := statBar(s.added, s.deleted, s.width, s.largest)
		assert.Equal(t, [2]int{s.plus, s.minus}, [2]int{plus, minus}, "%+v", s)
	}
}

func TestCommitViewShortensPaths(t *testing.T) {
	assert.Equal(t, "a/b/c.go", shortenLeft("a/b/c.go", 8))
	assert.Equal(t, "…/c.go", shortenLeft("aaaa/bbbb/c.go", 8))
	assert.Equal(t, "…/bbbb/c.go", shortenLeft("aaaa/bbbb/c.go", 12))
	assert.Equal(t, "…name.go", shortenLeft("dir/long_name.go", 8))
	file := git_commands.ChangedFile{OldPath: "aaaaaaaaaa/old.go", Path: "bbbbbbbbbb/new.go"}
	assert.Equal(t, []string{"…/old.go", "…/new.go"}, fileNames(file, 20))
}

// Nothing is asked of git about a file before the page is read as far as it, nor once the render
// is stopped.
func TestCommitViewPageIsLazy(t *testing.T) {
	files := []git_commands.ChangedFile{modified("a", 1, 1), modified("b", 1, 1), modified("c", 1, 1)}
	source := &fakeCommitViewSource{header: testHeader(), files: files}
	page := newTestCommitViewPage(source, 100)
	r := &chunkReader{next: page.next, closed: &page.closed}

	readUntil := func(marker string) {
		content := ""
		buffer := make([]byte, 16)
		for !strings.Contains(plainPage(content), marker) {
			n, err := r.Read(buffer)
			if !assert.NoError(t, err) {
				return
			}
			content += string(buffer[:n])
		}
	}

	readUntil("3 files changed")
	assert.Empty(t, source.read)
	assert.Zero(t, source.attributes+source.sizes)

	readUntil("new of a")
	assert.Equal(t, []string{"a"}, source.read)

	page.closed.Store(true)
	_, err := io.ReadAll(r)
	assert.NoError(t, err)
	assert.Equal(t, []string{"a"}, source.read)
}

// largeFileSource is a commit that changes one file of more than a megabyte.
type largeFileSource struct {
	fakeCommitViewSource
	old, updated string
}

func newLargeFileSource(lines int) *largeFileSource {
	old, updated := sourcePair(lines)
	files := []git_commands.ChangedFile{modified("large.go", changedLines, changedLines)}
	return &largeFileSource{fakeCommitViewSource{header: testHeader(), files: files}, old, updated}
}

func (s *largeFileSource) ObjectSizes(objects []string) (map[string]int64, error) {
	return map[string]int64{"1large.go": int64(len(s.old)), "2large.go": int64(len(s.updated))}, nil
}

func (s *largeFileSource) ObjectContents([]string) (map[string]string, error) {
	return map[string]string{"1large.go": s.old, "2large.go": s.updated}, nil
}

func TestCommitViewShowsALargeFile(t *testing.T) {
	source := newLargeFileSource(2 * mediumFileLines)
	assert.Greater(t, len(source.old), 1<<20)
	page := newTestCommitViewPage(source, 200)
	content := readPage(t, page)
	assert.Equal(t, changedLines, strings.Count(plainPage(content), "// changed"))

	page.diffs.rows[0].wait(page.diffs.rows[0].count, nil)
	last := page.lines - 5
	fresh, ok := page.diffs.fresh(last)
	if ok {
		assert.Equal(t, plainPage(strings.Split(content, "\n")[last]), plainPage(fresh))
	}
}

func TestCommitViewStoppedReaderAsksNothing(t *testing.T) {
	closed := &atomic.Bool{}
	closed.Store(true)
	source := &fakeCommitViewSource{}
	page := newTestCommitViewPage(source, 100)
	reader := stoppableReader{FileReader: &commitFileReader{page: page, file: modified("a", 1, 1)}, closed: closed}
	_, statErr := reader.Stat(types.FileRevision{Path: "a"})
	_, readErr := reader.Read(types.FileRevision{Path: "a"}, types.FileStat{})
	_, filterErr := reader.HasFilter([]string{"a"})
	assert.ErrorIs(t, statErr, errRenderStopped)
	assert.ErrorIs(t, readErr, errRenderStopped)
	assert.ErrorIs(t, filterErr, errRenderStopped)
	assert.Empty(t, source.read)
}

// A git error is shown where the part it failed to give would be, and the rest of the page follows.
func TestCommitViewPageErrors(t *testing.T) {
	files := []git_commands.ChangedFile{modified("a", 1, 1), modified("b", 1, 1)}
	boom := errors.New("fatal: \x1b boom")

	source := &fakeCommitViewSource{headerErr: boom, files: files}
	text := plainPage(readPage(t, newTestCommitViewPage(source, 100)))
	assert.True(t, strings.HasPrefix(text, "fatal: ^[ boom\n\n2 files changed"), text)
	assert.Equal(t, "abc^", source.from)

	source = &fakeCommitViewSource{header: testHeader(), filesErr: boom}
	text = plainPage(readPage(t, newTestCommitViewPage(source, 100)))
	assert.Contains(t, text, "Do a thing")
	assert.Contains(t, text, "fatal: ^[ boom")

	source = &fakeCommitViewSource{header: testHeader(), files: files, attributesErr: boom}
	text = plainPage(readPage(t, newTestCommitViewPage(source, 100)))
	assert.Equal(t, 2, strings.Count(text, "boom"))

	source = &fakeCommitViewSource{header: testHeader(), files: files, contentsErr: errors.New("no blob")}
	text = plainPage(readPage(t, newTestCommitViewPage(source, 100)))
	assert.Equal(t, 2, strings.Count(text, "no blob"))
}

// The read views format through an escapeMemo and highlight only what they show, and give the
// same bytes as formatting each token and highlighting everything.
func TestCommitViewDrawingIsByteIdentical(t *testing.T) {
	block := func(first string) string {
		return first + "\nx := `a raw string\nthat goes on` // and\n/* a comment\nthat ends\nfar below */\n" +
			strings.Repeat("y := 1\n", 30) + "s := `open\n" + strings.Repeat("text\n", 30) + "`\n"
	}
	fence := func(first string) string {
		return first + "\n\n```go\nfunc a() {}\n" + strings.Repeat("\n", 20) + "```\n\n# Title\n"
	}
	cases := []struct{ path, old, new string }{
		{"a.go", block("package a"), block("package b")},
		{"a.go", block("package a"), block("package a") + "var z = 2\n"},
		{"a.md", fence("one"), fence("two")},
		{"a.go", "package a\n", ""},
		{"notes.unknown", "a\tb\r\n", "a\tc"},
	}
	for _, trueColor := range []bool{true, false} {
		for _, light := range []bool{true, false} {
			appearance := fileHighlightAppearance{trueColor: trueColor, lightBackground: light}
			memo := newEscapeMemo()
			for _, layout := range []config.DiffLayout{config.DiffLayoutInline, config.DiffLayoutSideBySide} {
				for _, c := range cases {
					opts := types.FileDiffOptions{Context: 3, FoldFormat: "%d lines", Layout: layout, TabWidth: 4, WrapLines: true}
					drawn := drawFileRows(c.path, newFilePair(c.old, c.new), opts, appearance, 120, 0, memo, testWork)
					lines := strings.Split(finalText(drawn.lines), "\n")

					direct := func() []string {
						d, blocks := newFileDiff(c.path, newFilePair(c.old, c.new), opts, appearance)
						tokeniseWith(lexers.Match(c.path), &d.old)
						tokeniseWith(lexers.Match(c.path), &d.new)
						split := types.SplitDiff(layout, 120, true)
						d.columnWidth = types.ColumnWidthOf(120)
						var want []string
						for _, row := range filediff.BuildRows(blocks, len(d.old.lines), len(d.new.lines), filediff.RowOptions{SideBySide: split, Context: 3}) {
							if split {
								want = append(want, d.drawSideBySideRow(row)...)
							} else {
								want = append(want, d.drawRow(row))
							}
						}
						return want
					}
					want := direct()
					// chroma picks one of two equally near entries of the 256-colour palette at random
					// on each call, so a line may take some draws to come out as the memo's did.
					matched := make([]bool, len(want))
					for range 1000 {
						for i := range min(len(want), len(lines)) {
							matched[i] = matched[i] || want[i] == lines[i]
						}
						if trueColor || !slices.Contains(matched, false) {
							break
						}
						want = direct()
					}
					for i := range min(len(want), len(lines)) {
						if matched[i] {
							want[i] = lines[i]
						}
					}
					assert.Equal(t, want, lines, "%s true colour %t light %t layout %v", c.path, trueColor, light, layout)
				}
			}
		}
	}
}

// tokeniseWith gives a side the tokens that chroma itself finds for its text as a whole.
func tokeniseWith(lexer chroma.Lexer, side *fileSide) {
	side.syntax.tokens = make([][]highlight.Token, 0, len(side.lines))
	if lexer != nil {
		highlight.ForLexer(lexer).Tokenise(shownRunes(side.lines, false), len(side.lines), func() bool { return false }, func(b highlight.Batch) bool {
			side.syntax.tokens = append(side.syntax.tokens, b.Lines...)
			return true
		})
	}
	side.syntax.reached = len(side.syntax.tokens)
}

func TestCommitViewRootAndRange(t *testing.T) {
	header := testHeader()
	header.Parents = nil
	source := &fakeCommitViewSource{header: header}
	text := plainPage(readPage(t, newTestCommitViewPage(source, 100)))
	assert.Equal(t, "4b825dc642cb6eb9a060e54bf8d69288fbee4904", source.from)
	assert.Contains(t, text, "0 files changed +0 -0")

	source = &fakeCommitViewSource{}
	page := newTestCommitViewPage(source, 100)
	page.task.Commit, page.task.From, page.task.To, page.task.RangeTitle = "", "x^", "y", "Showing diff for range x-y"
	text = plainPage(readPage(t, page))
	assert.True(t, strings.HasPrefix(text, "Showing diff for range x-y\n\n"), text)
	assert.Equal(t, [2]string{"x^", "y"}, [2]string{source.from, source.to})
}

func TestChunkReaderEndsPartAtTheLastLineOfEachChunk(t *testing.T) {
	diff := newLazyRows(rowSource{
		count: 1,
		draw:  func(int, bool) string { return "row" },
		final: func(int) bool { return true },
		wait:  func(int, <-chan struct{}) {},
	})
	chunks := []pagePart{{lines: []string{"header", "list"}}, {diff: diff}}
	r := &chunkReader{closed: &atomic.Bool{}, next: func() (pagePart, bool) {
		if len(chunks) == 0 {
			return pagePart{}, false
		}
		chunk := chunks[0]
		chunks = chunks[1:]
		return chunk, true
	}}
	_, err := io.ReadAll(r)
	assert.NoError(t, err)
	for line, ends := range []bool{false, false, true, true, false} {
		assert.Equal(t, ends, r.EndsPart(line), "line %d", line)
	}
}

// The names of the list and of the headings have the colours of paths, over the default text and
// the subject, and a name in the list is linked whole across its colours.
func TestCommitViewFileListAndHeadingColours(t *testing.T) {
	previous := color.ForceSetColorLevel(terminfo.ColorLevelMillions)
	defer color.ForceSetColorLevel(previous)

	renamed := modified("pkg/new.go", 1, 1)
	renamed.Status, renamed.OldPath = "R", "old/a → b.md"
	submodule := modified("libs/sub.d", 1, 1)
	submodule.OldMode, submodule.NewMode = "160000", "160000"
	added := modified("vendored", 1, 0)
	added.Status, added.OldMode, added.NewMode = "A", "000000", "160000"
	files := []git_commands.ChangedFile{renamed, submodule, added}

	layout := newTestCommitViewPage(nil, 80).layout
	paths, text, subject := layout.styles.paths, layout.styles.text, layout.styles.subject
	names := func(base style.TextStyle) []string {
		return []string{
			paths.File("old/a → b.md", base) + base.Sprint(" → ") + paths.File("pkg/new.go", base),
			paths.Folder("libs/sub.d", base),
			paths.Folder("vendored", base),
		}
	}

	list := layout.fileList(files)
	for i, name := range names(text) {
		assert.Contains(t, list[i+1], style.PrintHyperlink(name, "lazygit-diff-file://"+files[i].Path))
	}
	for i, name := range names(subject) {
		heading := layout.heading(files[i])
		assert.Contains(t, heading, " "+name+" ")
		assert.Equal(t, 80, uniseg.StringWidth(plainPage(heading)))
	}

	// A name cut inside its last part is styled after the cut, and the columns still line up.
	long := []git_commands.ChangedFile{modified("dir/a_very_long_file_name.go", 1, 1), modified("b.go", 1, 1)}
	layout.width = 24
	list = layout.fileList(long)
	assert.Contains(t, list[1], paths.File("…ile_name.go", text))
	assert.Equal(t, strings.Index(plainPage(list[1]), "+1"), strings.Index(plainPage(list[2]), "+1")+len("…")-1)
	assert.Contains(t, layout.heading(long[0]), paths.File("…ery_long_file_name.go", subject))
}

// linkTargetSource answers the targets of links from targets, or fails with err, and is otherwise the
// fake source.
type linkTargetSource struct {
	*fakeCommitViewSource
	targets map[string]string
	err     error
}

func (s linkTargetSource) ObjectContents(objects []string) (map[string]string, error) {
	if s.err != nil {
		return nil, s.err
	}
	contents := map[string]string{}
	for _, object := range objects {
		contents[object] = s.targets[object]
	}
	return contents, nil
}

// pageNoteOf returns the note that a commit's page gives a file, with the targets the source answers.
func pageNoteOf(t *testing.T, source linkTargetSource, file git_commands.ChangedFile) string {
	t.Helper()
	page := newTestCommitViewPage(source, 200)
	page.files = []git_commands.ChangedFile{file}
	page.askAboutFiles()
	lines, drawn := page.fileLines(file)
	assert.Nil(t, drawn)
	return strings.TrimSpace(ansiSequence.ReplaceAllString(strings.Join(lines, "\n"), ""))
}

var ansiSequence = regexp.MustCompile("\x1b\\[[0-9;]*m")

func TestCommitViewNotesOfLinksAndModes(t *testing.T) {
	const link = "120000"
	long := strings.Repeat("d", 199) + "é" + "xyz"
	targets := map[string]string{
		"a1": "target/a", "a2": "target/b", "b1": "same", "b2": "same",
		"c2": "target/new", "d1": "target/old", "e2": "c\x01ontrol\tpath", "f2": long,
	}
	linkFile := func(old, new, oldObject, newObject string) git_commands.ChangedFile {
		file := git_commands.ChangedFile{Status: "M", Path: "link", OldPath: "link", OldMode: link, NewMode: link, OldObject: oldObject, NewObject: newObject}
		if old == "" {
			file.OldMode, file.OldObject = absentMode, "0000000000000000000000000000000000000000"
		}
		if new == "" {
			file.NewMode, file.NewObject = absentMode, "0000000000000000000000000000000000000000"
		}
		return file
	}
	source := func() linkTargetSource {
		return linkTargetSource{fakeCommitViewSource: &fakeCommitViewSource{}, targets: targets}
	}
	scenarios := []struct {
		name string
		file git_commands.ChangedFile
		want string
	}{
		{"added", linkFile("", "n", "", "c2"), "Symbolic link to target/new"},
		{"deleted", linkFile("o", "", "d1", ""), "Symbolic link to target/old"},
		{"renamed with the same target", func() git_commands.ChangedFile {
			file := linkFile("o", "n", "b1", "b2")
			file.Status, file.OldPath = "R", "old"
			return file
		}(), "Symbolic link to same"},
		{"changed", linkFile("o", "n", "a1", "a2"), "Symbolic link changed from target/a to target/b"},
		{"control characters are shown", linkFile("", "n", "", "e2"), "Symbolic link to c^Aontrol^Ipath"},
		{"long target is shortened", linkFile("", "n", "", "f2"), "Symbolic link to " + string([]rune(long)[:200]) + "…"},
		{"a link that becomes a file is not shown", func() git_commands.ChangedFile {
			file := linkFile("o", "n", "a1", "a2")
			file.NewMode = "100644"
			return file
		}(), "Symbolic link, not shown"},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.want, pageNoteOf(t, source(), s.file))
		})
	}

	// Git has no object for a link in the working tree.
	working := linkFile("", "n", "", "0000000000000000000000000000000000000000")
	assert.Equal(t, "Symbolic link, not shown", pageNoteOf(t, source(), working))

	unreadable := source()
	unreadable.err = assert.AnError
	assert.Equal(t, "Symbolic link, not shown", pageNoteOf(t, unreadable, linkFile("", "n", "", "c2")))

	// Each kind of mode change that has no content change has its own note.
	mode := func(old, new string) git_commands.ChangedFile {
		return git_commands.ChangedFile{Status: "M", Path: "script.sh", OldPath: "script.sh", OldMode: old, NewMode: new, OldObject: "same", NewObject: "same"}
	}
	assert.Equal(t, "Made executable", pageNoteOf(t, source(), mode("100644", "100755")))
	assert.Equal(t, "No longer executable", pageNoteOf(t, source(), mode("100755", "100644")))
}

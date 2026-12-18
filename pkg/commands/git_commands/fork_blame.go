package git_commands

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Fork: the git side of the blame view. Blame says, for each line of a version of a file, the
// commit that last changed it, and what that commit's version of the file had there. The view
// that draws it (see pkg/gui/fork_blame_render.go) is built on the result.
//
// Each of the three functions blames one kind of version: a commit's, the file on disk, or
// text that is not on disk, such as the index's version. The text is given in working-tree form,
// as FilteredBlob gives it, which is what git converts to compare it with the commits.

// BlameOptions are the options of a blame.
type BlameOptions struct {
	// IgnoreWhitespace leaves out whitespace changes, so that a line whose only change is its
	// indentation is blamed on the commit that last changed its words (git blame -w).
	IgnoreWhitespace bool
	// DetectMoves blames the lines that a commit moved or copied within a file, or from another
	// file, on the commit they came from (git blame -M -C).
	DetectMoves bool
}

// BlameLine is one line of a blamed version.
type BlameLine struct {
	// CommitHash is the commit that last changed the line. It is "" for an uncommitted line.
	CommitHash string
	// Uncommitted says that the line is in no commit yet, because the version it was blamed from
	// differs from HEAD there.
	Uncommitted bool
	// Previous is, for an uncommitted line, the version of the file in HEAD that the line's path had there,
	// as git gives it for a file that was renamed in the index. It is nil when git gives none, as for a
	// file that is new.
	Previous *BlamePrevious
	// Path is the path the line had in its commit's version, which differs from the blamed path
	// when the file was renamed or the line was copied from another file.
	Path string
	// Number is the line's number in that version, counted from 1.
	Number int
	// Text is the line without its ending. A CRLF ending is removed with the LF.
	Text string
}

// BlameCommit is what blame says about a commit. Each commit is given once, however many lines
// it has.
type BlameCommit struct {
	Hash       string
	AuthorName string
	// AuthorMail is the author's email address, without the angle brackets.
	AuthorMail string
	// AuthorTime is the author's time in seconds since the epoch, and AuthorTimezone is the zone
	// it was written in, such as "+0200".
	AuthorTime     int64
	AuthorTimezone string
	Summary        string
	// Boundary says that the commit is at the edge of the history that blame could read: a root
	// commit, or the oldest commit of a shallow clone, whose parents are not there.
	Boundary bool
	// Previous is the version from before the commit, for each path that the commit's lines have
	// in its version. A path the commit added has no entry.
	Previous map[string]BlamePrevious
}

// BlamePrevious is a version of a file from before a commit: the commit that has it, and its
// path there, which differs when the commit renamed the file.
type BlamePrevious struct {
	Hash string
	Path string
}

// BlameResult is the blame of one version of a file.
type BlameResult struct {
	// Lines are the lines of the blamed version, in order. An empty file has none.
	Lines []BlameLine
	// Commits are the commits that the lines come from, by hash. The uncommitted lines have none.
	Commits map[string]BlameCommit
}

// BlameAtCommit blames the file at a commit. The file need not exist on disk.
func (self *BlameCommands) BlameAtCommit(path string, commit string, opts BlameOptions) (BlameResult, error) {
	return self.blame(path, opts, []string{commit}, nil)
}

// BlameWorkingFile blames the file as it is on disk. Its lines that differ from HEAD are
// uncommitted.
func (self *BlameCommands) BlameWorkingFile(path string, opts BlameOptions) (BlameResult, error) {
	return self.blame(path, opts, nil, nil)
}

// BlameText blames the given text for the file, as the working tree would have it. Its lines that
// differ from HEAD are uncommitted, which is how the index's version is blamed.
func (self *BlameCommands) BlameText(path string, text string, opts BlameOptions) (BlameResult, error) {
	return self.blame(path, opts, []string{"--contents", "-"}, &text)
}

// blame runs git blame with the revision arguments, and the text on stdin when it is given.
//
// Every line is given its own details, as --line-porcelain gives them, rather than the details of a
// commit once, as --porcelain does. git gives a path, and the previous version of a file, only the
// first time it meets each pair of commit and path. A run of lines from one commit that comes from
// another path of it is then not told apart from one that comes from the first path, and the
// porcelain format is not enough to say which path a line had. The paths are literal, and the
// command runs in the worktree root, so that they name the files in it.
//
// Line endings need no care here. git blame converts the text it is given, and the working file,
// with the same end-of-line conversion (core.autocrlf and the text attributes) as the blobs it
// compares them with. A line that is unchanged is therefore unchanged whatever the line endings,
// and a line that is different is different whatever they are.
func (self *BlameCommands) blame(path string, opts BlameOptions, revArgs []string, text *string) (BlameResult, error) {
	cmdArgs := NewGitCmd("--literal-pathspecs").
		Arg("blame", "--line-porcelain").
		ArgIf(opts.IgnoreWhitespace, "-w").
		ArgIf(opts.DetectMoves, "-M", "-C").
		Arg(revArgs...).
		Arg("--", path).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	cmd := self.cmd.New(cmdArgs).DontLog()
	if text != nil {
		cmd = cmd.SetStdin(*text)
	}
	output, err := cmd.RunWithOutput()
	if err != nil {
		return BlameResult{}, err
	}
	return parseBlame(output)
}

// parseBlame parses the output of git blame --line-porcelain. The output is a sequence of entries,
// one for each line: a header, then key-value lines, then the line itself after a tab. The header
// starts a run of lines from one place in one commit's version when it has a fourth field, the
// number of lines in the run. Every entry gives the commit's details, and the path and the previous
// version of its line. Any other output is an error, so that a cut or changed output is not shown
// as if it were blame.
func parseBlame(output string) (BlameResult, error) {
	p := blameParser{result: BlameResult{Commits: make(map[string]BlameCommit)}}
	if output == "" {
		return p.result, nil
	}
	// git ends every line of the output with a newline, so a missing one means the output was cut.
	if !strings.HasSuffix(output, "\n") {
		return BlameResult{}, blameOutputError("it does not end with a newline")
	}

	records := strings.Split(strings.TrimSuffix(output, "\n"), "\n")
	for i := 0; i < len(records); {
		header, err := parseBlameHeader(records[i])
		if err != nil {
			return BlameResult{}, err
		}
		i++

		var keyValues []string
		for i < len(records) && !strings.HasPrefix(records[i], "\t") {
			keyValues = append(keyValues, records[i])
			i++
		}
		if i == len(records) {
			return BlameResult{}, blameOutputError("the last entry has no line")
		}
		// The tab is not part of the line. An empty line is a tab alone, and is kept.
		text := records[i][1:]
		i++

		if err := p.addEntry(header, keyValues, text); err != nil {
			return BlameResult{}, err
		}
	}
	if p.runLeft > 0 {
		return BlameResult{}, blameOutputError("the output ends in the middle of a run of lines")
	}
	return p.result, nil
}

// blameParser collects the result of parseBlame, and the run that the entries are in: its commit, the
// original line of its next entry, and how many of its entries are still to come.
type blameParser struct {
	result      BlameResult
	runHash     string
	runNextLine int
	runLeft     int
}

// addEntry adds the line of one entry, after checking that it is the next line of the blamed
// version and that it continues the run it belongs to, and records what it says about its commit.
func (p *blameParser) addEntry(header blameHeader, keyValues []string, text string) error {
	if header.finalLine != len(p.result.Lines)+1 {
		return blameOutputError(fmt.Sprintf("line %d is listed as line %d", len(p.result.Lines)+1, header.finalLine))
	}

	if header.runLength > 0 {
		if p.runLeft > 0 {
			return blameOutputError("a run of lines ends before its last line")
		}
		p.runHash = header.hash
		p.runNextLine = header.origLine
		p.runLeft = header.runLength
	} else if p.runLeft == 0 {
		return blameOutputError("a line continues a run that is not there")
	}
	if header.hash != p.runHash || header.origLine != p.runNextLine {
		return blameOutputError("a line does not continue the run before it")
	}
	p.runNextLine++
	p.runLeft--

	fields, err := parseBlameFields(keyValues)
	if err != nil {
		return err
	}
	rawPath, ok := fields["filename"]
	if !ok {
		return blameOutputError("a line has no filename")
	}
	path, err := unquoteBlamePath(rawPath)
	if err != nil {
		return err
	}
	if err := p.recordCommit(header.hash, path, fields); err != nil {
		return err
	}

	uncommitted := isUncommittedHash(header.hash)
	line := BlameLine{
		Uncommitted: uncommitted,
		Path:        path,
		Number:      header.origLine,
		// git ends every line with a newline, even the last line of a file that has none, so
		// a carriage return before the end is the CRLF of the ending.
		Text: strings.TrimSuffix(text, "\r"),
	}
	if !uncommitted {
		line.CommitHash = header.hash
	} else if previous, ok := fields["previous"]; ok {
		version, err := parseBlamePrevious(previous)
		if err != nil {
			return err
		}
		line.Previous = &version
	}
	p.result.Lines = append(p.result.Lines, line)
	return nil
}

// recordCommit checks the details that an entry gives of its commit, records them the first time,
// and records the version before the commit for the entry's path. Every entry gives all of a
// commit's details, and they must agree from one entry to the next. An uncommitted line has details
// too, which are not a commit, so they are checked and not recorded.
func (p *blameParser) recordCommit(hash string, path string, fields map[string]string) error {
	if _, ok := fields["author"]; !ok {
		return blameOutputError("the commit " + hash + " has no details")
	}
	if isUncommittedHash(hash) {
		return nil
	}

	commit, err := parseBlameCommit(hash, fields)
	if err != nil {
		return err
	}
	if known, ok := p.result.Commits[hash]; ok {
		if !sameBlameDetails(known, commit) {
			return blameOutputError("the commit " + hash + " has different details on two lines")
		}
	} else {
		p.result.Commits[hash] = commit
	}

	if previous, ok := fields["previous"]; ok {
		version, err := parseBlamePrevious(previous)
		if err != nil {
			return err
		}
		p.result.Commits[hash].Previous[path] = version
	}
	return nil
}

// sameBlameDetails reports whether two entries give the same details of a commit. The previous
// versions are not details: they depend on the path of each line.
func sameBlameDetails(a BlameCommit, b BlameCommit) bool {
	return a.Hash == b.Hash && a.AuthorName == b.AuthorName && a.AuthorMail == b.AuthorMail &&
		a.AuthorTime == b.AuthorTime && a.AuthorTimezone == b.AuthorTimezone &&
		a.Summary == b.Summary && a.Boundary == b.Boundary
}

// blameHeader is the first line of an entry.
type blameHeader struct {
	hash string
	// origLine is the line's number in its commit's version, and finalLine its number in the
	// blamed version. Both count from 1.
	origLine  int
	finalLine int
	// runLength is the number of lines in the run that starts here, or 0 when the entry continues
	// the run before it.
	runLength int
}

// parseBlameHeader parses "<hash> <orig> <final>", with " <count>" when the entry starts a run.
func parseBlameHeader(line string) (blameHeader, error) {
	fields := strings.Split(line, " ")
	if len(fields) != 3 && len(fields) != 4 {
		return blameHeader{}, blameOutputError(fmt.Sprintf("the header %q has %d fields", line, len(fields)))
	}
	if !isBlameHash(fields[0]) {
		return blameHeader{}, blameOutputError(fmt.Sprintf("the header %q has no commit hash", line))
	}
	origLine, err := parseBlameNumber(fields[1])
	if err != nil {
		return blameHeader{}, err
	}
	finalLine, err := parseBlameNumber(fields[2])
	if err != nil {
		return blameHeader{}, err
	}
	header := blameHeader{hash: fields[0], origLine: origLine, finalLine: finalLine}
	if len(fields) == 4 {
		header.runLength, err = parseBlameNumber(fields[3])
		if err != nil {
			return blameHeader{}, err
		}
	}
	return header, nil
}

// parseBlameNumber parses a line number or a count, which is at least 1.
func parseBlameNumber(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return 0, blameOutputError(fmt.Sprintf("%q is not a line number", s))
	}
	return n, nil
}

// parseBlameFields splits an entry's key-value lines into their keys and values. A key is given
// once. Keys that we don't read are kept and never looked at: git adds some for settings of the
// user, such as "ignored" and "unblamable" with blame.ignoreRevsFile, and may add more.
func parseBlameFields(keyValues []string) (map[string]string, error) {
	fields := make(map[string]string, len(keyValues))
	for _, keyValue := range keyValues {
		key, value, _ := strings.Cut(keyValue, " ")
		if _, given := fields[key]; given {
			return nil, blameOutputError(fmt.Sprintf("the key %q is given twice", key))
		}
		fields[key] = value
	}
	return fields, nil
}

// parseBlameCommit returns the details of a commit from its key-value lines, which must have all
// of the author's details and the summary. A boundary and committer's details are optional.
func parseBlameCommit(hash string, fields map[string]string) (BlameCommit, error) {
	for _, key := range []string{"author-mail", "author-time", "author-tz", "summary"} {
		if _, ok := fields[key]; !ok {
			return BlameCommit{}, blameOutputError("commit " + hash + " has no " + key)
		}
	}

	mail := fields["author-mail"]
	if !strings.HasPrefix(mail, "<") || !strings.HasSuffix(mail, ">") {
		return BlameCommit{}, blameOutputError(fmt.Sprintf("the author's mail %q has no angle brackets", mail))
	}
	authorTime, err := strconv.ParseInt(fields["author-time"], 10, 64)
	if err != nil {
		return BlameCommit{}, blameOutputError(fmt.Sprintf("the author's time %q is not a number", fields["author-time"]))
	}
	timezone := fields["author-tz"]
	if !isBlameTimezone(timezone) {
		return BlameCommit{}, blameOutputError(fmt.Sprintf("the author's zone %q is not of the form +0000", timezone))
	}

	_, boundary := fields["boundary"]
	return BlameCommit{
		Hash:           hash,
		AuthorName:     fields["author"],
		AuthorMail:     strings.TrimSuffix(strings.TrimPrefix(mail, "<"), ">"),
		AuthorTime:     authorTime,
		AuthorTimezone: timezone,
		Summary:        fields["summary"],
		Boundary:       boundary,
		Previous:       make(map[string]BlamePrevious),
	}, nil
}

// parseBlamePrevious parses the value of a "previous" key: the commit, then the path it had there.
func parseBlamePrevious(value string) (BlamePrevious, error) {
	hash, rawPath, found := strings.Cut(value, " ")
	if !found || !isBlameHash(hash) {
		return BlamePrevious{}, blameOutputError(fmt.Sprintf("the previous version %q has no commit", value))
	}
	path, err := unquoteBlamePath(rawPath)
	if err != nil {
		return BlamePrevious{}, err
	}
	return BlamePrevious{Hash: hash, Path: path}, nil
}

// unquoteBlamePath returns a path as git wrote it. git puts a path in double quotes, with C-style
// escapes, when it has a character that needs them, such as a quote, a tab or a non-ASCII byte. A
// path without quotes is returned as it is.
func unquoteBlamePath(raw string) (string, error) {
	if !strings.HasPrefix(raw, `"`) {
		return raw, nil
	}
	path, err := strconv.Unquote(raw)
	if err != nil {
		return "", blameOutputError(fmt.Sprintf("the path %s is not quoted correctly", raw))
	}
	return path, nil
}

// isBlameHash reports whether s is a commit's hash: 40 hex digits for SHA-1, 64 for SHA-256.
func isBlameHash(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// isUncommittedHash reports whether a hash is the one that git gives to a line not committed yet,
// which is all zeros.
func isUncommittedHash(hash string) bool {
	return strings.Trim(hash, "0") == ""
}

// isBlameTimezone reports whether s is a zone such as "+0200" or "-0700".
func isBlameTimezone(s string) bool {
	if len(s) != 5 || (s[0] != '+' && s[0] != '-') {
		return false
	}
	_, err := strconv.Atoi(s[1:])
	return err == nil
}

// blameOutputError is the error for output of git blame that the parser can't read.
func blameOutputError(problem string) error {
	return errors.New("unexpected output from git blame: " + problem)
}

// CommitHasParent reports whether a commit's object names a parent. A root commit names none, while
// the oldest commit of a shallow clone names one that is not there: git hides that parent from the
// history, so the commit's own object is read instead.
func (self *BlameCommands) CommitHasParent(hash string) (bool, error) {
	cmdArgs := NewGitCmd("cat-file").
		Arg("-p", hash).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return false, err
	}
	// The header ends at the first empty line, and a parent is named in it.
	header, _, _ := strings.Cut(output, "\n\n")
	for _, line := range strings.Split(header, "\n") {
		if strings.HasPrefix(line, "parent ") {
			return true, nil
		}
	}
	return false, nil
}

// ResolveCommit returns the full hash of the commit that a revision names, such as a commit's parent
// ("hash^") or a stash ("stash@{0}"). A blame's version names its commit by the full hash.
func (self *BlameCommands) ResolveCommit(rev string) (string, error) {
	cmdArgs := NewGitCmd("rev-parse").
		Arg("--verify", "--quiet", rev+"^{commit}").
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(output), nil
}

package mergegit

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: this file names the two sides of a conflict, and finds the blobs that
// the sides and the working files have. The merge editor (liveVersions) and
// the conflict menu of Files (fork_conflict_menu.go) both use it, so that they
// name a side the same way.

// Side is one side of a conflicted file: its blob at the index stage, and the
// commit that the blob is identified with.
type Side struct {
	// Blob is empty when the side has no version of the file.
	Blob string
	// Submodule is set when the side has a submodule there; Blob is then its commit.
	Submodule bool
	// Commit is nil when no candidate commit has the blob.
	Commit *Version
}

// FileSides are the sides of a conflicted file, with the blob that Git's merge
// wrote for it (AUTO_MERGE), when Git has one.
type FileSides struct {
	Path string
	// Base is the blob of stage 1, "" without one.
	Base string
	// Current is the stage 2 side, Incoming the stage 3 side.
	Current, Incoming Side
	// HasAutoMerge is false when there is no AUTO_MERGE ref (older Git, or a
	// conflict that Git did not merge). AutoMerge is then empty.
	HasAutoMerge bool
	// AutoMerge is the blob of the path in AUTO_MERGE; empty when that tree has no path.
	AutoMerge string
}

// SideName names a side for the user: its branch when a branch points at the
// commit, otherwise the commit as its short hash and subject.
func SideName(v Version) string {
	if v.Branch != "" {
		return v.Branch
	}
	return fmt.Sprintf("%s \"%s\"", v.Hash[:min(8, len(v.Hash))], utils.TruncateWithEllipsis(v.Subject, 50))
}

// ConflictSides returns the sides of the given conflicted paths. Paths that
// are not conflicted are left out.
func ConflictSides(paths []string) ([]FileSides, error) {
	root, err := rootDir()
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, nil
	}
	// All unmerged entries are listed, and the wanted ones kept, so that the number
	// of paths does not have to fit on the command line.
	wanted := set.NewFromSlice(paths)
	out, err := git(root, "ls-files", "-u", "-z")
	if err != nil {
		return nil, err
	}
	stages := map[string]*[3]Side{}
	var order []string
	for _, entry := range bytes.Split(out, []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		parts := strings.SplitN(string(entry), "\t", 2)
		fields := strings.Fields(parts[0])
		if len(parts) != 2 || len(fields) != 3 || len(fields[2]) != 1 {
			return nil, utils.BugError("invalid index entry %q", entry)
		}
		if !wanted.Includes(parts[1]) {
			continue
		}
		s, ok := stages[parts[1]]
		if !ok {
			s = &[3]Side{}
			stages[parts[1]] = s
			order = append(order, parts[1])
		}
		if stage := int(fields[2][0] - '0'); stage >= 1 && stage <= 3 {
			s[stage-1] = Side{Blob: fields[1], Submodule: fields[0] == "160000"}
		}
	}
	files := make([]FileSides, 0, len(order))
	for _, p := range order {
		files = append(files, FileSides{Path: p, Base: stages[p][0].Blob, Current: stages[p][1], Incoming: stages[p][2]})
	}
	if err := identifySides(root, files); err != nil {
		return nil, err
	}
	return files, nil
}

// identifySides sets the Commit of each side, and the AUTO_MERGE blobs.
func identifySides(root string, files []FileSides) error {
	if len(files) == 0 {
		return nil
	}
	paths := make([]string, len(files))
	for i, f := range files {
		paths[i] = f.Path
	}
	c, err := conflictCandidates(root)
	if err != nil {
		return err
	}
	// Tier one: the commits that the operation names. Tier two: commits that a side
	// can be only when no tier one commit has it (stash entries and squashed commits).
	current := func(f *FileSides) *Side { return &f.Current }
	incoming := func(f *FileSides) *Side { return &f.Incoming }
	if err := identifySide(root, c.current, files, paths, current); err != nil {
		return err
	}
	if err := identifySide(root, c.incoming, files, paths, incoming); err != nil {
		return err
	}
	if err := identifyByOnlyMatch(root, c.later, files, paths); err != nil {
		return err
	}
	if !c.hasAutoMerge {
		return nil
	}
	autoMerge, err := candidateBlobs(root, []string{"AUTO_MERGE"}, paths)
	if err != nil {
		return err
	}
	for i := range files {
		files[i].HasAutoMerge = true
		files[i].AutoMerge = autoMerge[0][i]
	}
	return nil
}

type candidateSet struct {
	current, incoming []string
	// later lists the commits of a squash merge and of the stash, which are only
	// needed when no other commit has a side.
	later        func() []string
	hasAutoMerge bool
}

// conflictCandidates lists the commits that the sides can be. Their order is
// the preference when several have the same blob: the operation's own commits
// come first, so a rebase's current side is the commit it is rebased onto.
func conflictCandidates(root string) (candidateSet, error) {
	var c candidateSet
	gitDir, err := gitPath(root, "")
	if err != nil {
		return c, err
	}
	for _, dir := range []string{"rebase-merge", "rebase-apply"} {
		if b, err := os.ReadFile(filepath.Join(gitDir, dir, "onto")); err == nil {
			if onto := strings.TrimSpace(string(b)); onto != "" {
				c.current = append(c.current, onto)
			}
			break
		}
	}
	c.current = append(c.current, "HEAD")
	for _, ref := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REBASE_HEAD"} {
		if revExists(root, ref) {
			c.incoming = append(c.incoming, ref)
		}
	}
	// Git merges a revert with the parent of the reverted commit.
	if revExists(root, "REVERT_HEAD") && revExists(root, "REVERT_HEAD^") {
		c.incoming = append(c.incoming, "REVERT_HEAD^")
	}
	c.later = func() []string {
		var later []string
		if b, err := os.ReadFile(filepath.Join(gitDir, "SQUASH_MSG")); err == nil {
			for _, m := range squashedCommit.FindAllStringSubmatch(string(b), -1) {
				later = append(later, m[1])
			}
		}
		if b, err := git(root, "stash", "list", "--format=%H"); err == nil {
			later = append(later, strings.Fields(string(b))...)
		}
		return later
	}
	c.hasAutoMerge = revExists(root, "AUTO_MERGE")
	return c, nil
}

var squashedCommit = regexp.MustCompile(`(?m)^commit ([0-9a-f]{40}|[0-9a-f]{64})$`)

// candidateBlobs returns, for each ref and each path, the blob of the path in
// that commit ("" when the commit has no such file). One git cat-file reads them
// all, on stdin, so their number is not limited by the command line.
func candidateBlobs(root string, refs []string, paths []string) ([][]string, error) {
	if len(refs) == 0 {
		return nil, nil
	}
	var input strings.Builder
	for _, ref := range refs {
		for _, p := range paths {
			input.WriteString(ref + ":" + p + "\n")
		}
	}
	b, err := gitInput(root, input.String(), "cat-file", "--batch-check")
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	if len(lines) != len(refs)*len(paths) {
		return nil, utils.BugError("unexpected output from git cat-file")
	}
	out := make([][]string, len(refs))
	for r := range refs {
		out[r] = make([]string, len(paths))
		for i := range paths {
			line := lines[r*len(paths)+i]
			fields := strings.Fields(line)
			if len(fields) == 3 && fields[1] == "blob" && !strings.HasSuffix(line, " missing") {
				out[r][i] = fields[0]
			}
		}
	}
	return out, nil
}

// identifySide sets the commit of one side of the files. All the files have the
// same commit there, so the first candidate that has every file as the side has it is
// taken. Without one (a rename has the file under another name) each file takes the
// first candidate that has it. A side without a version matches a commit without
// the file.
func identifySide(root string, refs []string, files []FileSides, paths []string, side func(*FileSides) *Side) error {
	blobs, err := candidateBlobs(root, refs, paths)
	if err != nil {
		return err
	}
	commits := make([]*Version, len(refs))
	read := make([]bool, len(refs))
	commit := func(r int) *Version {
		if !read[r] {
			commits[r], read[r] = commitVersion(root, refs[r]), true
		}
		return commits[r]
	}
	matches := func(r, i int) bool { return blobs[r][i] == side(&files[i]).Blob }
	for r := range refs {
		all := true
		for i := range files {
			all = all && matches(r, i)
		}
		if all {
			for i := range files {
				side(&files[i]).Commit = commit(r)
			}
			return nil
		}
	}
	for i := range files {
		for r := range refs {
			if matches(r, i) {
				side(&files[i]).Commit = commit(r)
				break
			}
		}
	}
	return nil
}

// identifyByOnlyMatch sets the incoming commit of the files that have none yet to the
// commit that has the blob, when only one of later has it. Two different commits with
// the same blob cannot be told apart.
func identifyByOnlyMatch(root string, later func() []string, files []FileSides, paths []string) error {
	unknown := func(f FileSides) bool { return f.Incoming.Commit == nil && f.Incoming.Blob != "" }
	if !slices.ContainsFunc(files, unknown) {
		return nil
	}
	refs := later()
	slices.Sort(refs)
	refs = slices.Compact(refs)
	blobs, err := candidateBlobs(root, refs, paths)
	if err != nil {
		return err
	}
	commits := map[string]*Version{}
	for i := range files {
		if !unknown(files[i]) {
			continue
		}
		var found []string
		for r, ref := range refs {
			if blobs[r][i] == files[i].Incoming.Blob {
				found = append(found, ref)
			}
		}
		if len(found) != 1 {
			continue
		}
		if _, ok := commits[found[0]]; !ok {
			commits[found[0]] = commitVersion(root, found[0])
		}
		files[i].Incoming.Commit = commits[found[0]]
	}
	return nil
}

// commitVersion reads the commit a ref names, or returns nil when it cannot.
func commitVersion(root, ref string) *Version {
	v, err := version(root, ref)
	if err != nil {
		return nil
	}
	return &v
}

func revExists(root, rev string) bool {
	_, err := git(root, "rev-parse", "--verify", "-q", "--end-of-options", rev)
	return err == nil
}

// gitPath returns the path of a file in the git directory, relative to root
// when Git gives it so.
func gitPath(root, name string) (string, error) {
	b, err := git(root, "rev-parse", "--path-format=absolute", "--git-dir")
	if err != nil {
		return "", err
	}
	return filepath.Join(strings.TrimSpace(string(b)), name), nil
}

// gitInput runs git with input on its standard input.
func gitInput(root, input string, args ...string) ([]byte, error) {
	c := exec.Command("git", append([]string{"--literal-pathspecs"}, args...)...)
	c.Dir = root
	c.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr
	if err := c.Run(); err != nil {
		return nil, fmt.Errorf("git %v: %w: %s", args, err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

// WorkingBlobs returns the blob that git add would make of each working file, with
// its filters and line endings. It is the target of a symlink, and the commit of a
// submodule. A missing file is "", as an absent side is.
func WorkingBlobs(paths []string) ([]string, error) {
	root, err := rootDir()
	if err != nil {
		return nil, err
	}
	out := make([]string, len(paths))
	var files []string
	var fileIndex []int
	for i, p := range paths {
		full := filepath.Join(root, p)
		info, err := os.Lstat(full)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(full)
			if err != nil {
				return nil, err
			}
			b, err := gitInput(root, filepath.ToSlash(target), "hash-object", "--stdin")
			if err != nil {
				return nil, err
			}
			out[i] = strings.TrimSpace(string(b))
		case info.IsDir():
			// A folder that is no submodule matches no version, and counts as edited.
			out[i] = "folder"
			if b, err := git(full, "rev-parse", "HEAD"); err == nil {
				out[i] = strings.TrimSpace(string(b))
			}
		default:
			files = append(files, p)
			fileIndex = append(fileIndex, i)
		}
	}
	if len(files) == 0 {
		return out, nil
	}
	b, err := gitInput(root, strings.Join(files, "\n")+"\n", "hash-object", "--stdin-paths")
	if err != nil {
		return nil, err
	}
	hashes := strings.Fields(string(b))
	if len(hashes) != len(files) {
		return nil, utils.BugError("unexpected output from git hash-object")
	}
	for k, i := range fileIndex {
		out[i] = hashes[k]
	}
	return out, nil
}

var conflictMarkerLabel = regexp.MustCompile(`(?m)^(<{7}|\|{7}|>{7}) .*$`)

// IsUneditedMerge reports whether the working file is what merging its three versions
// gives, apart from the names after the conflict markers. Git records the merged file
// (AUTO_MERGE) only when it merges commits, not when it applies a patch with --3way. Any
// doubt counts as edited, so that the user is asked.
func IsUneditedMerge(f FileSides) bool {
	if f.Current.Blob == "" || f.Incoming.Blob == "" || f.Current.Submodule || f.Incoming.Submodule {
		return false
	}
	root, err := rootDir()
	if err != nil {
		return false
	}
	full := filepath.Join(root, f.Path)
	if info, err := os.Lstat(full); err != nil || !info.Mode().IsRegular() {
		return false
	}
	working, err := os.ReadFile(full)
	if err != nil {
		return false
	}
	dir, err := os.MkdirTemp("", "lazygitk-merge-")
	if err != nil {
		return false
	}
	defer os.RemoveAll(dir)
	args := []string{"merge-file", "-p"}
	for i, blob := range []string{f.Current.Blob, f.Base, f.Incoming.Blob} {
		var content []byte
		if blob != "" {
			if content, err = git(root, "cat-file", "blob", blob); err != nil {
				return false
			}
		}
		name := filepath.Join(dir, fmt.Sprint(i))
		if err := os.WriteFile(name, content, 0o600); err != nil {
			return false
		}
		args = append(args, name)
	}
	c := exec.Command("git", args...)
	c.Dir = root
	merged, err := c.Output()
	// The exit code is the number of conflicts, up to 127. Above that it is an error.
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() < 0 || exit.ExitCode() > 127) {
		return false
	}
	plain := func(b []byte) []byte {
		return conflictMarkerLabel.ReplaceAll(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")), []byte("$1"))
	}
	return bytes.Equal(plain(merged), plain(working))
}

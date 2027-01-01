// Package mergegit loads the Git versions used by the merge editor.
package mergegit

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	slashpath "path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

type (
	Version struct{ Hash, Branch, Subject, Details string }
	Entry   struct {
		Path, Status                string
		DiffJ, DiffK                bool
		Both, Novel, Since, Remerge bool
	}
)

type ReviewSet struct {
	Files              []Entry
	Versions           [4]Version
	Merge              Version
	root, merge, final string
}
type File struct {
	Path       string
	Docs       [4]filediff.Document
	Versions   [4]Version
	Work, Live bool
	MarkerSize int
	Merge      *filediff.Document
	root       string
	original   filediff.Document
	index      []byte
}

func git(root string, args ...string) ([]byte, error) {
	c := exec.Command("git", append([]string{"--literal-pathspecs"}, args...)...)
	c.Dir = root
	b, e := c.Output()
	if e != nil {
		var exit *exec.ExitError
		if errors.As(e, &exit) && len(exit.Stderr) > 0 {
			return nil, fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), e)
	}
	return b, nil
}

func rootDir() (string, error) {
	b, e := git("", "rev-parse", "--show-toplevel")
	return strings.TrimSuffix(string(b), "\n"), e
}

func version(root, rev string) (Version, error) {
	if strings.HasPrefix(rev, "-") {
		return Version{}, utils.BugError("invalid revision %q", rev)
	}
	b, e := git(root, "rev-parse", "--verify", "--end-of-options", rev+"^{commit}")
	if e != nil {
		return Version{}, e
	}
	h := strings.TrimSpace(string(b))
	details, e := git(root, "show", "-s", "--format=%H%n%s%nAuthor: %an <%ae>%nDate: %aI%nParents: %P%n%n%B", h)
	if e != nil {
		return Version{}, e
	}
	branches, e := git(root, "for-each-ref", "--format=%(refname:short)", "--points-at", h, "refs/heads/")
	if e != nil {
		return Version{}, e
	}
	// The details start with the hash, then the subject.
	lines := strings.SplitN(strings.TrimSpace(string(details)), "\n", 3)
	subject := ""
	if len(lines) > 1 {
		subject = lines[1]
	}
	return Version{Hash: h, Branch: strings.Join(strings.Fields(string(branches)), ", "), Subject: subject, Details: strings.TrimSpace(string(details))}, nil
}

func blob(root, rev, path string) (filediff.Document, error) {
	b, e := git(root, "ls-tree", "-z", rev, "--", path)
	if e != nil {
		return filediff.Document{}, e
	}
	if len(b) == 0 {
		return filediff.Document{}, nil
	}
	parts := strings.SplitN(string(b), "\t", 2)
	if len(parts) != 2 || strings.TrimSuffix(parts[1], "\x00") != path {
		return filediff.Document{}, utils.BugError("unexpected tree entry for %q", path)
	}
	fields := strings.Fields(parts[0])
	if len(fields) != 3 {
		return filediff.Document{}, utils.BugError("unexpected tree entry for %q", path)
	}
	switch {
	case fields[0] == "120000":
		return filediff.Document{}, Refusal{Reason: Symlink, Path: path}
	case fields[0] == "160000" || fields[1] == "commit":
		return filediff.Document{}, Refusal{Reason: Submodule, Path: path}
	case fields[1] != "blob":
		return filediff.Document{}, utils.BugError("unsupported tree entry %q of type %s", path, fields[1])
	}
	data, e := git(root, "cat-file", "blob", fields[2])
	if e != nil {
		return filediff.Document{}, e
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return filediff.Document{}, Refusal{Reason: Binary, Path: path}
	}
	return filediff.NewDocument(string(data)), nil
}

// checkParents refuses a path whose folders above it are not folders of the repository: a
// symbolic link there would lead the file out of it.
func checkParents(root, path string) error {
	parent := filepath.Dir(path)
	if parent != "." {
		parts := strings.Split(parent, string(filepath.Separator))
		cur := root
		for i, part := range parts {
			cur = filepath.Join(cur, part)
			info, err := os.Lstat(cur)
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil {
				return err
			}
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return Refusal{Reason: FolderNotInRepo, Path: path, Folder: slashpath.Join(parts[:i+1]...)}
			}
		}
	}
	return nil
}

// notRegular refuses a working file that is neither a regular file nor a symbolic link.
// A symbolic link is named as such, and live tells whether the file is conflicted.
func notRegular(path string, mode os.FileMode, live bool) error {
	if mode&os.ModeSymlink == 0 {
		return Refusal{Reason: NotRegular, Path: path}
	}
	if live {
		return Refusal{Reason: SymlinkInConflict, Path: path}
	}
	return Refusal{Reason: Symlink, Path: path}
}

func work(root, path string, live bool) (filediff.Document, error) {
	if err := checkParents(root, path); err != nil {
		return filediff.Document{}, err
	}
	p := filepath.Join(root, path)
	info, e := os.Lstat(p)
	if os.IsNotExist(e) {
		return filediff.Document{}, nil
	}
	if e != nil {
		return filediff.Document{}, e
	}
	if !info.Mode().IsRegular() {
		return filediff.Document{}, notRegular(path, info.Mode(), live)
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return filediff.Document{}, e
	}
	if bytes.IndexByte(b, 0) >= 0 {
		return filediff.Document{}, Refusal{Reason: Binary, Path: path}
	}
	return filediff.NewDocument(string(b)), nil
}

// valid reports whether the path is a file's path as Git gives it: inside the repository and with "/"
// between its parts, on Windows too, where filepath.Clean would turn them into "\\".
func valid(path string) bool {
	return path != "" && filepath.IsLocal(path) && slashpath.Clean(path) == path && path != "."
}

func index(root, path string) ([]byte, error) {
	return git(root, "ls-files", "--stage", "-z", "--", path)
}

func Live(path string) (*File, error) {
	if !valid(path) {
		return nil, utils.BugError("invalid path %q", path)
	}
	root, e := rootDir()
	if e != nil {
		return nil, e
	}
	idx, e := index(root, path)
	if e != nil {
		return nil, e
	}
	f := &File{Path: path, root: root, Work: true, Live: true, MarkerSize: 7, index: idx}
	attr, err := git(root, "check-attr", "-z", "conflict-marker-size", "--", path)
	if err != nil {
		return nil, err
	}
	a := bytes.Split(attr, []byte{0})
	if len(a) > 2 {
		if n, err := strconv.Atoi(string(a[2])); err == nil && n > 0 {
			f.MarkerSize = n
		}
	}
	var stageOIDs [3]string
	for _, entry := range bytes.Split(idx, []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		p := strings.SplitN(string(entry), "\t", 2)
		fields := strings.Fields(p[0])
		if len(p) != 2 || len(fields) != 3 || p[1] != path {
			return nil, utils.BugError("invalid index entry for %q", path)
		}
		if fields[2] == "0" {
			return nil, Refusal{Reason: NoConflicts, Path: path}
		}
		switch fields[0] {
		case "120000":
			return nil, Refusal{Reason: SymlinkInConflict, Path: path}
		case "160000":
			return nil, Refusal{Reason: SubmoduleInConflict, Path: path}
		}
		stage := int(fields[2][0] - '0')
		if stage < 1 || stage > 3 {
			return nil, utils.BugError("invalid stage %q for %q", fields[2], path)
		}
		b, err := git(root, "cat-file", "blob", fields[1])
		if err != nil {
			return nil, err
		}
		if bytes.IndexByte(b, 0) >= 0 {
			return nil, Refusal{Reason: Binary, Path: path}
		}
		stageOIDs[stage-1] = fields[1]
		f.Docs[stage-1] = filediff.NewDocument(string(b))
	}
	if len(idx) == 0 {
		return nil, Refusal{Reason: NoConflicts, Path: path}
	}
	f.Versions, err = liveVersions(root, path, stageOIDs)
	if err != nil {
		return nil, err
	}
	f.Docs[3], e = work(root, path, true)
	f.original = f.Docs[3]
	return f, e
}

func (f *File) checkSave(overwrite bool) error {
	if !f.Work {
		return Refusal{Reason: ReadOnly, Path: f.Path}
	}
	current, e := work(f.root, f.Path, f.Live)
	if e != nil {
		return e
	}
	if !overwrite && !current.Equal(f.original) {
		return Refusal{Reason: WorkingChanged, Path: f.Path}
	}
	idx, e := index(f.root, f.Path)
	if e != nil {
		return e
	}
	if !bytes.Equal(idx, f.index) {
		return indexChanged(f.Path, idx)
	}
	return nil
}

// indexChanged names how the index now differs from the one the editor opened: the file is
// staged (a stage 0 entry), removed, or has other conflicting versions.
func indexChanged(path string, idx []byte) error {
	reason := IndexChanged
	if len(idx) == 0 {
		reason = IndexRemoved
	}
	for _, entry := range bytes.Split(idx, []byte{0}) {
		p := strings.SplitN(string(entry), "\t", 2)
		if fields := strings.Fields(p[0]); len(fields) == 3 && fields[2] == "0" {
			reason = IndexStaged
		}
	}
	return Refusal{Reason: reason, Path: path}
}

// Save checks Work and the unmerged stages again immediately before
// replacing the file. An unrelated program need not honor Git locks.
func (f *File) Save(doc filediff.Document) error {
	return f.save(doc, false)
}

// SaveOverwriting is Save without comparing the working file with the one that was opened, for
// a change the user chose to overwrite. The index is still compared, and the file is still
// replaced as a whole.
func (f *File) SaveOverwriting(doc filediff.Document) error {
	return f.save(doc, true)
}

func (f *File) save(doc filediff.Document, overwrite bool) error {
	if err := f.checkSave(overwrite); err != nil {
		return err
	}
	if !doc.Exists {
		return utils.BugError("saving a deleted file %q", f.Path)
	}
	p := filepath.Join(f.root, f.Path)
	dir := filepath.Dir(p)
	tmp, e := os.CreateTemp(dir, ".lazygit-merge-*")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	info, e := os.Lstat(p)
	if e == nil {
		if !info.Mode().IsRegular() {
			tmp.Close()
			return notRegular(f.Path, info.Mode(), f.Live)
		}
		if e = tmp.Chmod(info.Mode().Perm()); e != nil {
			tmp.Close()
			return e
		}
	} else if !os.IsNotExist(e) {
		tmp.Close()
		return e
	}
	if _, e = tmp.WriteString(doc.Content()); e != nil {
		tmp.Close()
		return e
	}
	if e = tmp.Close(); e != nil {
		return e
	}
	if err := f.checkSave(overwrite); err != nil {
		return err
	}
	if e = os.Rename(tmp.Name(), p); e != nil {
		return e
	}
	f.original = doc
	f.Docs[3] = doc
	return nil
}

// Commit is a commit of a list: its full hash and its subject.
type Commit struct{ Hash, Subject string }

// CommitsAfter lists the commits made after merge, oldest first, for comparing the merge with
// another commit. The history of HEAD is used when it contains the merge. Otherwise every ref but
// the stash is, so that commits made after the merge on another branch are listed. The merge itself is not.
func CommitsAfter(merge string) ([]Commit, error) {
	if strings.HasPrefix(merge, "-") {
		return nil, utils.BugError("invalid revision %q", merge)
	}
	root, e := rootDir()
	if e != nil {
		return nil, e
	}
	rng := []string{merge + "..HEAD"}
	if _, e := git(root, "merge-base", "--is-ancestor", merge, "HEAD"); e != nil {
		var exit *exec.ExitError
		if !errors.As(e, &exit) || exit.ExitCode() != 1 {
			return nil, e
		}
		rng = []string{"^" + merge, "--exclude=refs/stash", "--all"}
	}
	// git log walks the same commits as git rev-list and also prints their subjects.
	args := append([]string{"log", "--reverse", "--topo-order", "--ancestry-path", "--no-show-signature", "--format=%H%x1f%s"}, rng...)
	out, e := git(root, args...)
	if e != nil {
		return nil, e
	}
	var commits []Commit
	for line := range strings.SplitSeq(string(out), "\n") {
		if hash, subject, ok := strings.Cut(line, "\x1f"); ok {
			commits = append(commits, Commit{Hash: hash, Subject: subject})
		}
	}
	return commits, nil
}

// ResolveCommit returns the hash of the commit that name stands for: a hash or its start, a branch,
// a tag or any other revision.
func ResolveCommit(name string) (string, error) {
	root, e := rootDir()
	if e != nil {
		return "", e
	}
	if name == "" {
		return "", Refusal{Reason: NotHash}
	}
	hash, e := git(root, "rev-parse", "--verify", "--quiet", "--end-of-options", name+"^{commit}")
	if e != nil {
		var exit *exec.ExitError
		if errors.As(e, &exit) {
			return "", Refusal{Reason: NoSuchCommit, Path: name}
		}
		return "", e
	}
	return strings.TrimSpace(string(hash)), nil
}

func PrepareReview(merge, final string) (*ReviewSet, error) {
	root, e := rootDir()
	if e != nil {
		return nil, e
	}
	mv, e := version(root, merge)
	if e != nil {
		return nil, e
	}
	parents, e := git(root, "rev-list", "--parents", "-n", "1", mv.Hash)
	if e != nil {
		return nil, e
	}
	p := strings.Fields(string(parents))
	if len(p) < 3 {
		return nil, Refusal{Reason: NotMerge}
	}
	if len(p) > 3 {
		return nil, Refusal{Reason: TooManyParents, Count: len(p) - 1}
	}
	// Git exits with 1 when the two parents have no merge base.
	bases, e := git(root, "merge-base", "--all", p[1], p[2])
	var exit *exec.ExitError
	if e != nil && !(errors.As(e, &exit) && exit.ExitCode() == 1) {
		return nil, e
	}
	bs := strings.Fields(string(bases))
	switch {
	case len(bs) == 0:
		return nil, Refusal{Reason: NoCommonHistory}
	case len(bs) > 1:
		return nil, Refusal{Reason: MergeBases, Count: len(bs)}
	}
	r := &ReviewSet{root: root, merge: mv.Hash, Merge: mv}
	for i, rev := range []string{bs[0], p[1], p[2]} {
		r.Versions[i], e = version(root, rev)
		if e != nil {
			return nil, e
		}
	}
	if final == "" {
		final = mv.Hash
	}
	r.final = final
	if final != "Work" {
		if len(final) < 4 || len(final) > 64 {
			return nil, Refusal{Reason: NotHash}
		}
		for _, c := range final {
			if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
				return nil, Refusal{Reason: NotHash}
			}
		}
	}
	if final == "Work" {
		r.Versions[3] = Version{Hash: "Work"}
	} else {
		r.Versions[3], e = version(root, final)
		if e != nil {
			return nil, e
		}
		r.final = r.Versions[3].Hash
	}
	return r, nil
}

// ListFiles is separate so opening one historical file never enumerates
// unrelated trees or reads untracked Work files.
func (r *ReviewSet) ListFiles() error {
	root, mv := r.root, r.Merge
	var e error
	r.Files = nil
	trees := make([]map[string]string, 5)
	for i, rev := range []string{r.Versions[0].Hash, r.Versions[1].Hash, r.Versions[2].Hash, mv.Hash} {
		trees[i], e = tree(root, rev)
		if e != nil {
			return e
		}
	}
	if r.final == mv.Hash {
		trees[4] = trees[3]
	} else if r.final != "Work" {
		trees[4], e = tree(root, r.final)
		if e != nil {
			return e
		}
	} else {
		trees[4] = map[string]string{}
		for path, hash := range trees[3] {
			trees[4][path] = hash
		}
		paths := map[string]bool{}
		changed, err := git(root, "diff", "--name-only", "-z", "--no-renames", mv.Hash, "--")
		if err != nil {
			return err
		}
		for _, path := range strings.Split(string(changed), "\x00") {
			if path != "" {
				paths[path] = true
			}
		}
		extra, err := git(root, "ls-files", "--others", "--exclude-standard", "-z")
		if err != nil {
			return err
		}
		for _, path := range strings.Split(string(extra), "\x00") {
			if path != "" {
				paths[path] = true
			}
		}
		for path := range paths {
			if err := checkParents(root, path); err != nil {
				trees[4][path] = "unsupported-work-entry"
				continue
			}
			pth := filepath.Join(root, path)
			info, err := os.Lstat(pth)
			if os.IsNotExist(err) {
				delete(trees[4], path)
				continue
			}
			if err != nil {
				return err
			}
			var data []byte
			if info.Mode()&os.ModeSymlink != 0 {
				target, err := os.Readlink(pth)
				if err != nil {
					return err
				}
				data = []byte(target)
			} else if info.Mode().IsRegular() {
				data, err = os.ReadFile(pth)
				if err != nil {
					return err
				}
			} else {
				trees[4][path] = "unsupported-work-entry"
				continue
			}
			data = append([]byte(fmt.Sprintf("blob %d\x00", len(data))), data...)
			if len(mv.Hash) == 64 {
				sum := sha256.Sum256(data)
				trees[4][path] = hex.EncodeToString(sum[:])
			} else {
				sum := sha1.Sum(data)
				trees[4][path] = hex.EncodeToString(sum[:])
			}
		}
	}
	paths := map[string]bool{}
	for _, m := range trees {
		for path := range m {
			paths[path] = true
		}
	}
	remerge, e := git(root, "show", "--format=", "--remerge-diff", "--name-only", "-z", mv.Hash, "--")
	if e != nil {
		return e
	}
	rem := map[string]bool{}
	for _, s := range strings.Split(string(remerge), "\x00") {
		rem[s] = true
	}
	for path := range paths {
		base, jv, kv, merged, fv := trees[0][path], trees[1][path], trees[2][path], trees[3][path], trees[4][path]
		if base == jv && base == kv && base == merged && merged == fv {
			continue
		}

		status := func(x string) string {
			if x == base {
				return "-"
			}
			if base == "" {
				return "A"
			}
			if x == "" {
				return "D"
			}
			return "M"
		}
		j, k := status(jv), status(kv)
		fs := "*"
		switch {
		case fv == jv && fv == kv:
			fs = "="
		case fv == jv:
			fs = "J"
		case fv == kv:
			fs = "K"
		case fv == base:
			fs = "B"
		}
		r.Files = append(r.Files, Entry{
			Path: path, Status: j + k + fs, DiffJ: fv != jv, DiffK: fv != kv,
			Both: j != "-" && k != "-", Novel: fv != jv && fv != kv, Since: fv != merged, Remerge: rem[path],
		})
	}
	slices.SortFunc(r.Files, func(a, b Entry) int { return strings.Compare(a.Path, b.Path) })
	return nil
}

func (r *ReviewSet) Load(path string) (*File, error) {
	if !valid(path) {
		return nil, utils.BugError("invalid path %q", path)
	}
	f := &File{Path: path, root: r.root, Versions: r.Versions, Work: r.final == "Work", MarkerSize: 7}
	var e error
	for i := range 3 {
		f.Docs[i], e = blob(r.root, r.Versions[i].Hash, path)
		if e != nil {
			return nil, e
		}
	}
	if f.Work {
		f.Docs[3], e = work(r.root, path, false)
		if e != nil {
			return nil, e
		}
		f.index, e = index(r.root, path)
	} else {
		f.Docs[3], e = blob(r.root, r.final, path)
	}
	if e != nil {
		return nil, e
	}
	f.original = f.Docs[3]
	if r.final != r.merge {
		m, e := blob(r.root, r.merge, path)
		if e != nil {
			return nil, e
		}
		f.Merge = &m
	}
	return f, nil
}

func tree(root, rev string) (map[string]string, error) {
	b, e := git(root, "ls-tree", "-rz", "--full-tree", rev)
	if e != nil {
		return nil, e
	}
	m := map[string]string{}
	for _, entry := range bytes.Split(b, []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		parts := bytes.SplitN(entry, []byte{'\t'}, 2)
		if len(parts) != 2 {
			return nil, utils.BugError("invalid tree entry in %s", rev)
		}
		fields := strings.Fields(string(parts[0]))
		if len(fields) != 3 {
			return nil, utils.BugError("invalid tree entry in %s", rev)
		}
		m[string(parts[1])] = fields[2]
	}
	return m, nil
}

// liveVersions names the sides of a conflicted file by the commit whose tree has the
// index stage's blob (see identifySides). A side that no commit has is shown by its blob.
func liveVersions(root, path string, stages [3]string) ([4]Version, error) {
	var result [4]Version
	result[3] = Version{Hash: "Work"}
	files := []FileSides{{Path: path, Current: Side{Blob: stages[1]}, Incoming: Side{Blob: stages[2]}}}
	if err := identifySides(root, files); err != nil {
		return result, err
	}
	sides := [2]Side{files[0].Current, files[0].Incoming}
	for i, side := range sides {
		if stages[i+1] == "" {
			continue
		}
		if side.Commit != nil {
			result[i+1] = *side.Commit
		} else {
			short := stages[i+1]
			if len(short) > 12 {
				short = short[:12]
			}
			result[i+1] = Version{Hash: short, Branch: "Unknown", Details: "Index blob " + stages[i+1]}
		}
	}
	if stages[0] != "" {
		if base, ok := mergeBase(root, result[1], result[2], path, stages[0]); ok {
			result[0] = base
		}
	}
	return result, nil
}

// mergeBase is the one common base of the two stage commits, when its tree has the
// stage 1 blob. A base is meaningful only if both stage commits are identified.
func mergeBase(root string, current, incoming Version, path, stage string) (Version, bool) {
	// A placeholder for a side that no commit has is a short blob, not a commit.
	if len(current.Hash) <= 12 || len(incoming.Hash) <= 12 {
		return Version{}, false
	}
	b, err := git(root, "merge-base", "--all", current.Hash, incoming.Hash)
	if err != nil {
		return Version{}, false
	}
	bases := strings.Fields(string(b))
	if len(bases) != 1 {
		return Version{}, false
	}
	v, err := version(root, bases[0])
	if err != nil {
		return Version{}, false
	}
	entry, err := git(root, "ls-tree", "-z", v.Hash, "--", path)
	if err != nil {
		return Version{}, false
	}
	parts := bytes.SplitN(entry, []byte{'\t'}, 2)
	if len(parts) != 2 || strings.TrimSuffix(string(parts[1]), "\x00") != path {
		return Version{}, false
	}
	fields := strings.Fields(string(parts[0]))
	if len(fields) != 3 || fields[2] != stage {
		return Version{}, false
	}
	return v, true
}

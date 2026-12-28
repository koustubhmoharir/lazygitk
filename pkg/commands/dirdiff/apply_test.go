package dirdiff

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// contents is what tree made under dir: each file's content, each link's target after "->", and
// each empty directory as "dir/".
func contents(t *testing.T, dir string) map[string]string {
	t.Helper()
	found := map[string]string{}
	must(t, filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == dir {
			return err
		}
		name := filepath.ToSlash(strings.TrimPrefix(path, dir+string(filepath.Separator)))
		switch {
		case entry.IsDir():
			if children, err := os.ReadDir(path); err == nil && len(children) == 0 {
				found[name+"/"] = ""
			}
		case entry.Type()&fs.ModeSymlink != 0:
			target, err := os.Readlink(path)
			found[name] = "->" + target
			return err
		default:
			data, err := os.ReadFile(path)
			if errors.Is(err, fs.ErrPermission) {
				data = []byte("unreadable")
			} else if err != nil {
				return err
			}
			found[name] = string(data)
		}
		return nil
	}))
	return found
}

func TestApply(t *testing.T) {
	type files = map[string]string
	toRight, toLeft := Change{Side: 1}, Change{Side: 0}
	deleteLeft, deleteRight := Change{Side: 0, Delete: true}, Change{Side: 1, Delete: true}
	// later changes a file so that its size and time differ from what was recorded.
	later := func(path string) func(*testing.T, string) {
		return func(t *testing.T, base string) {
			t.Helper()
			full := filepath.Join(base, path)
			must(t, os.WriteFile(full, []byte("changed meanwhile"), 0o644))
			must(t, os.Chtimes(full, time.Now(), time.Now().Add(time.Hour)))
		}
	}

	scenarios := []struct {
		name        string
		left, right files
		// prepare runs in base, which holds left, right and outside, before the plan is made,
		// and meanwhile after it.
		prepare   func(t *testing.T, base string)
		meanwhile func(t *testing.T, base string)
		change    Change
		paths     []string

		planned, overwritten, absent, equal, refused int
		done, failed                                 int
		reason                                       error
		// The expected contents. nil is what the directory started with.
		expectedLeft, expectedRight files
	}{
		{
			name:   "overwrites and creates with directories",
			left:   files{"a": "new", "deep/er/b": "b"},
			right:  files{"a": "old"},
			change: toRight, paths: []string{"a", "deep/er/b"},
			planned: 2, overwritten: 1, done: 2,
			expectedRight: files{"a": "new", "deep/er/b": "b"},
		},
		{
			name: "copies right to left, links as links",
			left: files{"file": "x", "link": "->old"},
			// The link leads to nothing, so it can't have been followed.
			right:  files{"file": "->nowhere", "link": "->new", "added": "->../outside"},
			change: toLeft, paths: []string{"file", "link", "added"},
			planned: 3, overwritten: 2, done: 3,
			expectedLeft: files{"file": "->nowhere", "link": "->new", "added": "->../outside"},
		},
		{
			name:   "a file replaces a link without writing through it",
			left:   files{"a": "new"},
			right:  files{"a": "->../outside/f"},
			change: toRight, paths: []string{"a"},
			planned: 1, overwritten: 1, done: 1,
			expectedRight: files{"a": "new"},
		},
		{
			name:   "source missing and equal are left alone",
			left:   files{"same": "s"},
			right:  files{"same": "s", "only": "r"},
			change: toRight, paths: []string{"only", "same", "gone"},
			absent: 2, equal: 1,
		},
		{
			name:   "equal is not deleted",
			left:   files{"same": "s"},
			right:  files{"same": "s"},
			change: deleteLeft, paths: []string{"same"},
			equal: 1,
		},
		{
			name:      "source changed since the confirmation",
			left:      files{"a": "new", "b": "b"},
			right:     files{"a": "old"},
			meanwhile: later("left/a"), change: toRight, paths: []string{"a", "b"},
			planned: 2, overwritten: 1, done: 1, failed: 1, reason: ErrChanged,
			expectedLeft:  files{"a": "changed meanwhile", "b": "b"},
			expectedRight: files{"a": "old", "b": "b"},
		},
		{
			name:      "destination changed since the confirmation",
			left:      files{"a": "new"},
			right:     files{"a": "old"},
			meanwhile: later("right/a"), change: toRight, paths: []string{"a"},
			planned: 1, overwritten: 1, failed: 1, reason: ErrChanged,
			expectedRight: files{"a": "changed meanwhile"},
		},
		{
			name:      "destination appeared since the confirmation",
			left:      files{"a": "new"},
			right:     files{},
			meanwhile: later("right/a"), change: toRight, paths: []string{"a"},
			planned: 1, failed: 1, reason: ErrChanged,
			expectedRight: files{"a": "changed meanwhile"},
		},
		{
			name:      "a file to delete changed since the confirmation",
			left:      files{"a": "a"},
			right:     files{},
			meanwhile: later("left/a"), change: deleteLeft, paths: []string{"a"},
			planned: 1, failed: 1, reason: ErrChanged,
			expectedLeft: files{"a": "changed meanwhile"},
		},
		{
			name:   "destination is a directory",
			left:   files{"a": "file"},
			right:  files{"a/below": "kept"},
			change: toRight, paths: []string{"a"},
			refused: 1, reason: ErrDirectory,
		},
		{
			name:   "destination's parent is a link leading outside",
			left:   files{"dir/f": "new"},
			right:  files{"dir": "->../outside"},
			change: toRight, paths: []string{"dir/f"},
			refused: 1, reason: ErrBlocked,
		},
		{
			name:   "a file behind a link is not deleted",
			left:   files{},
			right:  files{"dir": "->../outside"},
			change: deleteRight, paths: []string{"dir/f"},
			absent: 1,
		},
		{
			name:  "parent became a link since the confirmation",
			left:  files{"dir/f": "new"},
			right: files{},
			meanwhile: func(t *testing.T, base string) {
				t.Helper()
				must(t, os.Symlink("../outside", filepath.Join(base, "right/dir")))
			},
			change: toRight, paths: []string{"dir/f"},
			planned: 1, failed: 1, reason: ErrChanged,
			expectedRight: files{"dir": "->../outside"},
		},
		{
			name:  "unreadable source leaves the destination whole",
			left:  files{"deep/a": "new", "b": "b"},
			right: files{"b": "old"},
			prepare: func(t *testing.T, base string) {
				t.Helper()
				if os.Getuid() == 0 {
					t.Skip("root reads everything")
				}
				must(t, os.Chmod(filepath.Join(base, "left/b"), 0))
			},
			change: toRight, paths: []string{"b", "deep/a"},
			planned: 2, overwritten: 1, done: 1, failed: 1, reason: fs.ErrPermission,
			expectedLeft:  files{"deep/a": "new", "b": "unreadable"},
			expectedRight: files{"deep/a": "new", "b": "old"},
		},
		{
			name:   "delete removes the directories that it emptied",
			left:   files{"a/b/c": "c", "a/b/d": "d", "kept/x/y": "y", "kept/unlisted": "u", "top": "t"},
			right:  files{},
			change: deleteLeft, paths: []string{"a/b/c", "a/b/d", "kept/x/y", "top"},
			planned: 4, done: 4,
			expectedLeft: files{"kept/unlisted": "u"},
		},
		{
			name:   "delete leaves the compared directory",
			left:   files{},
			right:  files{"a/b": "b"},
			change: deleteRight, paths: []string{"a/b"},
			planned: 1, done: 1,
			expectedRight: files{},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			base := t.TempDir()
			roots := [2]string{filepath.Join(base, "left"), filepath.Join(base, "right")}
			tree(t, roots[0], s.left)
			tree(t, roots[1], s.right)
			tree(t, filepath.Join(base, "outside"), files{"f": "outside"})
			if s.prepare != nil {
				s.prepare(t, base)
			}

			plan := Prepare(roots, s.paths, s.change)
			assert.Equal(t, []int{s.planned, s.overwritten, s.absent, s.equal, s.refused},
				[]int{len(plan.Files), plan.Overwritten, plan.Absent, plan.Equal, len(plan.Refused)})
			if s.meanwhile != nil {
				s.meanwhile(t, base)
			}
			report := plan.Apply()

			assert.Equal(t, []int{s.done, s.failed}, []int{report.Done, report.Failed})
			first := report.First
			if s.refused > 0 {
				first = plan.Refused[0]
			}
			if s.reason == nil {
				assert.NoError(t, first)
			} else {
				assert.ErrorIs(t, first, s.reason)
			}
			for i, expected := range []files{s.expectedLeft, s.expectedRight} {
				if expected == nil {
					expected = [2]files{s.left, s.right}[i]
				}
				// Also shows that no temporary file or directory is left.
				found := contents(t, roots[i])
				delete(found, "")
				assert.Equal(t, expected, found, []string{"left", "right"}[i])
				assert.DirExists(t, roots[i])
			}
			assert.Equal(t, files{"f": "outside"}, contents(t, filepath.Join(base, "outside")))
		})
	}
}

func TestApplyModes(t *testing.T) {
	roots := [2]string{t.TempDir(), t.TempDir()}
	for path, mode := range map[string]fs.FileMode{"kept": 0o755, "new": 0o751, "private/f": 0o600} {
		tree(t, roots[0], map[string]string{path: "left"})
		must(t, os.Chmod(filepath.Join(roots[0], path), mode))
	}
	must(t, os.Chmod(filepath.Join(roots[0], "private"), 0o700))
	tree(t, roots[1], map[string]string{"kept": "right"})
	must(t, os.Chmod(filepath.Join(roots[1], "kept"), 0o640))

	report := Prepare(roots, []string{"kept", "new", "private/f"}, Change{Side: 1}).Apply()

	assert.Equal(t, Report{Done: 3}, report)
	for path, mode := range map[string]fs.FileMode{"kept": 0o640, "new": 0o751, "private/f": 0o600, "private": 0o700} {
		info, err := os.Stat(filepath.Join(roots[1], path))
		must(t, err)
		assert.Equal(t, mode, info.Mode().Perm(), path)
	}
}

// With one compared directory inside the other, a copy works from its list and so does not grow,
// and a deletion does not remove the inner directory.
func TestApplyNested(t *testing.T) {
	outer := t.TempDir()
	inner := filepath.Join(outer, "inner")
	tree(t, inner, map[string]string{"f": "inner"})

	report := Prepare([2]string{outer, inner}, []string{"inner/f"}, Change{Side: 1}).Apply()
	assert.Equal(t, Report{Done: 1}, report)
	assert.Equal(t, map[string]string{"f": "inner", "inner/f": "inner"}, contents(t, inner))

	// The inner f differs from itself one level down, as the list would have to say.
	tree(t, inner, map[string]string{"inner/f": "changed"})
	report = Prepare([2]string{outer, inner}, []string{"inner/f", "inner/inner/f"}, Change{Side: 0, Delete: true}).Apply()
	assert.Equal(t, Report{Done: 2}, report)
	assert.Equal(t, map[string]string{"inner/": ""}, contents(t, outer))
}

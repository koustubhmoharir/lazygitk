package dirdiff

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

// tree makes the files under dir: a value that starts with "->" is a link to what follows.
func tree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	must(t, os.MkdirAll(dir, 0o755))
	for name, content := range files {
		path := filepath.Join(dir, name)
		must(t, os.MkdirAll(filepath.Dir(path), 0o755))
		if target, link := strings.CutPrefix(content, "->"); link {
			must(t, os.Symlink(target, path))
		} else {
			must(t, os.WriteFile(path, []byte(content), 0o644))
		}
	}
}

// must ends the test when a step of its setup fails.
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{
		"-c", "user.name=a", "-c", "user.email=a@b", "-c", "protocol.file.allow=always",
	}, args...)...)
	cmd.Dir = dir
	// The test points GIT_DIR nowhere, to see that the comparison ignores it.
	cmd.Env = slices.DeleteFunc(os.Environ(), func(variable string) bool { return strings.HasPrefix(variable, "GIT_DIR=") })
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

// snapshot is every path under dir with its modification time, .git included.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	paths := map[string]string{}
	must(t, filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return fs.SkipDir
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		paths[path] = info.ModTime().String()
		return nil
	}))
	return paths
}

func TestCompare(t *testing.T) {
	// Git must not find the repository that the temporary directory may be in.
	base := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", base)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_DIR", filepath.Join(base, "nowhere"))

	type files = map[string]string
	scenarios := []struct {
		name  string
		left  files
		right files
		// setup runs in base, which holds left and right.
		setup    func(t *testing.T, base string)
		compared [2]string
		expected []string
	}{
		{
			name:     "size, bytes and missing sides",
			left:     files{"same": "a", "size": "a", "bytes": "a", "gone": "a", "d/x": "1"},
			right:    files{"same": "a", "size": "ab", "bytes": "b", "new": "a", "d/x": "2"},
			expected: []string{"M bytes", "M d/x", "D gone", "A new", "M size"},
		},
		{
			name:     "ignored on one side, on both, and by a nested .gitignore",
			left:     files{".gitignore": "*.log\n", "a.log": "1", "both.tmp": "1", "d/.gitignore": "x\n", "d/x": "1"},
			right:    files{".gitignore": "*.tmp\n", "a.log": "2", "both.tmp": "2", "b.log": "1", "d/x": "2", "d/.gitignore": "x\n"},
			expected: []string{"M .gitignore", "M a.log", "A b.log", "M both.tmp"},
		},
		{
			name:  "a tracked file is listed though ignored, and Git's other excludes apply",
			left:  files{".gitignore": "*.log\n", "kept.log": "1", "junk.log": "1", "excluded": "1"},
			right: files{".gitignore": "*.log\n", "junk.log": "2"},
			setup: func(t *testing.T, base string) {
				t.Helper()
				left := filepath.Join(base, "left")
				git(t, left, "init", "-q")
				git(t, left, "add", "-f", "kept.log")
				must(t, os.WriteFile(filepath.Join(left, ".git/info/exclude"), []byte("excluded\n"), 0o644))
			},
			expected: []string{"D kept.log"},
		},
		{
			name:  "nested repository and submodules",
			left:  files{"nested/a": "1", "nested/.gitignore": "i\n", "nested/i": "1"},
			right: files{"nested/a": "2", "sub/f": "2", "empty/f": "2"},
			setup: func(t *testing.T, base string) {
				t.Helper()
				left := filepath.Join(base, "left")
				git(t, left, "init", "-q")
				git(t, filepath.Join(left, "nested"), "init", "-q")
				origin := filepath.Join(base, "origin")
				tree(t, origin, files{"f": "1"})
				git(t, origin, "init", "-q")
				git(t, origin, "add", "f")
				git(t, origin, "commit", "-qm", "f")
				git(t, left, "submodule", "add", "-q", origin, "sub")
				git(t, left, "submodule", "add", "-q", origin, "empty")
				git(t, left, "submodule", "deinit", "-q", "-f", "empty")
				tree(t, filepath.Join(left, "empty"), files{"g": "1"})
			},
			expected: []string{"D .gitmodules", "A empty/f", "D empty/g", "D nested/.gitignore", "M nested/a", "M sub/f"},
		},
		{
			name: "a chosen directory that its repository ignores",
			setup: func(t *testing.T, base string) {
				t.Helper()
				tree(t, filepath.Join(base, "repo"), files{
					".gitignore": "build/\n", "build/.gitignore": "skip\n", "build/f": "1", "build/skip": "1",
				})
				git(t, filepath.Join(base, "repo"), "init", "-q")
			},
			right:    files{"f": "2", ".gitignore": "skip\n"},
			compared: [2]string{"repo/build", "right"},
			expected: []string{"M f"},
		},
		{
			name:     "links compare by their target, and are not followed",
			left:     files{"same": "->x", "other": "->x", "file": "->x", "dir": "->d", "d/f": "1", "was/f": "1", "sub": "->d"},
			right:    files{"same": "->x", "other": "->y", "file": "x", "dir": "->e", "d/f": "1", "was": "->d", "sub/f": "1"},
			expected: []string{"M dir", "M file", "M other", "D sub", "A sub/f", "A was", "D was/f"},
		},
		{
			name:     "file against directory",
			left:     files{"p": "1"},
			right:    files{"p/x": "1"},
			expected: []string{"D p", "A p/x"},
		},
		{
			name:  "a pipe is skipped",
			left:  files{"p": "1", "f": "1"},
			right: files{"f": "1"},
			setup: func(t *testing.T, base string) {
				t.Helper()
				must(t, syscall.Mkfifo(filepath.Join(base, "right/p"), 0o644))
				must(t, syscall.Mkfifo(filepath.Join(base, "right/q"), 0o644))
			},
			expected: nil,
		},
	}

	for i, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			dir := filepath.Join(base, string(rune('a'+i)))
			tree(t, filepath.Join(dir, "left"), scenario.left)
			tree(t, filepath.Join(dir, "right"), scenario.right)
			if scenario.setup != nil {
				scenario.setup(t, dir)
			}
			compared := scenario.compared
			if compared[0] == "" {
				compared = [2]string{"left", "right"}
			}
			before := snapshot(t, dir)

			result, err := Compare(context.Background(), filepath.Join(dir, compared[0]), filepath.Join(dir, compared[1]))

			must(t, err)
			var actual []string
			for _, entry := range result.Entries {
				actual = append(actual, entry.Status+" "+entry.Path)
			}
			assert.Equal(t, scenario.expected, actual)
			assert.Zero(t, result.Unreadable, result.Reason)
			assert.Equal(t, before, snapshot(t, dir))
		})
	}

	t.Run("unreadable", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root reads everything")
		}
		dir := filepath.Join(base, "unreadable")
		tree(t, filepath.Join(dir, "left"), files{"f": "1", "d/x": "1", "ok": "1"})
		tree(t, filepath.Join(dir, "right"), files{"f": "2", "d/x": "1", "ok": "2"})
		for _, path := range []string{"left/f", "right/d"} {
			must(t, os.Chmod(filepath.Join(dir, path), 0))
			t.Cleanup(func() { _ = os.Chmod(filepath.Join(dir, path), 0o755) })
		}

		result, err := Compare(context.Background(), filepath.Join(dir, "left"), filepath.Join(dir, "right"))

		must(t, err)
		assert.Equal(t, []Entry{{"d/x", Modified}, {"f", Modified}, {"ok", Modified}}, result.Entries)
		assert.Equal(t, 2, result.Unreadable)
		assert.Contains(t, result.Reason, "denied")
	})

	t.Run("cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := Compare(ctx, base, t.TempDir())

		assert.ErrorIs(t, err, context.Canceled)
	})
}

package filetree

import "testing"

func TestGlob(t *testing.T) {
	cases := []struct {
		pattern, path string
		want          bool
	}{
		{"", "a", true},
		{"*.go", "a/b.go", true},
		{"*.go", "a/b.GO", false},
		{"src/*.go", "src/a.go", true},
		{"src/*.go", "x/src/a.go", false},
		{"**/generated/**", "generated/a", true},
		{"**/generated/**", "a/generated/b/c", true},
		{"!*.pb.go *.go *.mod", "a.pb.go", false},
		{"*.go *.mod", "dir/go.mod", true},
		{"*.go !test*", "x/test.go", false},
		{"!*.go", "a.txt", true},
		{"\"my file\"", "x/my file", true},
		{"[!a-z].go", "1.go", true},
		{"pkg/**/foo", "pkg/foo", true},
		{"pkg/**/foo", "pkg/a/b/foo", true},
		{"pkg/**", "pkg", false},
		{"pkg/**", "pkg/a\nb", true},
		{"pkg/**/**/foo", "pkg/a/foo", true},
		{"**/**/foo", "foo", true},
		{"a/[!x]/b", "a///b", false},
		{"[\\]", "\\", true},
	}

	for _, c := range cases {
		g, err := CompileGlob(c.pattern)
		if err != nil {
			t.Fatal(err)
		}
		if got := g.Matches(c.path); got != c.want {
			t.Errorf("%q on %q = %v", c.pattern, c.path, got)
		}
	}
	for _, s := range []string{"\"oops", "[abc", "!", "a//b"} {
		if _, err := CompileGlob(s); err == nil {
			t.Errorf("expected error for %q", s)
		}
	}
}

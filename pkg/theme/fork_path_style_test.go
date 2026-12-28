package theme

import (
	"testing"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/stretchr/testify/assert"
	"github.com/xo/terminfo"
)

// forceColours makes the styles write their escape codes, which they don't in a test that
// isn't run on a terminal.
func forceColours(t *testing.T) {
	t.Helper()
	previous := color.ForceSetColorLevel(terminfo.ColorLevelMillions)
	t.Cleanup(func() { color.ForceSetColorLevel(previous) })
}

func TestPathStylesFile(t *testing.T) {
	forceColours(t)

	base := style.FgMagenta
	file := base.MergeStyle(rgbStyle("#d6cc94"))
	code := base.MergeStyle(rgbStyle("#61afef"))
	archive := base.MergeStyle(rgbStyle("#c98f62"))

	for _, tc := range []struct {
		path     string
		expected string
	}{
		{"pkg/theme/theme.go", base.Sprint("pkg/theme/") + file.Sprint("theme") + code.Sprint(".go")},
		{"theme.go", file.Sprint("theme") + code.Sprint(".go")},
		{"Program.CS", file.Sprint("Program") + code.Sprint(".CS")},
		{"a.tar.gz", file.Sprint("a.tar") + archive.Sprint(".gz")},
		{"notes.qqq", file.Sprint("notes") + file.Sprint(".qqq")},
		{"Makefile", file.Sprint("Makefile")},
		{".gitignore", file.Sprint(".gitignore")},
		{"src/.gitignore", base.Sprint("src/") + file.Sprint(".gitignore")},
		{"v1.2/README", base.Sprint("v1.2/") + file.Sprint("README")},
		{"données/été.go", base.Sprint("données/") + file.Sprint("été") + code.Sprint(".go")},
		{"src/nested.d/", base.Sprint("src/") + base.MergeStyle(rgbStyle("#a6cfa4")).Sprint("nested.d/")},
		{"", ""},
	} {
		actual := NewPathStyles(false).File(tc.path, base)
		assert.Equal(t, tc.expected, actual, "path %q", tc.path)
		assert.Equal(t, tc.path, sgrPattern.ReplaceAllString(actual, ""), "path %q", tc.path)
	}
}

func TestPathStylesFolder(t *testing.T) {
	forceColours(t)

	base := style.FgMagenta
	folder := base.MergeStyle(rgbStyle("#a6cfa4"))

	for _, tc := range []struct {
		path     string
		expected string
	}{
		{"pkg", folder.Sprint("pkg")},
		{"pkg/", folder.Sprint("pkg/")},
		{"pkg/theme", base.Sprint("pkg/") + folder.Sprint("theme")},
		{"pkg/theme/", base.Sprint("pkg/") + folder.Sprint("theme/")},
		{"a//b//", base.Sprint("a//") + folder.Sprint("b//")},
		{"/", folder.Sprint("/")},
		{"/srv", base.Sprint("/") + folder.Sprint("srv")},
		{"v1.go", folder.Sprint("v1.go")},
		{"données/été", base.Sprint("données/") + folder.Sprint("été")},
		{"", ""},
	} {
		actual := NewPathStyles(false).Folder(tc.path, base)
		assert.Equal(t, tc.expected, actual, "path %q", tc.path)
		assert.Equal(t, tc.path, sgrPattern.ReplaceAllString(actual, ""), "path %q", tc.path)
	}
}

func TestPathStylesLeaveTheFoldersPlainOverAPlainBase(t *testing.T) {
	forceColours(t)

	assert.Equal(t, "pkg/"+rgbStyle("#a6cfa4").Sprint("theme"), NewPathStyles(false).Folder("pkg/theme", style.New()))
}

func TestPathStylesKeepTheBoldOfTheBase(t *testing.T) {
	forceColours(t)

	bold := style.AttrBold
	paths := NewPathStyles(false)

	assert.Equal(t,
		bold.Sprint("a/")+rgbStyle("#d6cc94").SetBold().Sprint("b")+rgbStyle("#61afef").SetBold().Sprint(".go"),
		paths.File("a/b.go", bold))
	assert.Equal(t, bold.Sprint("a/")+rgbStyle("#a6cfa4").SetBold().Sprint("b"), paths.Folder("a/b", bold))
}

func TestPathStylesFollowTheBackground(t *testing.T) {
	forceColours(t)

	base := style.New()
	dark, light := NewPathStyles(false), NewPathStyles(true)

	assert.Equal(t, rgbStyle("#d6cc94").Sprint("b")+rgbStyle("#3fd0c9").Sprint(".json"), dark.File("b.json", base))
	assert.Equal(t, rgbStyle("#6b5e12").Sprint("b")+rgbStyle("#00706c").Sprint(".json"), light.File("b.json", base))
	assert.Equal(t, rgbStyle("#a6cfa4").Sprint("b"), dark.Folder("b", base))
	assert.Equal(t, rgbStyle("#2b6633").Sprint("b"), light.Folder("b", base))
}

func TestEveryFileKindHasAColourOfItsOwn(t *testing.T) {
	for _, lightBackground := range []bool{false, true} {
		paths := NewPathStyles(lightBackground)
		assert.Equal(t, paths.file, paths.extensions[FileKindOther])
		for kind := FileKindOther + 1; kind < fileKindCount; kind++ {
			assert.NotEqual(t, style.TextStyle{}, paths.extensions[kind], "kind %d", kind)
			assert.NotEqual(t, paths.file, paths.extensions[kind], "kind %d", kind)
		}
	}
}

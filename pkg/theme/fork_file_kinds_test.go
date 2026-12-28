package theme

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The cases are those of FileCategoryTests in the cmdr repository.
func TestFileKindOf(t *testing.T) {
	for extension, expected := range map[string]FileKind{
		".cs":     FileKindCode,
		".CS":     FileKindCode,
		".Json":   FileKindData,
		".zip":    FileKindArchive,
		".sh":     FileKindScript,
		".csproj": FileKindProject,
		".md":     FileKindText,
		".pdf":    FileKindDocument,
		".png":    FileKindMedia,
		".log":    FileKindGenerated,
		".qqq":    FileKindOther,
		"":        FileKindOther,
	} {
		assert.Equal(t, expected, FileKindOf(extension), "extension %q", extension)
	}
}

func TestExtensionOf(t *testing.T) {
	for name, expected := range map[string]string{
		"notes.txt":  ".txt",
		"Program.CS": ".CS",
		"a.tar.gz":   ".gz",
		".gitignore": "",
		".env.local": ".local",
		"Makefile":   "",
		"a.":         "",
		"..":         "",
		"":           "",
	} {
		assert.Equal(t, expected, ExtensionOf(name), "name %q", name)
	}
}

func TestATarGzIsAnArchiveByItsGz(t *testing.T) {
	assert.Equal(t, FileKindArchive, FileKindOf(ExtensionOf("a.tar.gz")))
}

func TestEveryExtensionHasOneKind(t *testing.T) {
	seen := map[string]bool{}
	for kind, extensions := range fileKindExtensions {
		if FileKind(kind) == FileKindOther {
			assert.Empty(t, extensions)
			continue
		}
		assert.NotEmpty(t, extensions, "kind %d", kind)
		for _, extension := range strings.Fields(extensions) {
			assert.False(t, seen[extension], "%q is listed twice", extension)
			assert.Equal(t, strings.ToLower(extension), extension)
			seen[extension] = true
		}
	}
}

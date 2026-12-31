package highlight

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// lexerName returns the chroma name of the lexer that ForFile gives, or "" for plain text.
func lexerName(lexer *Lexer) string {
	if lexer == nil {
		return ""
	}
	return lexer.chroma.Config().Name
}

func TestForFileByName(t *testing.T) {
	for _, c := range []struct {
		name, path, firstLine, want string
	}{
		// Our corrections, by name and by extension, without regard to case.
		{"go.mod", "go.mod", "", "Go Module"},
		{"go.work", "go.work", "", "Go Module"},
		{"go.mod in a folder", "pkg/x/go.mod", "", "Go Module"},
		{"go.mod in capitals", "GO.MOD", "", "Go Module"},
		{"props", "Directory.Build.props", "", "XML"},
		{"slnx in capitals", "App.SLNX", "", "XML"},
		{"xshd", "rules.xshd", "", "XML"},
		{"plist", "Info.plist", "", "XML"},
		{"vbproj", "App.vbproj", "", "XML"},
		{"ipynb", "analysis.ipynb", "", "JSON"},
		{"geojson", "map.geojson", "", "JSON"},
		{"code-workspace", "project.code-workspace", "", "JSON"},
		{"jsonc, which chroma has", "tsconfig.jsonc", "", "JSON"},
		{"csproj, which chroma has", "App.csproj", "", "XML"},

		// Chroma's names, as they are.
		{"go", "main.go", "", "Go"},
		{"Makefile", "Makefile", "", "Makefile"},
		{"a capital S is ARM assembly", "boot.S", "", "ArmAsm"},
		{"a small s is ARM assembly", "boot.s", "", "ArmAsm"},
		{"a capital C is C++", "x.C", "", "C++"},
		{"a small c is C", "x.c", "", "C"},
		{"a capital R is R", "plot.R", "", "R"},

		// Chroma's names without regard to case.
		{"capitalised extension", "MAIN.GO", "", "Go"},
		{"markdown in capitals", "readme.MD", "", "markdown"},
		{"makefile in small letters", "makefile", "", "Makefile"},
		{"Dockerfile in capitals", "DOCKERFILE", "", "Docker"},
		{"ignored suffix", "main.GO.BAK", "", "Go"},

		// Precedence: our corrections, then chroma's names, then the same without regard to case, then the first line.
		{"a correction over chroma's answer", "go.mod", "", "Go Module"},
		{"chroma's name over the first line", "x.py", "#!/bin/sh", "Python"},
		{"the case that chroma has over the other", "x.s", "#!/bin/sh", "ArmAsm"},
		{"a name over the first line", "Makefile", "#!/bin/sh", "Makefile"},
		{"capitals over the first line", "MAIN.GO", "#!/bin/sh", "Go"},

		// Scripts with no name that says their language.
		{"sh", "deploy", "#!/bin/sh", "Bash"},
		{"env python3", "run", "#!/usr/bin/env python3", "Python"},
		{"env with options", "run", "#!/usr/bin/env -S python3 -u", "Python"},
		{"a version", "run", "#!/usr/bin/env python3.11", "Python"},
		{"a version of python2 is python 2", "run", "#!/usr/bin/python2", "Python 2"},
		{"variables before env's interpreter", "run", "#!/usr/bin/env FOO=1 ruby", "Ruby"},
		{"a byte order mark", "run", "\uFEFF#!/bin/sh", "Bash"},
		{"a space after the marks", "run", "#! /bin/sh", "Bash"},
		{"an exe", "run", "#!/usr/bin/python.exe", "Python"},
		{"dash, which chroma doesn't know", "run", "#!/bin/dash", "Bash"},
		{"node", "run", "#!/usr/bin/env node", "JavaScript"},
		{"deno", "run", "#!/usr/bin/env deno run", "TypeScript"},
		{"tclsh", "run", "#!/usr/bin/env tclsh", "Tcl"},
		{"Rscript", "run", "#!/usr/bin/Rscript", "R"},
		{"osascript", "run", "#!/usr/bin/osascript", "AppleScript"},
		{"awk", "run", "#!/usr/bin/env awk -f", "Awk"},
		{"pwsh", "run", "#!/usr/bin/env pwsh", "PowerShell"},
		{"make", "run", "#!/usr/bin/make -f", "Makefile"},
		{"sed", "run", "#!/bin/sed -f", "Sed"},

		// Plain text: names that are no language, and interpreters that are not known or are an extension.
		{"an unknown extension", "notes.unknownext", "", ""},
		{"a name with no language", "LICENSE", "", ""},
		{"a first line that is not a script", "notes", "hello", ""},
		{"a bare marks", "run", "#!", ""},
		{"no interpreter", "run", "#!/usr/bin/env", ""},
		{"an unknown interpreter", "run", "#!/usr/bin/env busybox", ""},
		{"an extension is not an interpreter", "run", "#!/usr/bin/env mod", ""},
		{"a name is not a version", "run", "#!/usr/bin/env python3.11.x", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, lexerName(ForFile(c.path, c.firstLine, nil)))
		})
	}
}

// Every pattern of chroma's, made into a name, alone and with one of a few suffixes in turn, has the lexer that chroma
// gives it.
func TestMatchNameIsChromas(t *testing.T) {
	example := strings.NewReplacer("*", "x", "[345]", "4", "[bp]", "b", "[1-9]", "3", "[gs]", "s")
	suffixes := []string{"~", ".in", ".bak", ".unknown"}
	var names []string
	for _, lexer := range lexers.GlobalLexerRegistry.Lexers {
		for _, glob := range slices.Concat(lexer.Config().Filenames, lexer.Config().AliasFilenames) {
			name := example.Replace(glob)
			names = append(names, name, name+suffixes[len(names)/2%len(suffixes)])
		}
	}
	// Chroma takes milliseconds for a name.
	for i, some := range lo.Chunk(names, len(names)/4+1) {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			for _, name := range some {
				assert.True(t, lexers.Match(name) == matchName(name, false), name)
			}
		})
	}
}

func BenchmarkForFileNewName(b *testing.B) {
	for b.Loop() {
		lexerForName("LICENSE")
	}
}

// Only the file's name is looked up in the cache, so the same name in two folders is the same lexer.
func TestForFileCachesByName(t *testing.T) {
	assert.Same(t, ForFile("a/Makefile", "", nil), ForFile("b/Makefile", "#!/bin/sh", nil))
	assert.Same(t, ForFile("x.go", "", nil), ForFile("y/x.go", "hello", nil))
	assert.Nil(t, ForFile("notes.unknownext", "", nil))
	assert.Nil(t, ForFile("notes.unknownext", "hello", nil))
}

// The cache is emptied when it is full, so it cannot grow without bound.
func TestNameCacheIsBounded(t *testing.T) {
	for i := range maxCachedNames + 5 {
		nameCache.put("name"+strconv.Itoa(i), nil)
	}
	assert.LessOrEqual(t, len(nameCache.lexers), maxCachedNames)
	_, ok := nameCache.get("name" + strconv.Itoa(maxCachedNames+4))
	assert.True(t, ok, "the names after the reset are kept")
}

func BenchmarkForFileCachedName(b *testing.B) {
	for range b.N {
		ForFile("some/dir/main.go", "", nil)
	}
}

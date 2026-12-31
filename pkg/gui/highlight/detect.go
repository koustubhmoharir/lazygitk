// Fork: the language of a file is found here, and not by lexers.Match alone. Our corrections come first, then
// chroma's file names, then the same names without regard to case, and then the interpreter of a script.
package highlight

import (
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/samber/lo"
)

// corrected are the lexers for the file names, without regard to case, and the extensions (with their dots), that
// chroma gives the wrong answer for, or none. The XML and JSON lexers are chroma's own, found by name.
var corrected = sync.OnceValue(func() map[string]chroma.Lexer {
	xml := lexerNamed("XML")
	json := lexerNamed("JSON")
	m := map[string]chroma.Lexer{"go.mod": goModLexer, "go.work": goModLexer}
	for _, ext := range []string{
		".props", ".targets", ".slnx", ".xshd", ".vbproj", ".filters", ".nuspec", ".resx",
		".config", ".xaml", ".axaml", ".plist",
	} {
		m[ext] = xml
	}
	for _, ext := range []string{".ipynb", ".code-workspace", ".webmanifest", ".geojson"} {
		m[ext] = json
	}
	return m
})

// interpreters are the names of interpreters that chroma has no name or alias for, with the name of the lexer of
// their language. The names are in lower case.
var interpreters = map[string]string{
	"dash":      "Bash",
	"node":      "JavaScript",
	"nodejs":    "JavaScript",
	"deno":      "TypeScript",
	"bun":       "TypeScript",
	"ts-node":   "TypeScript",
	"tclsh":     "Tcl",
	"rscript":   "R",
	"osascript": "AppleScript",
}

// ignoredSuffixes are the suffixes of backup and template files, which chroma's matching ignores. Chroma keeps
// its list unexported, so this one is a copy of it.
var ignoredSuffixes = []string{
	"~", ".bak", ".old", ".orig", ".dpkg-dist", ".dpkg-old", ".ucf-dist", ".ucf-new", ".ucf-old",
	".rpmnew", ".rpmorig", ".rpmsave", ".in",
}

// maxCachedNames bounds the names that nameLexer keeps. A name that is dropped is found again, which takes
// milliseconds, so the cache is simply emptied when it is full.
const maxCachedNames = 2048

// nameCache keeps the lexer of each name that nameLexer has found, and is used from several goroutines.
var nameCache = &lexerCache{lexers: map[string]*Lexer{}}

type lexerCache struct {
	sync.Mutex
	// lexers holds the lexer of each name, or nil for a name that is no language's.
	lexers map[string]*Lexer
}

func (c *lexerCache) get(name string) (lexer *Lexer, ok bool) {
	c.Lock()
	defer c.Unlock()
	lexer, ok = c.lexers[name]
	return lexer, ok
}

func (c *lexerCache) put(name string, lexer *Lexer) {
	c.Lock()
	defer c.Unlock()
	if len(c.lexers) >= maxCachedNames {
		c.lexers = map[string]*Lexer{}
	}
	c.lexers[name] = lexer
}

// ForFile returns the lexer for the file at path, or nil when the file is plain text. A choice in choices for the
// file's key is used first; otherwise the lexer is found from the name, and then from the interpreter that
// firstLine names, which is empty when it is not known. The lexer of a name is cached, so that a page of many
// files costs little.
func ForFile(path, firstLine string, choices *Choices) *Lexer {
	// Fork: a choice made for the file's key comes before everything else. A name that this version does not
	// know is no choice, so the file is detected as it would be without one.
	if language, ok := choices.Language(KeyOf(path)); ok {
		if lexer, known := choiceLexer(language); known {
			return lexer
		}
	}
	if lexer := nameLexer(filepath.Base(path)); lexer != nil {
		return lexer
	}
	return interpreterLexer(firstLine)
}

// nameLexer returns the lexer for a file name, or nil. Its result is kept by the name, since the lexer of a file
// name does not depend on the file's text.
func nameLexer(name string) *Lexer {
	if lexer, ok := nameCache.get(name); ok {
		return lexer
	}
	var lexer *Lexer
	if chromaLexer := lexerForName(name); chromaLexer != nil {
		lexer = ForLexer(chromaLexer)
	}
	nameCache.put(name, lexer)
	return lexer
}

// lexerForName returns the chroma lexer for a file name, from our corrections, then chroma's names, then the
// names without regard to case.
func lexerForName(name string) chroma.Lexer {
	if lexer, ok := corrected()[strings.ToLower(name)]; ok {
		return lexer
	}
	if lexer, ok := corrected()[strings.ToLower(filepath.Ext(name))]; ok {
		return lexer
	}
	if lexer := matchName(name, false); lexer != nil {
		return lexer
	}
	return matchName(strings.ToLower(name), true)
}

// lexerPatterns are the file name patterns of a lexer, each as chroma has it and in lower case. chroma tries the
// aliases of all lexers only when no name matches.
type lexerPatterns struct {
	lexer                      chroma.Lexer
	names, aliases             []string
	foldedNames, foldedAliases []string
}

var allPatterns = sync.OnceValue(func() []lexerPatterns {
	var all []lexerPatterns
	for _, lexer := range lexers.GlobalLexerRegistry.Lexers {
		config := lexer.Config()
		all = append(all, lexerPatterns{
			lexer:         lexer,
			names:         config.Filenames,
			aliases:       config.AliasFilenames,
			foldedNames:   lowerAll(config.Filenames),
			foldedAliases: lowerAll(config.AliasFilenames),
		})
	}
	return all
})

func lowerAll(strs []string) []string {
	lowered := make([]string, len(strs))
	for i, s := range strs {
		lowered[i] = strings.ToLower(s)
	}
	return lowered
}

// matchName gives the lexer that lexers.Match does, or with folded, for a name in lower case, the one it would give
// if the patterns were in lower case too. It takes a fraction of the time: chroma tries each pattern again with each
// of the ignored suffixes, and here the name is tried again without its suffix, if it has one.
func matchName(name string, folded bool) chroma.Lexer {
	names := []string{name}
	for _, suffix := range ignoredSuffixes {
		if stem, ok := strings.CutSuffix(name, suffix); ok {
			names = append(names, stem)
		}
	}
	matches := func(globs []string) bool {
		for _, glob := range globs {
			for _, name := range names {
				if ok, _ := filepath.Match(glob, name); ok {
					return true
				}
			}
		}
		return false
	}
	var byName, byAlias chroma.PrioritisedLexers
	for _, l := range allPatterns() {
		if matches(lo.Ternary(folded, l.foldedNames, l.names)) {
			byName = append(byName, l.lexer)
		} else if matches(lo.Ternary(folded, l.foldedAliases, l.aliases)) {
			byAlias = append(byAlias, l.lexer)
		}
	}
	for _, matched := range []chroma.PrioritisedLexers{byName, byAlias} {
		if len(matched) > 0 {
			sort.Sort(matched)
			return matched[0]
		}
	}
	return nil
}

// interpreterLexer returns the lexer for the language of a script, from the interpreter that its first line
// names, or nil. Only the names and aliases of the lexers are looked up, never file extensions: an interpreter
// called "mod" is no language, though *.mod is one of chroma's patterns.
func interpreterLexer(firstLine string) *Lexer {
	// A byte order mark is not part of the line.
	line, ok := strings.CutPrefix(strings.TrimPrefix(firstLine, "\uFEFF"), "#!")
	if !ok {
		return nil
	}
	words := strings.Fields(line)
	if len(words) == 0 {
		return nil
	}
	name := path.Base(words[0])
	if name == "env" {
		// env's options and the variables set before the interpreter are skipped.
		name = ""
		for _, word := range words[1:] {
			if strings.HasPrefix(word, "-") || strings.Contains(word, "=") {
				continue
			}
			name = path.Base(word)
			break
		}
	}
	name = strings.TrimSuffix(strings.ToLower(name), ".exe")
	chromaLexer := interpreterNamed(name)
	if chromaLexer == nil {
		// A version follows the name, as in python3.11 or node18.
		if trimmed := strings.TrimRight(name, "0123456789."); trimmed != "" {
			chromaLexer = interpreterNamed(trimmed)
		}
	}
	if chromaLexer == nil {
		return nil
	}
	return ForLexer(chromaLexer)
}

// interpreterNamed returns the lexer that has the name, as its name or alias, or that our interpreters map gives it.
func interpreterNamed(name string) chroma.Lexer {
	if lexer, ok := namesAndAliases()[name]; ok {
		return lexer
	}
	if target, ok := interpreters[name]; ok {
		return lexerNamed(target)
	}
	return nil
}

// namesAndAliases maps each lexer's name and alias, in lower case, to the lexer. A name is preferred to an alias.
var namesAndAliases = sync.OnceValue(func() map[string]chroma.Lexer {
	m := map[string]chroma.Lexer{}
	for _, lexer := range lexers.GlobalLexerRegistry.Lexers {
		m[strings.ToLower(lexer.Config().Name)] = lexer
	}
	for _, lexer := range lexers.GlobalLexerRegistry.Lexers {
		for _, alias := range lexer.Config().Aliases {
			if _, ok := m[strings.ToLower(alias)]; !ok {
				m[strings.ToLower(alias)] = lexer
			}
		}
	}
	return m
})

// lexerNamed returns the chroma lexer with the name, which must exist.
func lexerNamed(name string) chroma.Lexer {
	lexer, ok := namesAndAliases()[strings.ToLower(name)]
	if !ok {
		panic("no lexer named " + name)
	}
	return lexer
}

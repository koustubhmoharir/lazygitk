// Fork: the languages that the user chose for files, by extension or by name. See ForFile and choices_file.go.
package highlight

import (
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// PlainText is the language that a file is shown as plain text in. It is also how a choice names plain text.
// It is chroma's name for its plaintext lexer, which the list of languages leaves out.
const PlainText = "plaintext"

// Choices maps the keys of files (see KeyOf) to the languages chosen for them. A value is a language's name, as
// chroma has it, or PlainText. A Choices is never changed: With returns a new one. A nil *Choices has no choices.
type Choices struct {
	languages map[string]string
}

// NewChoices returns the choices of the map, which is copied. It is nil when the map is empty.
func NewChoices(languages map[string]string) *Choices {
	if len(languages) == 0 {
		return nil
	}
	copied := make(map[string]string, len(languages))
	for key, language := range languages {
		copied[key] = language
	}
	return &Choices{languages: copied}
}

// Language returns the language chosen for the key, and whether there is one. The name may be one that this
// version does not know.
func (c *Choices) Language(key string) (string, bool) {
	if c == nil {
		return "", false
	}
	language, ok := c.languages[key]
	return language, ok
}

// Map returns a copy of the choices, for saving. It is empty when there are none.
func (c *Choices) Map() map[string]string {
	copied := map[string]string{}
	if c != nil {
		for key, language := range c.languages {
			copied[key] = language
		}
	}
	return copied
}

// With returns the choices with the key set to the language. An empty language removes the choice, which
// means detecting the language again. It returns c itself when nothing changes, and nil when none is left.
func (c *Choices) With(key, language string) *Choices {
	current, chosen := c.Language(key)
	if language == "" {
		if !chosen {
			return c
		}
	} else if chosen && current == language {
		return c
	}
	changed := c.Map()
	if language == "" {
		delete(changed, key)
	} else {
		changed[key] = language
	}
	return NewChoices(changed)
}

// KeyOf returns the key of a file's path, which the choice for a file applies to: the file's extension in lower
// case, with its dot, or else its name in lower case. Only the last extension counts, and a name whose only dot
// is its first character, such as .gitignore, has no extension.
func KeyOf(path string) string {
	base := strings.ToLower(filepath.Base(path))
	if ext, ok := extensionOf(base); ok {
		return ext
	}
	return base
}

// HasExtension reports whether the file's key is an extension, rather than its name.
func HasExtension(path string) bool {
	_, ok := extensionOf(strings.ToLower(filepath.Base(path)))
	return ok
}

// extensionOf returns the extension of a base name, which is in lower case, and whether it has one.
func extensionOf(base string) (string, bool) {
	ext := filepath.Ext(base)
	if len(ext) <= 1 || ext == base {
		return "", false
	}
	return ext, true
}

// languageLexers maps the name of each language that the menu offers to its lexer, Go Module included.
var languageLexers = sync.OnceValue(func() map[string]chroma.Lexer {
	m := map[string]chroma.Lexer{goModLexer.Config().Name: goModLexer}
	for _, lexer := range lexers.GlobalLexerRegistry.Lexers {
		if name := lexer.Config().Name; !isPlainName(name) {
			if _, ok := m[name]; !ok {
				m[name] = lexer
			}
		}
	}
	return m
})

// isPlainName reports whether a chroma name is one that "Plain text" stands for.
func isPlainName(name string) bool {
	return name == PlainText || name == lexers.Fallback.Config().Name
}

// languageNames is the sorted list of the names of the languages, which is worked out once.
var languageNames = sync.OnceValue(func() []string {
	names := make([]string, 0, len(languageLexers()))
	for name := range languageLexers() {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		if a, b := strings.ToLower(names[i]), strings.ToLower(names[j]); a != b {
			return a < b
		}
		return names[i] < names[j]
	})
	return names
})

// Languages returns the names of the languages that can be chosen, sorted without regard to case, each once.
// Plain text is not among them: it is the choice that stands for none.
func Languages() []string {
	return append([]string(nil), languageNames()...)
}

// choiceLexer returns the lexer of a language's name, and whether the name is known. PlainText is known, and
// has no lexer. Names are compared exactly, as they are saved.
func choiceLexer(name string) (*Lexer, bool) {
	if name == PlainText {
		return nil, true
	}
	lexer, ok := languageLexers()[name]
	if !ok {
		return nil, false
	}
	return ForLexer(lexer), true
}

// FileLanguage is the language of a file's text as the renderer that shows it found it: the one that is
// detected without a choice, and the one that is used, which a choice for the file may change. The names are
// chroma's, or PlainText.
type FileLanguage struct {
	Detected, Applied string
}

// Language returns the lexer that ForFile gives for the file, with the choices, and what the file's language
// is both with them and without them. A renderer uses it to record what it found, so that the view can show the
// language without reading the file again.
func Language(path, firstLine string, choices *Choices) (*Lexer, FileLanguage) {
	lexer := ForFile(path, firstLine, choices)
	return lexer, FileLanguage{Detected: ForFile(path, firstLine, nil).Name(), Applied: lexer.Name()}
}

package highlight

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestKeyOf(t *testing.T) {
	for _, c := range []struct{ path, want string }{
		{"src/Model.cls", ".cls"},
		{"Model.CLS", ".cls"},
		{"archive.tar.gz", ".gz"},
		{"Jenkinsfile", "jenkinsfile"},
		{"deploy/Jenkinsfile", "jenkinsfile"},
		{".gitignore", ".gitignore"},
		{"dir.d/Makefile", "makefile"},
		{"dir.d/.env", ".env"},
		{"trailing.", "trailing."},
	} {
		assert.Equal(t, c.want, KeyOf(c.path), c.path)
	}
}

func TestHasExtension(t *testing.T) {
	assert.True(t, HasExtension("a/b.cls"))
	assert.False(t, HasExtension("Jenkinsfile"))
	assert.False(t, HasExtension(".gitignore"))
}

func TestChoicesWithReturnsSameSetWhenUnchanged(t *testing.T) {
	var none *Choices
	assert.Nil(t, none.With("", ""), "detecting again with no choice")
	assert.Nil(t, none.With(".cls", ""))

	chosen := none.With(".cls", "VB.net")
	assert.Same(t, chosen, chosen.With(".cls", "VB.net"), "the same language again")
	assert.Same(t, chosen, chosen.With(".other", ""), "detecting a file that has no choice")

	changed := chosen.With(".cls", PlainText)
	assert.NotSame(t, chosen, changed)
	name, ok := chosen.Language(".cls")
	assert.True(t, ok)
	assert.Equal(t, "VB.net", name, "the earlier set is not changed")

	assert.Nil(t, chosen.With(".cls", ""), "removing the last choice leaves none")
}

func TestChoicesMapIsACopy(t *testing.T) {
	choices := NewChoices(map[string]string{".cls": "VB.net"})
	m := choices.Map()
	m[".cls"] = "changed"
	m[".new"] = "x"
	name, _ := choices.Language(".cls")
	assert.Equal(t, "VB.net", name)
	_, ok := choices.Language(".new")
	assert.False(t, ok)
	assert.Empty(t, (*Choices)(nil).Map())
}

func TestLanguagesHaveNoDuplicatesAndResolve(t *testing.T) {
	names := Languages()
	assert.NotEmpty(t, names)
	assert.Contains(t, names, "Go Module")
	assert.Contains(t, names, "OpenEdge ABL")
	assert.NotContains(t, names, PlainText)
	assert.NotContains(t, names, "fallback")
	seen := map[string]bool{}
	for i, name := range names {
		assert.False(t, seen[name], "duplicate %q", name)
		seen[name] = true
		lexer, ok := choiceLexer(name)
		assert.True(t, ok, name)
		assert.NotNil(t, lexer, name)
		assert.Equal(t, name, lexer.Name(), name)
		if i > 0 {
			prev := names[i-1]
			assert.LessOrEqual(t, lowerName(prev), lowerName(name), "sorted without regard to case: %q before %q", prev, name)
		}
	}
}

func lowerName(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

func TestForFileChoiceComesFirst(t *testing.T) {
	// A .go file is Go by its name, and a choice of another language wins; a choice of plain text wins too.
	assert.Equal(t, "VB.net", ForFile("main.go", "", NewChoices(map[string]string{".go": "VB.net"})).Name())
	assert.Equal(t, PlainText, ForFile("main.go", "", NewChoices(map[string]string{".go": PlainText})).Name())
	// The choice applies to every file of the extension, in any folder, and not to other extensions.
	choices := NewChoices(map[string]string{".cls": "VB.net"})
	assert.Equal(t, "VB.net", ForFile("a/b/Model.CLS", "", choices).Name())
	assert.Equal(t, "Go", ForFile("main.go", "", choices).Name())
}

func TestForFileChoiceForAName(t *testing.T) {
	choices := NewChoices(map[string]string{"jenkinsfile": "Groovy"})
	assert.Equal(t, "Groovy", ForFile("ci/Jenkinsfile", "", choices).Name())
}

func TestForFileUnknownChoiceIsDetection(t *testing.T) {
	// A language from a newer version is no choice here, so the file is detected as it would be without one.
	choices := NewChoices(map[string]string{".go": "Not A Language From The Future"})
	assert.Equal(t, ForFile("main.go", "", nil).Name(), ForFile("main.go", "", choices).Name())
	assert.Equal(t, "Go", ForFile("main.go", "", choices).Name())
}

func TestForFileChoiceForUnknownExtensionWithScript(t *testing.T) {
	// An interpreter names the language of a file whose name does not, and a choice is still first.
	const script = "#!/usr/bin/env python3"
	assert.Equal(t, "Python", ForFile("tool", script, nil).Name())
	assert.Equal(t, "Ruby", ForFile("tool", script, NewChoices(map[string]string{"tool": "Ruby"})).Name())
}

func TestLanguageRecordsDetectedAndApplied(t *testing.T) {
	_, language := Language("Model.cls", "", NewChoices(map[string]string{".cls": "VB.net"}))
	assert.Equal(t, FileLanguage{Detected: "OpenEdge ABL", Applied: "VB.net"}, language)
	_, language = Language("Model.cls", "", nil)
	assert.Equal(t, FileLanguage{Detected: "OpenEdge ABL", Applied: "OpenEdge ABL"}, language)
	_, language = Language("notes.unknownext", "", nil)
	assert.Equal(t, FileLanguage{Detected: PlainText, Applied: PlainText}, language)
}

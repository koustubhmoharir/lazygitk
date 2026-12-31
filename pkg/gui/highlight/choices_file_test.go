package highlight

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
)

// choicesPath returns the file of the choices in a new Git directory, on the real file system, since the
// lock is a file of the operating system.
func choicesPath(t *testing.T) (afero.Fs, string) {
	t.Helper()
	dir := t.TempDir()
	return afero.NewOsFs(), filepath.Join(dir, ChoicesFileName)
}

// setChoice is the change that the GUI makes: it chooses a language for the file's key.
func setChoice(path, language string) func(*Choices) *Choices {
	return func(current *Choices) *Choices { return current.With(KeyOf(path), language) }
}

func TestChoicesFileMissingHasNoChoices(t *testing.T) {
	fs, path := choicesPath(t)
	choices, err := ReadChoicesFile(fs, path)
	assert.NoError(t, err)
	assert.Nil(t, choices)
}

func TestChoicesFileRoundTrip(t *testing.T) {
	fs, path := choicesPath(t)
	moved, err := UpdateChoicesFile(fs, path, setChoice("Model.cls", "VB.net"))
	assert.NoError(t, err)
	assert.Empty(t, moved)

	buf, err := os.ReadFile(path)
	assert.NoError(t, err)
	assert.Equal(t, "{\n  \".cls\": \"VB.net\"\n}\n", string(buf), "indented JSON, an object from key to language")

	choices, err := ReadChoicesFile(fs, path)
	assert.NoError(t, err)
	language, ok := choices.Language(".cls")
	assert.True(t, ok)
	assert.Equal(t, "VB.net", language)
}

func TestChoicesFileRemovesTheLastChoice(t *testing.T) {
	fs, path := choicesPath(t)
	_, err := UpdateChoicesFile(fs, path, setChoice("a.cls", "VB.net"))
	assert.NoError(t, err)
	_, err = UpdateChoicesFile(fs, path, setChoice("a.cls", ""))
	assert.NoError(t, err)
	_, statErr := os.Stat(path)
	assert.True(t, os.IsNotExist(statErr), "the file is removed with its last choice")
}

func TestChoicesFileKeepsUnknownLanguages(t *testing.T) {
	fs, path := choicesPath(t)
	assert.NoError(t, os.WriteFile(path, []byte(`{".foo": "A Language From The Future"}`), 0o644))
	_, err := UpdateChoicesFile(fs, path, setChoice("a.cls", "VB.net"))
	assert.NoError(t, err)
	choices, err := ReadChoicesFile(fs, path)
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{".foo": "A Language From The Future", ".cls": "VB.net"}, choices.Map())
}

func TestChoicesFileMalformedIsMovedAside(t *testing.T) {
	fs, path := choicesPath(t)
	assert.NoError(t, os.WriteFile(path, []byte(`{"not closed`), 0o644))

	_, err := ReadChoicesFile(fs, path)
	assert.ErrorIs(t, err, errMalformedChoices)

	moved, err := UpdateChoicesFile(fs, path, setChoice("a.cls", "VB.net"))
	assert.NoError(t, err)
	assert.NotEmpty(t, moved)
	assert.True(t, strings.HasPrefix(moved, path+".corrupt-"))
	content, err := os.ReadFile(moved)
	assert.NoError(t, err)
	assert.Equal(t, `{"not closed`, string(content), "the malformed contents are kept")

	choices, err := ReadChoicesFile(fs, path)
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{".cls": "VB.net"}, choices.Map(), "the choices start empty")
}

func TestChoicesFileTwoInstancesChangingDifferentKeys(t *testing.T) {
	fs, path := choicesPath(t)
	// Both instances read the file before either writes, as two windows on one repository do.
	_, err := UpdateChoicesFile(fs, path, setChoice("a.cls", "VB.net"))
	assert.NoError(t, err)
	_, err = UpdateChoicesFile(fs, path, setChoice("Jenkinsfile", "Groovy"))
	assert.NoError(t, err)
	choices, err := ReadChoicesFile(fs, path)
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{".cls": "VB.net", "jenkinsfile": "Groovy"}, choices.Map())
}

func TestChoicesFileUpdateReadsAgainUnderTheLock(t *testing.T) {
	fs, path := choicesPath(t)
	// The change sees what is on disk, not what an earlier read of this instance saw.
	_, err := UpdateChoicesFile(fs, path, setChoice("a.cls", "VB.net"))
	assert.NoError(t, err)
	var seen map[string]string
	_, err = UpdateChoicesFile(fs, path, func(current *Choices) *Choices {
		seen = current.Map()
		return current.With(".go", "Go")
	})
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{".cls": "VB.net"}, seen)
}

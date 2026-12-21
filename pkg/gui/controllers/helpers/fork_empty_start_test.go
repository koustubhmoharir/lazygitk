package helpers

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/stretchr/testify/assert"
)

func TestEmptyStartLayoutAndEditing(t *testing.T) {
	cwd := t.TempDir()
	g, err := gocui.NewGui(gocui.NewGuiOpts{OutputMode: gocui.OutputNormal, Headless: true, Width: 80, Height: 24})
	assert.NoError(t, err)
	defer g.Close()
	s := &emptyStart{cwd: cwd, browsing: true, selected: -1}
	assert.NoError(t, s.layout(g))
	v, err := g.View("input")
	assert.NoError(t, err)
	assert.Equal(t, cwd+string(filepath.Separator), v.TextArea.GetContent())
	assert.True(t, v.Editor.Edit(v, gocui.NewKeyRune('x')))
	assert.Equal(t, cwd+string(filepath.Separator)+"x", v.TextArea.GetContent())
	assert.NoError(t, s.layout(g))
	assert.Equal(t, cwd+string(filepath.Separator)+"x", v.TextArea.GetContent())
	s.browsing = false
	assert.NoError(t, s.layout(g))
	_, err = g.View("input")
	assert.Error(t, err)
}

func TestEmptyStartRetryAfterInvalidPath(t *testing.T) {
	cwd := t.TempDir()
	g, err := gocui.NewGui(gocui.NewGuiOpts{OutputMode: gocui.OutputNormal, Headless: true, Width: 80, Height: 24})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	s := &emptyStart{cwd: cwd, browsing: true, selected: -1, open: func(path string) error {
		if path == filepath.Join(cwd, "xy") {
			return nil
		}
		return os.ErrNotExist
	}}
	assert.NoError(t, s.layout(g))
	v, err := g.View("input")
	assert.NoError(t, err)
	v.Editor.Edit(v, gocui.NewKeyRune('x'))
	assert.NoError(t, s.confirm(g, v))
	assert.NotEmpty(t, s.message)
	assert.False(t, s.opened)
	assert.NoError(t, s.layout(g))
	assert.Equal(t, filepath.Join(cwd, "x"), v.TextArea.GetContent())
	v.Editor.Edit(v, gocui.NewKeyRune('y'))
	assert.Empty(t, s.message)
	assert.ErrorIs(t, s.confirm(g, v), gocui.ErrQuit)
	assert.True(t, s.opened)
}

package presentation

import (
	"testing"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/stretchr/testify/assert"
)

func TestDimYellowFollowsTheYellow(t *testing.T) {
	original := style.FgYellow
	t.Cleanup(func() { style.FgYellow = original })

	style.FgYellow = style.New().SetFg(style.NewRGBColor(color.HEX("#f9e2af")))

	assert.Equal(t, style.FgYellow.SetDim(), dimYellow())
}

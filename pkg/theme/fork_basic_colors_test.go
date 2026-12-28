package theme

import (
	"testing"

	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/stretchr/testify/assert"
)

// restoreBasicColors undoes UpdateBasicColors when the test ends.
func restoreBasicColors(t *testing.T) {
	t.Helper()
	targets := []*style.TextStyle{
		&style.FgRed, &style.FgYellow, &style.FgGreen, &style.FgBlue, &style.FgMagenta, &style.FgCyan,
		&DiffTerminalColor,
	}
	for _, target := range targets {
		original := *target
		t.Cleanup(func() { *target = original })
	}
	paths := Paths
	t.Cleanup(func() { Paths = paths })
}

func rgbStyle(hex string) style.TextStyle {
	return style.New().SetFg(style.NewRGBColor(color.HEX(hex)))
}

func TestUpdateBasicColorsUsesThePalette(t *testing.T) {
	restoreBasicColors(t)

	for _, tc := range []struct {
		name                                    string
		lightBackground                         bool
		red, yellow, green, blue, magenta, cyan string
	}{
		{"dark", false, "#f38ba8", "#f9e2af", "#a6e3a1", "#89b4fa", "#cba6f7", "#94e2d5"},
		{"light", true, "#d20f39", "#df8e1d", "#40a02b", "#1e66f5", "#8839ef", "#179299"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			UpdateBasicColors(tc.lightBackground)

			assert.Equal(t, rgbStyle(tc.red), style.FgRed)
			assert.Equal(t, rgbStyle(tc.yellow), style.FgYellow)
			assert.Equal(t, rgbStyle(tc.green), style.FgGreen)
			assert.Equal(t, rgbStyle(tc.blue), style.FgBlue)
			assert.Equal(t, rgbStyle(tc.magenta), style.FgMagenta)
			assert.Equal(t, rgbStyle(tc.cyan), style.FgCyan)
		})
	}
}

func TestUpdateBasicColorsKeepsTheNamesInTheConfig(t *testing.T) {
	restoreBasicColors(t)
	UpdateBasicColors(false)

	for name, basic := range map[string]color.Color{
		"red":     color.FgRed,
		"yellow":  color.FgYellow,
		"green":   color.FgGreen,
		"blue":    color.FgBlue,
		"magenta": color.FgMagenta,
		"cyan":    color.FgCyan,
	} {
		terminal := style.New().SetFg(style.NewBasicColor(basic))
		assert.Equal(t, terminal, GetTextStyle([]string{name}, false), name)
		assert.Equal(t, terminal, style.ColorMap[name].Foreground, name)
	}
}

func TestCopiesOfTheBasicColorsFollowThePalette(t *testing.T) {
	restoreBasicColors(t)

	UpdateBasicColors(false)
	assert.Equal(t, rgbStyle("#cba6f7"), DiffTerminalColor)

	UpdateBasicColors(true)
	assert.Equal(t, rgbStyle("#8839ef"), DiffTerminalColor)
}

func TestUpdateBasicColorsSetsThePathStyles(t *testing.T) {
	restoreBasicColors(t)

	for _, lightBackground := range []bool{true, false} {
		UpdateBasicColors(lightBackground)
		assert.Equal(t, NewPathStyles(lightBackground), Paths)
	}
}

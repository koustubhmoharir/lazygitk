package theme

import (
	"github.com/gookit/color"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
)

// UpdateBasicColors replaces the basic colours that upstream's presentation code
// hard-codes (hashes, commit dates, file statuses, branch names and the like)
// with the Catppuccin colours of the fork's palette, so that the text the fork
// draws has known colours, whose contrast is predictable. The terminal's ANSI
// blue, for one, is too dark to read on a black background in many terminal
// palettes.
//
// It also sets the colours of paths and file names (Paths) for the background.
//
// style.ColorMap keeps its own copy of the basic colours, so "blue" and the
// other names in the user's config still mean the terminal's colours.
//
// A package-level value that copies one of these styles when the program starts
// doesn't follow by itself: assign it here, or read the style when it is used.
func UpdateBasicColors(lightBackground bool) {
	rgb := func(hex string) style.TextStyle {
		return style.New().SetFg(style.NewRGBColor(color.HEX(hex)))
	}
	style.FgRed = rgb(config.ForkCatppuccinRed(lightBackground))
	style.FgYellow = rgb(config.ForkCatppuccinYellow(lightBackground))
	style.FgGreen = rgb(config.ForkCatppuccinGreen(lightBackground))
	style.FgBlue = rgb(config.ForkPaletteBlue(lightBackground))
	style.FgMagenta = rgb(config.ForkCatppuccinMagenta(lightBackground))
	style.FgCyan = rgb(config.ForkCatppuccinCyan(lightBackground))

	DiffTerminalColor = style.FgMagenta
	Paths = NewPathStyles(lightBackground)
}

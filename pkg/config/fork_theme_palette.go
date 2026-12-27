package config

import "github.com/samber/lo"

// forkThemePalette returns the Catppuccin colours that the fork uses for the
// theme fields that gui.theme doesn't set: Mocha on a dark background and Latte
// on a light one. ThemeForBackground layers it over gui.theme and under
// gui.darkTheme / gui.lightTheme, and over upstream's background-derived
// defaults for the same fields.
//
// The fields are the ones in the roadmap's item 15 table. GetDefaultConfig
// leaves them empty, see applyForkDefaults in fork_defaults.go.
func forkThemePalette(lightBackground bool) ThemeConfig {
	if lightBackground {
		return ThemeConfig{
			ActiveBorderColor:         []string{ForkCatppuccinGreen(true), "bold"}, // Green
			InactiveBorderColor:       []string{"#6c6f85"},                         // Subtext0
			OptionsTextColor:          []string{ForkPaletteBlue(true)},             // Blue
			SelectedLineBgColor:       []string{"#ccd0da"},                         // Surface0
			CherryPickedCommitBgColor: []string{"#bcc0cc"},                         // Surface1
			CherryPickedCommitFgColor: []string{"#40a02b"},                         // Green
			MarkedBaseCommitBgColor:   []string{"#bcc0cc"},                         // Surface1
			MarkedBaseCommitFgColor:   []string{"#fe640b"},                         // Peach
			UnstagedChangesColor:      []string{"#d20f39"},                         // Red
			DefaultFgColor:            []string{"#4c4f69"},                         // Text
		}
	}

	return ThemeConfig{
		ActiveBorderColor:         []string{ForkCatppuccinGreen(false), "bold"}, // Green
		InactiveBorderColor:       []string{"#a6adc8"},                          // Subtext0
		OptionsTextColor:          []string{ForkPaletteBlue(false)},             // Blue
		SelectedLineBgColor:       []string{"#313244"},                          // Surface0
		CherryPickedCommitBgColor: []string{"#45475a"},                          // Surface1
		CherryPickedCommitFgColor: []string{"#a6e3a1"},                          // Green
		MarkedBaseCommitBgColor:   []string{"#45475a"},                          // Surface1
		MarkedBaseCommitFgColor:   []string{"#fab387"},                          // Peach
		UnstagedChangesColor:      []string{"#f38ba8"},                          // Red
		DefaultFgColor:            []string{"#cdd6f4"},                          // Text
	}
}

// ForkPaletteBlue returns the palette's Blue: Mocha's on a dark background and
// Latte's on a light one. Besides the options text, the fork uses it for the
// text that upstream and delta colour with the terminal's basic blue (see
// pkg/theme/fork_basic_colors.go and forkDeltaCommand).
func ForkPaletteBlue(lightBackground bool) string {
	return lo.Ternary(lightBackground, "#1e66f5", "#89b4fa")
}

// ForkPaletteYellow returns the yellow of pane titles, which stands apart from the green of the
// focused frame: Latte's Yellow on a light background and Nord's on a dark one. The fork draws
// the focused pane's active tab, or its title when it has no tabs, with it. The yellow of text is
// ForkCatppuccinYellow.
func ForkPaletteYellow(lightBackground bool) string {
	return lo.Ternary(lightBackground, "#df8e1d", "#EBCB8B")
}

// The ForkCatppuccin colours, with ForkPaletteBlue, are those that the fork gives the text
// that upstream colours with the terminal's basic colours (see
// pkg/theme/fork_basic_colors.go): Mocha's on a dark background and Latte's on a light one.

// ForkCatppuccinRed returns the palette's Red.
func ForkCatppuccinRed(lightBackground bool) string {
	return lo.Ternary(lightBackground, "#d20f39", "#f38ba8")
}

// ForkCatppuccinYellow returns the palette's Yellow. Titles have a different one, see
// ForkPaletteYellow.
func ForkCatppuccinYellow(lightBackground bool) string {
	return lo.Ternary(lightBackground, "#df8e1d", "#f9e2af")
}

// ForkCatppuccinGreen returns the palette's Green, which is also the colour of the focused
// frame.
func ForkCatppuccinGreen(lightBackground bool) string {
	return lo.Ternary(lightBackground, "#40a02b", "#a6e3a1")
}

// ForkCatppuccinMagenta returns the palette's Mauve, which stands for magenta.
func ForkCatppuccinMagenta(lightBackground bool) string {
	return lo.Ternary(lightBackground, "#8839ef", "#cba6f7")
}

// ForkCatppuccinCyan returns the palette's Teal, which stands for cyan.
func ForkCatppuccinCyan(lightBackground bool) string {
	return lo.Ternary(lightBackground, "#179299", "#94e2d5")
}

// ForkPaletteSubtext returns the palette's Subtext0, a subdued text colour: Mocha's on a
// dark background and Latte's on a light one. The fork uses it for line numbers.
func ForkPaletteSubtext(lightBackground bool) string {
	return lo.Ternary(lightBackground, "#6c6f85", "#a6adc8")
}

// ForkPaletteFaint returns the palette's Surface1, which is close to the background: Mocha's on a
// dark one and Latte's on a light one. The fork draws with it what only fills space.
func ForkPaletteFaint(lightBackground bool) string {
	return lo.Ternary(lightBackground, "#bcc0cc", "#45475a")
}

// ForkPaletteSelection returns the palette's Surface2, the background of selected text: Mocha's on a
// dark background and Latte's on a light one. It stands out from the tints of changed lines.
func ForkPaletteSelection(lightBackground bool) string {
	return lo.Ternary(lightBackground, "#acb0be", "#585b70")
}

// ForkPaletteRunBackground returns the palette's Surface0, a background faint enough to set the
// alternate runs of a blame apart: Mocha's on a dark background and Latte's on a light one.
func ForkPaletteRunBackground(lightBackground bool) string {
	return lo.Ternary(lightBackground, "#ccd0da", "#313244")
}

// ForkDiffTints are the backgrounds of the removed and added lines of a diff: the whole
// line, and the words that changed within it, which are a little stronger.
type ForkDiffTints struct {
	RemovedLine, RemovedWord string
	AddedLine, AddedWord     string
}

// ForkPaletteDiffTints returns the diff tints for a background: dark greens and reds on a
// dark background, and pale ones on a light background.
func ForkPaletteDiffTints(lightBackground bool) ForkDiffTints {
	return lo.Ternary(lightBackground, forkLightDiffTints, forkDarkDiffTints)
}

// forkDarkDiffTints are delta's dark tints (see forkDeltaStyles for why they are dark).
var forkDarkDiffTints = ForkDiffTints{
	RemovedLine: "#4a1218",
	RemovedWord: "#6e1e28",
	AddedLine:   "#0a300c",
	AddedWord:   "#104a14",
}

// forkLightDiffTints are pale greens and reds, which keep Latte's dark text readable.
var forkLightDiffTints = ForkDiffTints{
	RemovedLine: "#fbdfe4",
	RemovedWord: "#f5bfca",
	AddedLine:   "#e2f4dc",
	AddedWord:   "#c4e8b6",
}

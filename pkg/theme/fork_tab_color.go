package theme

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
)

// ActiveTabTitleColor returns the colour of the active tab's title: the palette's yellow,
// bold. It is not part of the theme config.
func ActiveTabTitleColor(lightBackground bool) gocui.Attribute {
	return GetGocuiStyle([]string{config.ForkPaletteYellow(lightBackground), "bold"})
}

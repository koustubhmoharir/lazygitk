package gocui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// assertTitleCell checks the colour and boldness of the first cell of text on the view's
// top edge.
func assertTitleCell(t *testing.T, v *View, text string, isTabColor, bold bool) {
	t.Helper()
	var row strings.Builder
	for x := range 80 {
		s, _, _ := Screen.Get(x, v.y0)
		row.WriteString(s)
	}
	before, _, found := strings.Cut(row.String(), text)
	if !assert.True(t, found, "%q not in %q", text, row.String()) {
		return
	}
	// The frame runes are multibyte, but take one column each.
	_, style, _ := Screen.Get(len([]rune(before)), v.y0)
	if isTabColor {
		assert.Equal(t, getTcellColor(ColorYellow, OutputNormal), style.GetForeground(), text)
	} else {
		assert.NotEqual(t, getTcellColor(ColorYellow, OutputNormal), style.GetForeground(), text)
	}
	assert.Equal(t, bold, style.HasBold(), text)
}

func TestActiveTabTitleColor(t *testing.T) {
	g := newTestGui(t)
	g.SelTabFgColor = ColorYellow | AttrBold
	current, _ := g.SetView("current", 0, 0, 79, 5, 0)
	current.Tabs = []string{"Files", "Worktrees"}
	other, _ := g.SetView("other", 0, 6, 79, 11, 0)
	other.Tabs = []string{"Local", "Remotes"}
	other.TabIndex = 1
	titled, _ := g.SetView("titled", 0, 12, 79, 17, 0)
	titled.Title = "Stash"
	_, err := g.SetCurrentView("current")
	assert.NoError(t, err)
	assert.NoError(t, g.flush())

	assertTitleCell(t, current, "Files", true, true)
	assertTitleCell(t, current, "Worktrees", false, false)
	assertTitleCell(t, other, "Remotes", true, false)
	assertTitleCell(t, other, "Local", false, false)
	assertTitleCell(t, titled, "Stash", false, false)
}

func TestActiveTabTitleColorInDiffHeader(t *testing.T) {
	g := newTestGui(t)
	g.SelTabFgColor = ColorYellow | AttrBold
	v, _ := g.SetView("diff", 0, 0, 79, 5, 0)
	v.HeaderPath = "dir/file.go"
	v.Tabs = []string{"Unstaged", "Staged"}
	_, err := g.SetCurrentView("diff")
	assert.NoError(t, err)
	assert.NoError(t, g.flush())

	assertTitleCell(t, v, "Unstaged", true, true)
	assertTitleCell(t, v, "Staged", false, false)
}
